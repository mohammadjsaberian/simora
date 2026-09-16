package nats

import (
	"fmt"

	natsgo "github.com/nats-io/nats.go"
)

type JetStream struct {
	js natsgo.JetStreamContext
}

func NewJetStream(client *Client) (*JetStream, error) {
	const op = "pkg.nats.NewJetStream"

	if client == nil || client.Conn() == nil {
		return nil, fmt.Errorf("%s: nats client is nil", op)
	}

	js, err := client.Conn().JetStream()
	if err != nil {
		return nil, fmt.Errorf("%s: create jetstream context: %w", op, err)
	}

	return &JetStream{
		js: js,
	}, nil
}

func (j *JetStream) Context() natsgo.JetStreamContext {
	return j.js
}
