package messaging

import (
	"encoding/json"

	"github.com/ThreeDotsLabs/watermill/message"
)

type PayloadSerializer interface {
	Serialize(v any) ([]byte, error)
}

type PayloadDeserializer interface {
	Deserialize(b []byte, v any) error
}

var (
	MessagePayloadSerializer   PayloadSerializer   = newJsonPayload()
	MessagePayloadDeserializer PayloadDeserializer = newJsonPayload()
)

type jsonPayload struct{}

func newJsonPayload() *jsonPayload {
	return &jsonPayload{}
}

func (s *jsonPayload) Serialize(v any) ([]byte, error) {
	return json.Marshal(v)
}

func (s *jsonPayload) Deserialize(b []byte, v any) error {
	return json.Unmarshal(b, v)
}

func ReadPayload[T any](m *message.Message) (T, error) {
	var t T
	if err := MessagePayloadDeserializer.Deserialize(m.Payload, &t); err != nil {
		return t, err
	}
	return t, nil
}

func WritePayload[T any](v T) ([]byte, error) {
	b, err := MessagePayloadSerializer.Serialize(v)
	if err != nil {
		return nil, err
	}
	return b, nil
}
