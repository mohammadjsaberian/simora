package consumer

import (
	"context"
	"encoding/json"

	natsgo "github.com/nats-io/nats.go"

	"simora/contract/events"
	"simora/internal/business/application/business"
	"simora/internal/business/entity"
	"simora/pkg/nats"
	"simora/pkg/richerror"
)

const (
	errTenantCreatedUnmarshal = "failed to unmarshal tenant created event"
)

type TenantCreatedConsumer struct {
	consumer *nats.Consumer
	service  TenantBootstrapper
}

type TenantBootstrapper interface {
	Bootstrap(ctx context.Context, req business.CreateRequest) (*entity.Business, error)
}

func NewTenantCreatedConsumer(
	consumer *nats.Consumer,
	service TenantBootstrapper,
) *TenantCreatedConsumer {
	return &TenantCreatedConsumer{
		consumer: consumer,
		service:  service,
	}
}

func (c *TenantCreatedConsumer) Subscribe(
	ctx context.Context,
) error {
	const op = "business.event.consumer.TenantCreatedConsumer.Subscribe"

	_, err := c.consumer.Subscribe(
		ctx,
		events.SubjectTenantCreated,
		"business-tenant-created",
		c.handle,
	)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage("failed to subscribe to tenant created event")
	}

	return nil
}

func (c *TenantCreatedConsumer) handle(
	ctx context.Context,
	msg *natsgo.Msg,
) error {
	const op = "business.event.consumer.TenantCreatedConsumer.handle"

	var event events.TenantCreated

	if err := json.Unmarshal(msg.Data, &event); err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindInvalid).
			WithMessage(errTenantCreatedUnmarshal)
	}

	_, err := c.service.Bootstrap(
		ctx,
		business.CreateRequest{
			TenantID:     event.TenantID,
			Name:         event.Name,
			BusinessType: tenantBusinessType(event.BusinessType),
			Currency:     event.Currency,
			Timezone:     event.Timezone,
		},
	)
	if err != nil {
		return richerror.New(op).
			WithErr(err).
			WithKind(richerror.KindUnexpected).
			WithMessage("failed to create business from tenant created event")
	}

	return nil
}

func tenantBusinessType(value string) entity.BusinessType {
	switch value {
	case "retail":
		return entity.BusinessTypeRetail
	case "food_and_beverage":
		return entity.BusinessTypeFoodAndBeverage
	case "education":
		return entity.BusinessTypeEducation
	case "healthcare":
		return entity.BusinessTypeHealthcare
	case "other":
		return entity.BusinessTypeOther
	default:
		return entity.BusinessType(value)
	}
}
