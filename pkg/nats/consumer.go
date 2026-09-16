package nats

import (
	"context"

	natsgo "github.com/nats-io/nats.go"

	"simora/pkg/richerror"
)

type MessageHandler func(
	ctx context.Context,
	msg *natsgo.Msg,
) error

type Consumer struct {
	js natsgo.JetStreamContext
}

func NewConsumer(js natsgo.JetStreamContext) *Consumer {
	return &Consumer{
		js: js,
	}
}

func (c *Consumer) Subscribe(
	ctx context.Context,
	subject string,
	durableName string,
	handler MessageHandler,
) (*natsgo.Subscription, error) {
	const op = "pkg.nats.Consumer.Subscribe"

	if ctx == nil {
		ctx = context.Background()
	}

	if c == nil || c.js == nil {
		return nil, richerror.New(op).
			WithKind(richerror.KindUnexpected).
			WithMessage(errJetStreamNilConsumer)
	}

	if subject == "" {
		return nil, richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(errSubjectRequiredConsumer)
	}

	if durableName == "" {
		return nil, richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(errDurableNameRequired)
	}

	if handler == nil {
		return nil, richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(errHandlerRequired)
	}

	sub, err := c.js.Subscribe(
		subject,
		func(msg *natsgo.Msg) {
			if err := handler(ctx, msg); err != nil {
				return
			}

			_ = msg.Ack()
		},
		natsgo.ManualAck(),
		natsgo.Durable(durableName),
	)
	if err != nil {
		return nil, richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(errSubscribe)
	}

	return sub, nil
}
