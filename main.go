package main

import (
	"context"
	"log"
	"time"

	"github.com/Hakitsyu/go-watermill-context-recovery/messaging"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

func main() {
	contextRecover := messaging.NewContextRecover(NewTenantIdContextRecover())
	hub := NewHub(contextRecover)

	router, err := NewRouter(contextRecover)
	if err != nil {
		log.Fatal(err)
	}

	ConfigureHandler(hub, router)

	go func() {
		if err := router.Run(context.Background()); err != nil {
			log.Fatal(err)
		}
	}()

	<-router.Running()

	PublishHelloWorldMessage(hub)

	time.Sleep(10 * time.Second)
}

func NewHub(contextRecover messaging.ContextRecover) messaging.Hub {
	pubSub := gochannel.NewGoChannel(
		gochannel.Config{
			OutputChannelBuffer: 100,
		},
		watermill.NopLogger{},
	)

	return messaging.NewHub(pubSub, contextRecover)
}

func NewRouter(contextRecover messaging.ContextRecover) (*message.Router, error) {
	router, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	if err != nil {
		return nil, err
	}

	router.AddMiddleware(
		middleware.Recoverer,
		middleware.CorrelationID,
		messaging.ContextRecoverMiddleware(contextRecover),
	)

	return router, nil
}

func PublishHelloWorldMessage(hub messaging.Hub) error {
	ctx := context.WithValue(context.Background(), tenantIdContextKey, "123")

	message, err := hub.NewMessage(ctx, HelloWorldMessage{
		Content: "Hi baby",
	})
	if err != nil {
		return err
	}

	return hub.Publish(helloWorldTopic, message)
}
