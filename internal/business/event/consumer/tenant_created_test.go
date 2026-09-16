package consumer

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"

	"simora/contract/events"
	"simora/internal/business/application/business"
	"simora/internal/business/entity"
)

type bootstrapperSpy struct {
	request business.CreateRequest
}

func (s *bootstrapperSpy) Bootstrap(_ context.Context, request business.CreateRequest) (*entity.Business, error) {
	s.request = request
	return &entity.Business{TenantID: request.TenantID}, nil
}

func TestTenantCreatedConsumer_HandleMapsBootstrapEvent(t *testing.T) {
	spy := &bootstrapperSpy{}
	consumer := NewTenantCreatedConsumer(nil, spy)

	payload, err := json.Marshal(events.TenantCreated{
		TenantID:     42,
		Name:         "Simora Cafe",
		BusinessType: "food_and_beverage",
		Currency:     "IRR",
		Timezone:     "Asia/Tehran",
	})
	require.NoError(t, err)

	err = consumer.handle(context.Background(), &nats.Msg{Data: payload})
	require.NoError(t, err)
	require.Equal(t, business.CreateRequest{
		TenantID:     42,
		Name:         "Simora Cafe",
		BusinessType: entity.BusinessTypeFoodAndBeverage,
		Currency:     "IRR",
		Timezone:     "Asia/Tehran",
	}, spy.request)
}
