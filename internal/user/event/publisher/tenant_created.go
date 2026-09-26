package publisher

import (
	"context"
	"encoding/json"

	"simora/contract/events"
	"simora/pkg/nats"
	"simora/pkg/richerror"
)

const (
	errTenantCreatedMarshal = "failed to marshal tenant created event"
	errTenantCreatedPublish = "failed to publish tenant created event"
)

type TenantCreatedPublisher struct {
	publisher *nats.Publisher
}

func NewTenantCreatedPublisher(
	publisher *nats.Publisher,
) *TenantCreatedPublisher {
	return &TenantCreatedPublisher{
		publisher: publisher,
	}
}

func (p *TenantCreatedPublisher) PublishTenantCreated(
	ctx context.Context,
	event events.TenantCreated,
) error {
	const op = "user.event.publisher.TenantCreatedPublisher.PublishTenantCreated"

	data, err := json.Marshal(event)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(errTenantCreatedMarshal)
	}

	if err := p.publisher.Publish(
		ctx,
		events.SubjectTenantCreated,
		data,
	); err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage(errTenantCreatedPublish)
	}
	return nil
}
