package nats

import (
	"context"

	natsgo "github.com/nats-io/nats.go"

	"simora/pkg/richerror"
)

type Publisher struct {
	js natsgo.JetStreamContext
}

func NewPublisher(js natsgo.JetStreamContext) *Publisher {
	return &Publisher{
		js: js,
	}
}

func (p *Publisher) Publish(
	ctx context.Context,
	subject string,
	data []byte,
) error {
	const op = "pkg.nats.Publisher.Publish"

	if ctx == nil {
		ctx = context.Background()
	}

	if p == nil || p.js == nil {
		err := richerror.New(op).
			WithKind(richerror.KindUnexpected).
			WithMessage(errJetStreamNil)

		return err
	}

	if subject == "" {
		err := richerror.New(op).
			WithKind(richerror.KindInvalid).
			WithMessage(errSubjectRequired)

		return err
	}

	_, err := p.js.Publish(
		subject,
		data,
		natsgo.Context(ctx),
	)
	if err != nil {
		rerr := richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(errPublishMessage)

		return rerr
	}

	return nil
}
