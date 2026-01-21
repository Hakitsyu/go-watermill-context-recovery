package messaging

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/message"
)

type ContextRecover interface {
	Recover(ctx context.Context, message *message.Message) context.Context
	Pass(ctx context.Context, message *message.Message)
}

type contextRecover struct {
	options []ContextRecover
}

func NewContextRecover(options ...ContextRecover) ContextRecover {
	return &contextRecover{
		options: options,
	}
}

func (c *contextRecover) Recover(ctx context.Context, message *message.Message) context.Context {
	for _, option := range c.options {
		ctx = option.Recover(ctx, message)
	}
	return ctx
}

func (c *contextRecover) Pass(ctx context.Context, message *message.Message) {
	for _, option := range c.options {
		option.Pass(ctx, message)
	}
}

func ContextRecoverMiddleware(contextRecover ContextRecover) func(message.HandlerFunc) message.HandlerFunc {
	return func(h message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			ctx := contextRecover.Recover(msg.Context(), msg)
			msg.SetContext(ctx)

			return h(msg)
		}
	}
}
