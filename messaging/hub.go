package messaging

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/message"
)

type PubSub interface {
	message.Publisher
	message.Subscriber
}

type Hub interface {
	PubSub
	MessageProvider
}

type hub struct {
	pubSub          PubSub
	messageProvider MessageProvider
}

func (h *hub) Publish(topic string, messages ...*message.Message) error {
	return h.pubSub.Publish(topic, messages...)
}

func (h *hub) Subscribe(ctx context.Context, topic string) (<-chan *message.Message, error) {
	return h.pubSub.Subscribe(ctx, topic)
}

func (h *hub) NewMessage(ctx context.Context, payload any) (*message.Message, error) {
	return h.messageProvider.NewMessage(ctx, payload)
}

func (h *hub) Close() error {
	if err := h.pubSub.Close(); err != nil {
		return err
	}
	return nil
}

func NewHub(pubSub PubSub, contextRecover ContextRecover) *hub {
	messageProvider := newMessageProvider(contextRecover)

	return &hub{
		pubSub:          pubSub,
		messageProvider: messageProvider,
	}
}
