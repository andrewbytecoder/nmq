package application

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	component "github.com/andrewbytecoder/nmq/interfaces/nmq"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type fakeComponent struct {
	name         string
	dependencies []string
	services     map[string]any
	commands     []*cobra.Command
	init         func(component.Context) error
	start        func(context.Context) error
	stop         func(context.Context) error
}

func (item *fakeComponent) Name() string               { return item.name }
func (item *fakeComponent) Dependencies() []string     { return item.dependencies }
func (item *fakeComponent) Services() map[string]any   { return item.services }
func (item *fakeComponent) Commands() []*cobra.Command { return item.commands }

func (item *fakeComponent) Init(ctx component.Context) error {
	if item.init != nil {
		return item.init(ctx)
	}
	return nil
}

func (item *fakeComponent) Start(ctx context.Context) error {
	if item.start != nil {
		return item.start(ctx)
	}
	return nil
}

func (item *fakeComponent) Stop(ctx context.Context) error {
	if item.stop != nil {
		return item.stop(ctx)
	}
	return nil
}

func newTestApplication(t *testing.T) *Application {
	t.Helper()
	app, err := New(WithLogger(zap.NewNop()), WithGoPs(false), WithPyroscope(false))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	app.prepared = true
	return app
}

func TestResolveOrderUsesDeclaredDependencies(t *testing.T) {
	app := newTestApplication(t)
	components := []*fakeComponent{
		{name: "api", dependencies: []string{"core"}},
		{name: "network"},
		{name: "core", dependencies: []string{"network"}},
	}
	for _, item := range components {
		if err := app.Register(item); err != nil {
			t.Fatalf("Register(%s) error = %v", item.name, err)
		}
	}

	order, err := app.resolveOrder()
	if err != nil {
		t.Fatalf("resolveOrder() error = %v", err)
	}
	if want := []string{"network", "core", "api"}; !reflect.DeepEqual(order, want) {
		t.Fatalf("resolveOrder() = %v, want %v", order, want)
	}
}

func TestResolveOrderRejectsMissingDependencyAndCycle(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		app := newTestApplication(t)
		if err := app.Register(&fakeComponent{name: "api", dependencies: []string{"core"}}); err != nil {
			t.Fatal(err)
		}
		_, err := app.resolveOrder()
		if err == nil || !strings.Contains(err.Error(), "unregistered") {
			t.Fatalf("resolveOrder() error = %v, want unregistered dependency", err)
		}
	})

	t.Run("cycle", func(t *testing.T) {
		app := newTestApplication(t)
		if err := app.Register(
			&fakeComponent{name: "a", dependencies: []string{"b"}},
			&fakeComponent{name: "b", dependencies: []string{"a"}},
		); err != nil {
			t.Fatal(err)
		}
		_, err := app.resolveOrder()
		if err == nil || !strings.Contains(err.Error(), "cycle") {
			t.Fatalf("resolveOrder() error = %v, want dependency cycle", err)
		}
	})
}

func TestCommandOwnsLifecycleAndServices(t *testing.T) {
	app := newTestApplication(t)
	events := make([]string, 0, 7)

	core := &fakeComponent{
		name:     "core",
		services: map[string]any{"storage": "ready"},
		init: func(component.Context) error {
			events = append(events, "init:core")
			return nil
		},
		start: func(context.Context) error {
			events = append(events, "start:core")
			return nil
		},
		stop: func(context.Context) error {
			events = append(events, "stop:core")
			return nil
		},
	}
	api := &fakeComponent{
		name:         "api",
		dependencies: []string{"core"},
		init: func(ctx component.Context) error {
			if _, err := component.Require[string](ctx, "storage"); err != nil {
				return err
			}
			events = append(events, "init:api")
			return nil
		},
		start: func(context.Context) error {
			events = append(events, "start:api")
			return nil
		},
		stop: func(context.Context) error {
			events = append(events, "stop:api")
			return nil
		},
	}
	api.commands = []*cobra.Command{{
		Use: "serve",
		RunE: func(*cobra.Command, []string) error {
			events = append(events, "run")
			return nil
		},
	}}

	if err := app.Register(api, core); err != nil {
		t.Fatal(err)
	}
	app.RootCommand().SetArgs([]string{"serve"})
	if err := app.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}

	want := []string{
		"init:core", "init:api",
		"start:core", "start:api",
		"run",
		"stop:api", "stop:core",
	}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestStartFailureRollsBackInReverseOrder(t *testing.T) {
	app := newTestApplication(t)
	events := make([]string, 0, 4)

	core := &fakeComponent{
		name: "core",
		start: func(context.Context) error {
			events = append(events, "start:core")
			return nil
		},
		stop: func(context.Context) error {
			events = append(events, "stop:core")
			return nil
		},
	}
	api := &fakeComponent{
		name:         "api",
		dependencies: []string{"core"},
		start: func(context.Context) error {
			events = append(events, "start:api")
			return errors.New("listen failed")
		},
		stop: func(context.Context) error {
			events = append(events, "stop:api")
			return nil
		},
		commands: []*cobra.Command{{Use: "serve", RunE: func(*cobra.Command, []string) error { return nil }}},
	}

	if err := app.Register(core, api); err != nil {
		t.Fatal(err)
	}
	app.RootCommand().SetArgs([]string{"serve"})
	err := app.ExecuteContext(context.Background())
	if err == nil || !strings.Contains(err.Error(), "listen failed") {
		t.Fatalf("ExecuteContext() error = %v, want listen failure", err)
	}

	want := []string{"start:core", "start:api", "stop:api", "stop:core"}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func TestHelpDoesNotStartComponents(t *testing.T) {
	app := newTestApplication(t)
	started := false
	if err := app.Register(&fakeComponent{
		name: "core",
		start: func(context.Context) error {
			started = true
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	app.RootCommand().SetArgs([]string{"help"})
	if err := app.ExecuteContext(context.Background()); err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}
	if started {
		t.Fatal("help command started components")
	}
}
