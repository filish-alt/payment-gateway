package nexus

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type MessageType string

// Message is the Messages sent over the websocket
// Use Type to differ between different actions
type Message struct {
	ID   uuid.UUID       `json:"id"`
	Type MessageType     `json:"type"`
	Data json.RawMessage `json:"data"`
}
type ContextKey any

// MessageHandler is a function signature that is used to affect messages on the socket and triggered
// depending on the type
type MessageHandler func(ctx context.Context, message Message, c *Client)

const (
	Connect             MessageType = "connect"
	DisConnect          MessageType = "disconnect"
	BeforeDisConnect    MessageType = "before-disconnect"
	AcknowledgementType MessageType = "acknowledgement"
	CloseConnectionType MessageType = "close_connection"
)

// ClientList is a map used to help manage a map of clients
type clientList map[string]*Client
type roomList map[string]clientList

var (
	readLimit = 503145728 //this is in bytes this is 3 mb
)

// Client is a websocket client, basically they are a frontend system admin
//
//	moblile users, street pickup drivers etc...
type Client struct {
	sync.Mutex

	ID uuid.UUID
	// the websocket connection
	connection *websocket.Conn
	// Cron       *cron.Cron
	// manager is the manager used to manage the client
	Manager *Manager
	// egress is to mean outgoing, reverse of ingress(incomming)
	// egress is used to avoid concurrent writes on the WebSocket
	egress                 chan Response
	done                   chan int
	unacknowledgedMessages sync.Map
	// rooms is used to know what rooms a client should joined in
	Room string
}

// Manager manages clients
type Manager struct {
	// Clients  clientList
	roomList map[string]clientList
	// Using a syncMutex here to be able to lcok state before editing clients
	// We Could also use Channels to block
	sync.RWMutex
	upgrader websocket.Upgrader
	logger   zap.Logger
	// handlers are functions that are used to handle Events
	handlers            map[string]MessageHandler
	ackRecievedMessages bool
	ackSentMessages     bool
	ackInterval         time.Duration // default is 30 sec
}
