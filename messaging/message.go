package messaging

import (
	"context"
	"fmt"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
)

type MessageProvider interface {
	NewMessage(ctx context.Context, payload any) (*message.Message, error)
}

type messageProvider struct {
	contextRecover ContextRecover
}

func newMessageProvider(contextRecover ContextRecover) MessageProvider {
	return &messageProvider{
		contextRecover: contextRecover,
	}
}

func (p *messageProvider) NewMessage(ctx context.Context, payload any) (*message.Message, error) {
	b, err := WritePayload(payload)
	if err != nil {
		return nil, fmt.Errorf("write payload: %w", err)
	}

	message := message.NewMessage(watermill.NewUUID(), b)

	p.contextRecover.Pass(ctx, message)

	return message, nil
}
