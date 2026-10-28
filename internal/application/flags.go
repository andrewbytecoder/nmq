package application

func (app *Application) bindFlags() {
	flags := app.root.PersistentFlags()
	flags.StringVarP(&app.cfg.configFile, "config.file", "f", app.cfg.configFile, "configuration file name")
	flags.StringVarP(&app.cfg.certPath, "cert.path", "c", app.cfg.certPath, "HTTPS certificate directory")
	flags.StringVarP(&app.cfg.workDir, "work.dir", "w", app.cfg.workDir, "local working directory")
	flags.StringVarP(&app.cfg.remoteWorkDir, "remoter.work.dir", "r", app.cfg.remoteWorkDir, "remote host working directory")
	flags.StringVar(&app.cfg.metrics.prefix, "register.prefix.metrics", app.cfg.metrics.prefix, "metrics name prefix")
	flags.BoolVar(&app.cfg.metrics.enabled, "register.metrics", app.cfg.metrics.enabled, "enable metrics")
	flags.BoolVar(&app.cfg.metrics.processMetrics, "register.process.metrics", app.cfg.metrics.processMetrics, "register process metrics")
	flags.BoolVar(&app.cfg.metrics.goMetrics, "register.go.metrics", app.cfg.metrics.goMetrics, "register Go metrics")
	flags.BoolVar(&app.cfg.metrics.serverMetrics, "register.server.metrics", app.cfg.metrics.serverMetrics, "register server metrics")
	flags.BoolVar(&app.cfg.components.webUIEnabled, "webui.enable", app.cfg.components.webUIEnabled, "enable web UI component")
}
