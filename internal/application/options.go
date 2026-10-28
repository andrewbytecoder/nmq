package application

import (
	"go.uber.org/zap"
)

type Option func(*Application)

func WithLogger(logger *zap.Logger) Option {
	return func(app *Application) {
		app.logger = logger
	}
}

func WithGoPs(enabled bool) Option {
	return func(app *Application) {
		app.cfg.enableGoPs = enabled
	}
}

func WithPyroscope(enabled bool) Option {
	return func(app *Application) {
		app.cfg.enablePyroscope = enabled
	}
}

func WithPoolSize(size int) Option {
	return func(app *Application) {
		if size > 0 {
			app.cfg.poolSize = size
		}
	}
}

func WithConfigFile(path string) Option {
	return func(app *Application) {
		app.cfg.configFile = path
	}
}

func WithCertPath(path string) Option {
	return func(app *Application) {
		app.cfg.certPath = path
	}
}

func WithWorkDir(path string) Option {
	return func(app *Application) {
		app.cfg.workDir = path
	}
}

func WithRemoteWorkDir(path string) Option {
	return func(app *Application) {
		app.cfg.remoteWorkDir = path
	}
}
