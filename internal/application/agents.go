package application

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/andrewbytecoder/nmq/pkg/check"
	"github.com/google/gops/agent"
	"github.com/grafana/pyroscope-go"
)

func loadAgents(cfg Config) error {
	if cfg.enableGoPs && goPsEnabledByEnvironment() {
		if err := agent.Listen(agent.Options{}); err != nil {
			return fmt.Errorf("start gops agent: %w", err)
		}
	}

	if cfg.enablePyroscope && pyroscopeEnabledByEnvironment() {
		if err := startPyroscope(); err != nil {
			return err
		}
	}

	return nil
}

func goPsEnabledByEnvironment() bool {
	return runtime.GOOS == "windows" || strings.EqualFold(os.Getenv("DP_GOPROF_ENABLE"), "true")
}

func pyroscopeEnabledByEnvironment() bool {
	return strings.EqualFold(os.Getenv("DP_PYROSCOPE_ENABLE"), "true")
}

func startPyroscope() error {
	address := os.Getenv("DP_PYROSCOPE_SERVER_ADDRESS")
	if address == "" {
		return fmt.Errorf("DP_PYROSCOPE_SERVER_ADDRESS is empty")
	}
	if !check.IsValidPyroscopeAddress(address) {
		return fmt.Errorf("DP_PYROSCOPE_SERVER_ADDRESS is invalid: %s", address)
	}

	_, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: "dp.ncp.service",
		ServerAddress:   address,
		Logger:          pyroscope.StandardLogger,
		ProfileTypes: []pyroscope.ProfileType{
			pyroscope.ProfileCPU,
			pyroscope.ProfileAllocObjects,
			pyroscope.ProfileAllocSpace,
			pyroscope.ProfileInuseObjects,
			pyroscope.ProfileInuseSpace,
			pyroscope.ProfileGoroutines,
			pyroscope.ProfileMutexCount,
			pyroscope.ProfileMutexDuration,
			pyroscope.ProfileBlockCount,
			pyroscope.ProfileBlockDuration,
		},
	})
	if err != nil {
		return fmt.Errorf("start pyroscope: %w", err)
	}
	return nil
}
