package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	component "github.com/andrewbytecoder/nmq/interfaces/nmq"

	"github.com/andrewbytecoder/nmq/interfaces"
	conf "github.com/andrewbytecoder/nmq/internal/config"
	"github.com/andrewbytecoder/nmq/internal/metrics"
	"github.com/andrewbytecoder/nmq/pkg/utils"
	"github.com/panjf2000/ants/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const shutdownTimeout = 15 * time.Second

// Application is the NCP composition root and component lifecycle owner.
type Application struct {
	cfg    Config
	logger *zap.Logger
	root   *cobra.Command

	ctx    context.Context
	cancel context.CancelFunc
	pool   *ants.Pool

	mu sync.RWMutex
	// 组件集合
	components        map[string]component.Component
	registrationOrder []string
	states            map[string]component.ComponentState
	services          map[string]any
	serviceOwners     map[string]string
	// cobra 同一层级的子命令不能重复， 这里用来校验是否有重复的子命令
	commandOwners map[string]string
	sealed        bool

	lifecycleMu sync.Mutex
	prepared    bool
	started     bool
	stopped     bool
	activeOrder []string
}

func New(options ...Option) (*Application, error) {
	app := &Application{
		cfg:           defaultConfig(),
		components:    make(map[string]component.Component),
		states:        make(map[string]component.ComponentState),
		services:      make(map[string]any),
		serviceOwners: make(map[string]string),
		commandOwners: make(map[string]string),
	}
	for _, option := range options {
		option(app)
	}

	if app.logger == nil {
		logger, _, err := utils.CreateProductZapLogger(
			utils.SetLogLevel(zapcore.DebugLevel),
			utils.SetLogMaxSize(50),
			utils.SetLogMaxBackups(2),
			utils.SetLogMaxAge(30),
			utils.SetLogCompress(true),
			utils.SetLogFilename("./log/ncp.log"),
			utils.SetLogLevelKey("ncp"),
		)
		if err != nil {
			return nil, fmt.Errorf("create NCP logger: %w", err)
		}
		app.logger = logger
	}

	app.ctx, app.cancel = context.WithCancel(context.Background())
	app.root = app.newRootCommand()
	app.bindFlags()
	return app, nil
}

func (app *Application) newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "nmq",
		Short:         "NMQ component runtime",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		return cmd.Help()
	}
	return cmd
}

// Register adds components to the composition root. Constructors are expected
// to be side-effect free; commands and services are discovered explicitly here.
func (app *Application) Register(components ...component.Component) error {
	app.mu.Lock()
	defer app.mu.Unlock()
	// 标准的double check保证不能运行过程中添加组件
	if app.sealed {
		return errors.New("component registration is closed after execution starts")
	}

	for _, item := range components {
		if item == nil {
			return errors.New("cannot register a nil component")
		}

		// 将组件注册到app中，使用app进行统一管理
		name := strings.TrimSpace(item.Name())
		if name == "" {
			return errors.New("component name cannot be empty")
		}
		if _, exists := app.components[name]; exists {
			return fmt.Errorf("component %q is already registered", name)
		}
		// 添加组件信息，添加注册序号，同时更新组件当前状态，按照Name进行更新状态
		app.components[name] = item
		app.registrationOrder = append(app.registrationOrder, name)
		app.states[name] = component.StateRegistered

		// 目前只有 dpproxy实现了command注入其他组件没有直接对外暴露command
		provider, ok := item.(component.CommandProvider)
		if !ok {
			continue
		}
		for _, cmd := range provider.Commands() {
			if err := app.attachCommandLocked(name, cmd); err != nil {
				return err
			}
		}
	}

	return nil
}

func (app *Application) attachCommandLocked(owner string, cmd *cobra.Command) error {
	if cmd == nil {
		return fmt.Errorf("component %q returned a nil command", owner)
	}
	//Use 字段就是子命令名字
	name := strings.Fields(cmd.Use)
	if len(name) == 0 {
		return fmt.Errorf("component %q returned a command with empty Use", owner)
	}
	if previous, exists := app.commandOwners[name[0]]; exists {
		return fmt.Errorf("command %q is owned by both %q and %q", name[0], previous, owner)
	}

	app.commandOwners[name[0]] = owner
	app.wrapRunnableCommands(cmd)
	app.root.AddCommand(cmd)
	return nil
}

// wrapRunnableCommands 无论用户使用的是Run 还是RunE 这里进行统一封装
func (app *Application) wrapRunnableCommands(cmd *cobra.Command) {
	if cmd.RunE != nil || cmd.Run != nil {
		runE := cmd.RunE
		run := cmd.Run
		cmd.Run = nil
		cmd.RunE = func(command *cobra.Command, args []string) error {
			return app.runCommand(command.Context(), func() error {
				if runE != nil {
					return runE(command, args)
				}
				run(command, args)
				return nil
			})
		}
	}

	for _, child := range cmd.Commands() {
		app.wrapRunnableCommands(child)
	}
}

func (app *Application) ExecuteContext(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	app.mu.Lock()
	app.sealed = true
	app.ctx, app.cancel = context.WithCancel(ctx)
	app.mu.Unlock()

	return app.root.ExecuteContext(app.ctx)
}

func (app *Application) RootCommand() *cobra.Command {
	return app.root
}

func (app *Application) runCommand(ctx context.Context, run func() error) (result error) {
	if err := app.start(ctx); err != nil {
		return err
	}

	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		result = errors.Join(result, app.stop(shutdownCtx))
	}()

	return run()
}

func (app *Application) start(ctx context.Context) error {
	app.lifecycleMu.Lock()
	defer app.lifecycleMu.Unlock()

	if app.started {
		return nil
	}
	if app.stopped {
		return errors.New("NCP application cannot be restarted after shutdown")
	}

	order, err := app.resolveOrder()
	if err != nil {
		return err
	}
	if err := app.prepare(); err != nil {
		return err
	}
	app.activeOrder = order

	for _, name := range order {
		item := app.componentByName(name)
		app.setState(name, component.StateInitializing)
		if err := item.Init(app); err != nil {
			app.setState(name, component.StateFailed)
			return app.rollback(ctx, fmt.Errorf("initialize component %q: %w", name, err))
		}
		app.setState(name, component.StateInitialized)

		if provider, ok := item.(component.ServiceProvider); ok {
			if err := app.publishServices(name, provider.Services()); err != nil {
				app.setState(name, component.StateFailed)
				return app.rollback(ctx, err)
			}
		}
	}

	for _, name := range order {
		item := app.componentByName(name)
		app.setState(name, component.StateStarting)
		if err := item.Start(ctx); err != nil {
			app.setState(name, component.StateFailed)
			return app.rollback(ctx, fmt.Errorf("start component %q: %w", name, err))
		}
		app.setState(name, component.StateRunning)
	}

	app.started = true
	app.logger.Info("NCP components started", zap.Strings("order", order))
	return nil
}

func (app *Application) rollback(ctx context.Context, cause error) error {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	return errors.Join(cause, app.stopLocked(cleanupCtx))
}

func (app *Application) stop(ctx context.Context) error {
	app.lifecycleMu.Lock()
	defer app.lifecycleMu.Unlock()
	return app.stopLocked(ctx)
}

func (app *Application) stopLocked(ctx context.Context) error {
	if app.stopped {
		return nil
	}
	app.stopped = true
	app.cancel()

	var result error
	for i := len(app.activeOrder) - 1; i >= 0; i-- {
		name := app.activeOrder[i]
		state := app.state(name)
		if state != component.StateRunning && state != component.StateStarting && state != component.StateInitialized && state != component.StateFailed {
			continue
		}

		app.setState(name, component.StateStopping)
		if err := app.componentByName(name).Stop(ctx); err != nil {
			app.setState(name, component.StateFailed)
			result = errors.Join(result, fmt.Errorf("stop component %q: %w", name, err))
			continue
		}
		app.setState(name, component.StateStopped)
	}

	app.mu.Lock()
	pool := app.pool
	app.pool = nil
	app.mu.Unlock()
	if pool != nil {
		pool.Release()
	}
	app.logger.Info("NCP components stopped")
	return result
}

func (app *Application) prepare() error {
	if app.prepared {
		return nil
	}

	if err := viper.BindPFlag("configFile", app.root.PersistentFlags().Lookup("config.file")); err != nil {
		return fmt.Errorf("bind config flag: %w", err)
	}
	if app.cfg.workDir != "" {
		viper.AddConfigPath(app.cfg.workDir)
	}
	viper.AddConfigPath(".")
	viper.SetConfigType("yaml")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))

	if err := conf.ParseConfig(app.logger); err != nil {
		return fmt.Errorf("parse configuration: %w", err)
	}
	if err := loadAgents(app.cfg); err != nil {
		return err
	}

	pool, err := ants.NewPool(app.cfg.poolSize, ants.WithPanicHandler(func(value any) {
		app.logger.Error("component task panic", zap.Any("panic", value))
	}))
	if err != nil {
		return fmt.Errorf("create worker pool: %w", err)
	}
	app.mu.Lock()
	app.pool = pool
	app.mu.Unlock()

	registry := metrics.New(metrics.Config{
		Prefix:                 app.cfg.metrics.prefix,
		RegisterProcessMetrics: app.cfg.metrics.enabled && app.cfg.metrics.processMetrics,
		RegisterGoMetrics:      app.cfg.metrics.enabled && app.cfg.metrics.goMetrics,
		RegisterServerMetrics:  app.cfg.metrics.enabled && app.cfg.metrics.serverMetrics,
	})
	if err := app.publishServices(interfaces.NmqComponentName, map[string]any{
		interfaces.NmqMetricsRegistry: registry,
	}); err != nil {
		return err
	}

	app.prepared = true
	return nil
}

func (app *Application) resolveOrder() ([]string, error) {
	app.mu.RLock()
	defer app.mu.RUnlock()

	enabled := make(map[string]bool, len(app.components))
	for name := range app.components {
		enabled[name] = app.componentEnabled(name)
	}

	const (
		unvisited = iota
		visiting
		visited
	)
	visits := make(map[string]int, len(app.components))
	order := make([]string, 0, len(app.components))
	stack := make([]string, 0, len(app.components))

	var visit func(string) error
	visit = func(name string) error {
		if visits[name] == visited {
			return nil
		}
		if visits[name] == visiting {
			return fmt.Errorf("component dependency cycle: %s -> %s", strings.Join(stack, " -> "), name)
		}

		visits[name] = visiting
		stack = append(stack, name)
		for _, dependency := range app.components[name].Dependencies() {
			dependency = strings.TrimSpace(dependency)
			candidate, exists := app.components[dependency]
			if dependency == "" || !exists {
				return fmt.Errorf("component %q requires unregistered component %q", name, dependency)
			}
			if !enabled[dependency] {
				return fmt.Errorf("component %q requires disabled component %q", name, dependency)
			}
			_ = candidate
			if err := visit(dependency); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		visits[name] = visited
		order = append(order, name)
		return nil
	}

	for _, name := range app.registrationOrder {
		if enabled[name] {
			if err := visit(name); err != nil {
				return nil, err
			}
		}
	}
	return order, nil
}

func (app *Application) componentEnabled(name string) bool {
	if name == interfaces.WebComponentName {
		return app.cfg.components.webUIEnabled
	}
	return true
}

func (app *Application) publishServices(owner string, services map[string]any) error {
	app.mu.Lock()
	defer app.mu.Unlock()

	normalized := make(map[string]any, len(services))
	for name, service := range services {
		name = strings.TrimSpace(name)
		if name == "" {
			return fmt.Errorf("component %q published an empty service name", owner)
		}
		if service == nil {
			return fmt.Errorf("component %q published nil service %q", owner, name)
		}
		if previous, exists := app.serviceOwners[name]; exists {
			return fmt.Errorf("service %q is published by both %q and %q", name, previous, owner)
		}
		if _, exists := normalized[name]; exists {
			return fmt.Errorf("component %q published service %q more than once", owner, name)
		}
		normalized[name] = service
	}

	for name, service := range normalized {
		app.services[name] = service
		app.serviceOwners[name] = owner
	}
	return nil
}

func (app *Application) componentByName(name string) component.Component {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.components[name]
}

func (app *Application) setState(name string, state component.ComponentState) {
	app.mu.Lock()
	defer app.mu.Unlock()
	app.states[name] = state
}

func (app *Application) state(name string) component.ComponentState {
	app.mu.RLock()
	defer app.mu.RUnlock()
	return app.states[name]
}

func (app *Application) Resolve(name string) (any, bool) {
	app.mu.RLock()
	defer app.mu.RUnlock()
	service, ok := app.services[name]
	return service, ok
}

func (app *Application) Component(name string) (component.ComponentInfo, bool) {
	app.mu.RLock()
	defer app.mu.RUnlock()

	item, ok := app.components[name]
	if !ok {
		return component.ComponentInfo{}, false
	}
	return componentInfo(item, app.states[name]), true
}

func (app *Application) Components() []component.ComponentInfo {
	app.mu.RLock()
	defer app.mu.RUnlock()

	result := make([]component.ComponentInfo, 0, len(app.registrationOrder))
	for _, name := range app.registrationOrder {
		result = append(result, componentInfo(app.components[name], app.states[name]))
	}
	return result
}

func componentInfo(item component.Component, state component.ComponentState) component.ComponentInfo {
	version := ""
	if versioned, ok := item.(component.Versioned); ok {
		version = versioned.Version()
	}
	return component.ComponentInfo{
		Name:         item.Name(),
		Version:      version,
		Dependencies: append([]string(nil), item.Dependencies()...),
		State:        state,
	}
}

func (app *Application) GetContext() context.Context { return app.ctx }
func (app *Application) GetLogger() *zap.Logger      { return app.logger }
func (app *Application) GetConfigFile() string       { return app.cfg.configFile }
func (app *Application) GetCertPath() string         { return app.cfg.certPath }
func (app *Application) GetWorkDir() string          { return app.cfg.workDir }
func (app *Application) GetRemoterWorkDir() string   { return app.cfg.remoteWorkDir }

func (app *Application) Exit() {
	app.mu.RLock()
	cancel := app.cancel
	app.mu.RUnlock()
	if cancel != nil {
		cancel()
	}
}

func (app *Application) Submit(task func()) error {
	if task == nil {
		return errors.New("cannot submit a nil task")
	}
	app.mu.RLock()
	pool := app.pool
	app.mu.RUnlock()
	if pool == nil {
		return errors.New("NCP worker pool is not running")
	}
	return pool.Submit(task)
}
