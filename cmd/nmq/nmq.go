package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/andrewbytecoder/nmq/internal/application"
	"github.com/andrewbytecoder/nmq/pkg/utils"
	"github.com/andrewbytecoder/nmq/plugins/mq"
	"github.com/andrewbytecoder/nmq/plugins/webui"
	"github.com/andrewbytecoder/nmq/version"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	os.Exit(run())
}

func run() int {
	// 使用signal 绑定 context
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 创建日志记录器， 每个 50M, 两个备份，最多三个，备份日志最长保存30天，压缩备份日志
	logger, _, err := utils.CreateProductZapLogger(utils.SetLogLevel(zapcore.DebugLevel),
		utils.SetLogMaxSize(50), utils.SetLogMaxBackups(2),
		utils.SetLogMaxAge(30), utils.SetLogCompress(true),
		utils.SetLogFilename("./log/nmq.log"), utils.SetLogLevelKey("nmq"),
		utils.SetConsoleWriterSyncer(true))
	if err != nil {
		fmt.Println("Failed to create logger")
		return 1
	}

	// 关闭日志，避免强制关闭程序的时候日志丢失
	defer func() { _ = logger.Sync() }()
	showVersion(logger)

	app, err := newApplication(logger)
	if err != nil {
		logger.Error("create NCP application", zap.Error(err))
		return 1
	}

	if err := app.ExecuteContext(ctx); err != nil {
		logger.Error("execute NCP", zap.Error(err))
		return 1
	}
	return 0
}

func newApplication(logger *zap.Logger) (*application.Application, error) {
	app, err := application.New(
		application.WithLogger(logger),

		application.WithGoPs(true),
		application.WithPyroscope(true),
	)
	if err != nil {
		return nil, err
	}

	// Keep dependency construction in one place. Components do not import or
	// register sibling components themselves.
	if err := app.Register(
		mq.New(),
		webui.New(),
	); err != nil {
		logger.Error("Register components failed.")
		return nil, err
	}

	return app, nil
}
func showVersion(logger *zap.Logger) {
	logger.Info("Version", zap.String("version", version.GetVersion().String()))
}
