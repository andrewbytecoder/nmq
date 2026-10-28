package mq

import (
	"context"

	"github.com/andrewbytecoder/nmq/interfaces"
	"github.com/andrewbytecoder/nmq/interfaces/nmq"
	"go.uber.org/zap"
)

type MessageQueueComponent struct {
	nmq.Base
	log *zap.Logger
}

func New() *MessageQueueComponent {
	return &MessageQueueComponent{}
}

func (component *MessageQueueComponent) Name() string { return interfaces.MqComponentName }

func (component *MessageQueueComponent) Version() string { return "1.0.0" }

func (component *MessageQueueComponent) Dependencies() []string { return nil }

func (component *MessageQueueComponent) Init(ctx nmq.Context) error {
	component.Bind(ctx)
	return nil
}

func (component *MessageQueueComponent) Services() map[string]any {
	return map[string]any{}
}

func (component *MessageQueueComponent) Start(context.Context) error { return nil }

func (component *MessageQueueComponent) Stop(context.Context) error { return nil }
