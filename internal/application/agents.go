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
	return runtime.GOOS == "windows" || envEnabled("NMQ_GOPS_ENABLE", "DP_GOPROF_ENABLE")
}

func pyroscopeEnabledByEnvironment() bool {
	return envEnabled("NMQ_PYROSCOPE_ENABLE", "DP_PYROSCOPE_ENABLE")
}

func startPyroscope() error {
	address := firstEnvironmentValue("NMQ_PYROSCOPE_SERVER_ADDRESS", "DP_PYROSCOPE_SERVER_ADDRESS")
	if address == "" {
		return fmt.Errorf("NMQ_PYROSCOPE_SERVER_ADDRESS is empty")
	}
	if !check.IsValidPyroscopeAddress(address) {
		return fmt.Errorf("NMQ_PYROSCOPE_SERVER_ADDRESS is invalid: %s", address)
	}

	_, err := pyroscope.Start(pyroscope.Config{
		ApplicationName: "nmq.service",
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

func envEnabled(names ...string) bool {
	return strings.EqualFold(firstEnvironmentValue(names...), "true")
}

func firstEnvironmentValue(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}
