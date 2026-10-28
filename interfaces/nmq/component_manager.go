package nmq

// ComponentState is owned by the application runtime, not by components.
type ComponentState string

const (
	StateRegistered   ComponentState = "registered"
	StateInitializing ComponentState = "initializing"
	StateInitialized  ComponentState = "initialized"
	StateStarting     ComponentState = "starting"
	StateRunning      ComponentState = "running"
	StateStopping     ComponentState = "stopping"
	StateStopped      ComponentState = "stopped"
	StateFailed       ComponentState = "failed"
)

type ComponentInfo struct {
	Name         string
	Version      string
	Dependencies []string
	State        ComponentState
}

// ComponentManager exposes read-only runtime information and process
// cancellation. Registration remains private to the composition root.
type ComponentManager interface {
	Component(name string) (ComponentInfo, bool)
	Components() []ComponentInfo
	Exit()
}
