package ws

import (
	"context"

	"dev.azure.com/2f-capital/go-packages/nexus.git"
)

type PaymentVerification interface {
	GetSubscription(ctx context.Context, message nexus.Message, cl *nexus.Client)
}
