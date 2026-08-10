package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	"github.com/andrewbytecoder/nmq/internal/config/dynamic"
	"github.com/andrewbytecoder/nmq/internal/config/runtimecfg"
	"github.com/andrewbytecoder/nmq/pkg/httputil"
	"github.com/andrewbytecoder/nmq/pkg/safe"
	"github.com/andrewbytecoder/nmq/plugins/proxy/healthcheck"
	"github.com/andrewbytecoder/nmq/plugins/proxy/server/cookie"
	"github.com/andrewbytecoder/nmq/plugins/proxy/server/provider"
	"github.com/andrewbytecoder/nmq/plugins/proxy/server/recursion"
	"github.com/andrewbytecoder/nmq/plugins/proxy/server/service/loadbalancer/wrr"
	"github.com/containous/alice"
	"go.uber.org/zap"
)

type ProxyBuilder interface {
	Build(cfgName string, targetURL *url.URL, passHostHeader, preservePath bool, flushInterval time.Duration) (http.Handler, error)
	Update(configs map[string]*dynamic.ServersTransport)
}

type ServiceBuilder interface {
	BuildHTTP(rootCtx context.Context, serviceName string) (http.Handler, error)
}

type middlewareChainBuilder interface {
	BuildMiddlewareChain(ctx context.Context, middlewares []string) *alice.Chain
}

type Manager struct {
	log              *zap.Logger
	routinePool      *safe.Pool
	transportManager httputil.TransportManager
	proxyBuilder     ProxyBuilder
	serviceBuilders  []ServiceBuilder

	services               map[string]http.Handler
	configs                map[string]*runtimecfg.ServiceInfo
	healthCheckers         map[string]*healthcheck.ServiceHealthChecker
	rand                   *rand.Rand
	middlewareChainBuilder middlewareChainBuilder
}

func NewManager(configs map[string]*runtimecfg.ServiceInfo,
	routinePool *safe.Pool,
	transportManager httputil.TransportManager,
	proxyBuilder ProxyBuilder,
	serviceBuilders ...ServiceBuilder,
) *Manager {
	return &Manager{
		routinePool:      routinePool,
		transportManager: transportManager,
		proxyBuilder:     proxyBuilder,
		serviceBuilders:  serviceBuilders,
		services:         make(map[string]http.Handler),
		configs:          configs,
		healthCheckers:   make(map[string]*healthcheck.ServiceHealthChecker),
		rand:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (m *Manager) SetMiddlewareChainBuilder(middlewareChainBuilder middlewareChainBuilder) {
	m.middlewareChainBuilder = middlewareChainBuilder
}

func (m *Manager) BuildHTTP(rootCtx context.Context, serviceName string) (http.Handler, error) {
	serviceName = provider.GetQualifiedName(rootCtx, serviceName)

	ctx := provider.AddInContext(rootCtx, serviceName)

	handler, ok := m.services[serviceName]
	if ok {
		return handler, nil
	}

	// Must bt before set get configs to handle services without config
	for _, builder := range m.serviceBuilders {
		handler, err := builder.BuildHTTP(rootCtx, serviceName)
		if err != nil {
			return nil, err
		}
		if handler != nil {
			m.services[serviceName] = handler
			return handler, nil
		}
	}

	conf, ok := m.configs[serviceName]
	if !ok {
		return nil, fmt.Errorf("the service %q does not exist", serviceName)
	}

	if conf.Status == runtimecfg.StatusDisabled {
		return nil, errors.New(strings.Join(conf.Err, ", "))
	}

	value := reflect.ValueOf(*conf.Service)
	var count int
	for i := range value.NumField() {
		if value.Type().Field(i).Name != "Middlewares" && !value.Field(i).IsNil() {
			count++
		}
	}
	if count > 1 {
		err := errors.New("cannot create service:multi-types service not supported, consider declaring two pieces of service instead")
		conf.AddError(err, true)
		return nil, err
	}

	var errRecursion error
	if ctx, errRecursion = recursion.CheckRecursion(ctx, "service", serviceName); errRecursion != nil {
		conf.AddError(errRecursion, true)
		return nil, errRecursion
	}

	var lb http.Handler
	switch {
	case conf.LoadBalancer != nil:
		var err error
		lb, err = m.g
	}

}

func (m *Manager) getLoadBalancerServiceHandler(ctx context.Context, serviceName string, info *runtimecfg.ServiceInfo) (http.Handler, error) {
	service := info.LoadBalancer

	m.log.Info("creating load balancer service", zap.Any("service", service))

	// should we keep this config value as Go is now handling stream response correctly
	flushInternal := time.Duration(dynamic.DefaultFlushInterval)
	if service.ResponseForwarding != nil {
		flushInternal = time.Duration(service.ResponseForwarding.FlushInterval)
	}

	if len(service.ServersTransport) > 0 {
		service.ServersTransport = provider.GetQualifiedName(ctx, service.ServersTransport)
	}

	if service.Sticky != nil && service.Sticky.Cookie != nil {
		service.Sticky.Cookie.Name = cookie.GetName(service.Sticky.Cookie.Name, serviceName)
	}

	// We make sure that the PassHostHeader value is defined to avoid panics
	passHostHeader := dynamic.DefaultPassHostHeader
	if service.PassHostHeader != nil {
		passHostHeader = *service.PassHostHeader
	}

	var lb serverBalancer
	switch service.Strategy {
	// Here we are handling the empty value comply with providers that are not applying defaults(e.g. REST provider
	// todo: remove this empty check when all providers apply defaults values
	case dynamic.BalancerStrategyWRR, "":
		lb = wrr.New
	}

}

type serverBalancer interface {
	http.Handler
	healthcheck.StatusSetter

	AddServer(name string, handler http.Handler, server dynamic.Server)
}

// statusUpdateHandler wraps an http.Handler shile preserving the
// healthcheck.StatusUpdater interface grom the original handler.
type statusUpdateHandler struct {
	http.Handler
	statusUpdater healthcheck.StatusUpdater
}

func (s *statusUpdateHandler) RegisterStatusUpdater(fn func(up bool)) error {
	return s.statusUpdater.RegisterStatusUpdater(fn)
}
func shuffle[T any](values []T, r *rand.Rand) []T {
	shuffled := make([]T, len(values))
	copy(shuffled, values)
	r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	return shuffled
}
