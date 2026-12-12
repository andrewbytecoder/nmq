package v2

import (
	"go.uber.org/zap/zapcore"
	"k8s.io/helm/pkg/downloader"

	"github.com/andrewbytecoder/nmq/pkg/utils"
)

func (h *HelmV2) DependencyUpdate(chartPath string) error {
	out := utils.NewZapWriter(h.logger, zapcore.InfoLevel)
	man := downloader.Manager{
		Out:       out,
		ChartPath: chartPath,
		HelmHome:  helmHome(),
		Getters:   getterProviders(),
	}
	return man.Update()
}

func (h *HelmV2) DependencyUpdateNoRefresh(chartPath string) error {
	out := utils.NewZapWriter(h.logger, zapcore.InfoLevel)
	man := downloader.Manager{
		Out:        out,
		ChartPath:  chartPath,
		HelmHome:   helmHome(),
		Getters:    getterProviders(),
		SkipUpdate: true,
	}
	return man.Update()
}

func (h *HelmV2) DependencyBuild(chartPath string) error {
	out := utils.NewZapWriter(h.logger, zapcore.InfoLevel)
	man := downloader.Manager{
		Out:        out,
		ChartPath:  chartPath,
		HelmHome:   helmHome(),
		Getters:    getterProviders(),
		SkipUpdate: true,
	}
	return man.Build()
}
