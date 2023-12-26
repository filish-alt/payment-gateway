package router

import (
	wsrouting "paymentgateway/internal/glue/ws_routing"
	"paymentgateway/internal/handler/ws"

	"dev.azure.com/2f-capital/go-packages/nexus.git"
)

func InitWSRoute(manager nexus.NexusManager, stp ws.PaymentVerification) {
	userRoutes := []wsrouting.Routerws{
		{
			MessageType: "checkout:payment_verifier",
			Handler:     stp.GetSubscription,
		},
	}
	wsrouting.RegisterWebsocketRoute(manager, userRoutes)
}
