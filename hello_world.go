package main

import (
	"fmt"
	"time"

	"github.com/Hakitsyu/go-watermill-context-recovery/messaging"
	"github.com/ThreeDotsLabs/watermill/message"
)

const (
	helloWorldTopic       = "helloworld.topic"
	helloWorldHandlerName = "HelloWorld"
)

type HelloWorldMessage struct {
	Content string
}

type HelloWorldHandler struct{}

func newHelloWorldHandler() *HelloWorldHandler {
	return &HelloWorldHandler{}
}

func (h *HelloWorldHandler) Handle(msg *message.Message) error {
	time.Sleep(2 * time.Second)

	payload, err := messaging.ReadPayload[HelloWorldMessage](msg)
	if err != nil {
		return err
	}

	tenantId := msg.Context().Value(tenantIdContextKey)

	fmt.Println("Hello World:", payload.Content)
	fmt.Println("Tenant ID:", tenantId)

	return nil
}

func ConfigureHandler(hub messaging.Hub, router *message.Router) {
	handler := newHelloWorldHandler()

	router.AddConsumerHandler(
		helloWorldHandlerName,
		helloWorldTopic,
		hub,
		handler.Handle,
	)
}
