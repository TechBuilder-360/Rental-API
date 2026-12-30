package mock

import (
	"context"

	"github.com/TechBuilder-360/Rental-API/pkg/domain/email"
)

func (m *mock) Send(ctx context.Context, payload email.Message) error {
	return nil
}
