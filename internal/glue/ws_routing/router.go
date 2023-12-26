package wsrouting

import "dev.azure.com/2f-capital/go-packages/nexus.git"

func RegisterWebsocketRoute(m nexus.NexusManager, routes []Routerws) {
	for _, r := range routes {
		m.OnMessage(r.MessageType, r.Handler)
	}
}

type Routerws struct {
	MessageType string
	Handler     nexus.MessageHandler
}
