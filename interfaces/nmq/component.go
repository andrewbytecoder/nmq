// Package nmq defines the contracts shared by the NMQ application and its components.
package nmq

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type ServiceResolver interface {
	Resolve(name string) (any, bool)
}

// Context exposes process-scoped facilities to components without exposing the
// concrete application implementation.
type Context interface {
	ServiceResolver
	GetContext() context.Context
	GetLogger() *zap.Logger
	Exit()
	Submit(task func()) error
	GetConfigFile() string
	GetCertPath() string
	GetWorkDir() string
	GetRemoterWorkDir() string
}

// Component is the lifecycle contract implemented by every NMQ component.
// Dependencies must contain component names, not service names.
type Component interface {
	Name() string
	Dependencies() []string
	Init(Context) error
	Start(context.Context) error
	Stop(context.Context) error
}

// Versioned is implemented by components that publish version metadata.
type Versioned interface {
	Version() string
}

// ServiceProvider publishes component-owned services after Init succeeds.
// Service names must be unique across the process.
type ServiceProvider interface {
	Services() map[string]any
}

// CommandProvider lets a component contribute Cobra commands without mutating
// the root command from its constructor.
type CommandProvider interface {
	Commands() []*cobra.Command
}

// Base contains the process facilities commonly needed by a component.
// The application binds it during Init so constructors stay side-effect free.
type Base struct {
	NmqCtx Context
	Log    *zap.Logger
}

func (b *Base) Bind(ctx Context) {
	b.NmqCtx = ctx
	b.Log = ctx.GetLogger()
}

// Require resolves a service and verifies its concrete interface type.
func Require[T any](resolver ServiceResolver, name string) (T, error) {
	var zero T

	service, ok := resolver.Resolve(name)
	if !ok || service == nil {
		return zero, fmt.Errorf("required service %q is unavailable", name)
	}

	value, ok := service.(T)
	if !ok {
		return zero, fmt.Errorf("service %q has type %T, not the requested type", name, service)
	}

	return value, nil
}
