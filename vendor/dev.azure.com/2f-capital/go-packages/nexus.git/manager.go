package nexus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type ConnectFunc func(ctx context.Context, c *Client)
type ManagerOptions struct {
	AcknowledgeSentMessages        bool
	AcknowledgeRecievedMessages    bool
	MessageAcknowledgementInterval time.Duration
}
type NexusManager interface {
	ServeHTTP(wr http.ResponseWriter, r *http.Request)
	ServeHTTPWithGin(ctx *gin.Context)
	OnConnect(ConnectFunc)
	DisConnect(c *Client)
	Send(message Response, room string)
	SendSingle(message Response, cl *Client)
	BeforeDisConnect(handler MessageHandler)
	OnMessage(messageType string, handler MessageHandler)
	JoinRoom(room string, cleint *Client) bool
	RemoveFromRoom(ctx context.Context, room string, cleint *Client)
	JoinRooms(rooms []string, cleint *Client) bool
	GetAllClients() []*Client
	JoinAllRooms(cleint *Client) bool
	GetAllRooms() []string
	CheckClientIsActive(client *Client) bool
}
type ManagerConfig struct {
	Logger *zap.Logger // zap logger is the default logger
}

// NewManager is used to initialize all the values inside the manager
func NewManager(config ManagerConfig, opt ManagerOptions) (NexusManager, error) {
	m := &Manager{
		upgrader: websocket.Upgrader{
			// TODO:Apply the Origin Checker if necessary
			CheckOrigin:     func(r *http.Request) bool { return true },
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
		roomList:            make(roomList),
		handlers:            make(map[string]MessageHandler),
		ackInterval:         opt.MessageAcknowledgementInterval,
		ackRecievedMessages: opt.AcknowledgeRecievedMessages,
	}
	if config.Logger == nil {
		logger, err := zap.NewProduction()
		if err != nil {
			return &Manager{}, err
		}
		m.logger = *logger
		return m, nil
	}
	if opt.AcknowledgeSentMessages {
		m.OnMessage(string(AcknowledgementType), func(ctx context.Context, event Message, c *Client) {
			acknowledgeMessageHandler(event.ID, c)
		})
		m.ackSentMessages = true
	}

	m.logger = *config.Logger
	return m, nil

}
func (m *Manager) GetAllClients() []*Client {
	clientList := make([]*Client, 0, 10)
	for _, cl := range m.roomList {
		for _, c := range cl {
			clientList = append(clientList, c)
		}
	}
	return clientList
}

// will send messages to all the clients that are part of the room
func (m *Manager) Send(message Response, room string) {
	for _, cl := range m.roomList[room] {
		cl.SendMessage(message)
		if cl.Manager.ackSentMessages {
			cl.addUnAcknowledgeMessage(message)
		}
	}
}
func (m *Manager) CheckClientIsActive(c *Client) bool {
	for _, cl := range m.roomList[c.Room] {
		if cl.ID == c.ID {
			return true
		}
	}
	return false

}

// sendsingle send message back to a single client
func (m *Manager) SendSingle(message Response, cl *Client) {
	cl.SendMessage(message)
	if cl.Manager.ackSentMessages {
		cl.addUnAcknowledgeMessage(message)
	}
}

// Adds a client to a single room
// empty string is ignored
func (m *Manager) JoinRoom(room string, cleint *Client) bool {
	if room != "" {
		return m.addClientToRoom(room, cleint)
	}
	return false
}
func acknowledgeMessageHandler(id uuid.UUID, c *Client) {
	c.removeUnAcknowledgeMessage(id)
}

// OnConnect is a method that is used to set a function to be called right after a client is connected
// and the connection is upgraded
func (m *Manager) OnConnect(f ConnectFunc) {
	m.handlers[string(Connect)] = func(ctx context.Context, _ Message, cl *Client) {
		f(ctx, cl)
	}
}

// Adds a client to a every room
func (m *Manager) JoinAllRooms(cleint *Client) bool {
	return m.addClientToAllRooms(cleint)
}

// Gets all current rooms
func (m *Manager) GetAllRooms() []string {
	rooms := []string{}
	for k := range m.roomList {
		rooms = append(rooms, k)
	}
	return rooms
}

// Adds a client to multiple rooms
// empty room is ignored
func (m *Manager) JoinRooms(rooms []string, cleint *Client) bool {
	return m.addClientToRooms(rooms, cleint)
}

// OnMessage adds an message handler of the MessageHandler function
// to a specific event type..
// if event type with the same name is sumbitted repeatedly it is overwritten
func (m *Manager) OnMessage(messageType string, handler MessageHandler) {
	m.handlers[messageType] = handler
}
func (m *Manager) RemoveFromRoom(ctx context.Context, room string, c *Client) {
	h, ok := m.handlers[string(BeforeDisConnect)]
	if !ok {
		m.removeClient(c.Room, c)
	} else {
		h(ctx, Message{}, c)
		m.removeClient(c.Room, c)
	}
}

// routeMessage is used to make sure the correct message goes into the correct handler
func (m *Manager) routeMessage(ctx context.Context, payload []byte, c *Client) error {
	// Check if Handler is present in Map
	// Marshal incoming data into a Event struct
	var request Message
	if err := json.Unmarshal(payload, &request); err != nil {
		c.Manager.logger.Error("tried to read invalid message data", zap.Error(err))
		return err
	}
	if m.ackRecievedMessages {
		message := Message{
			ID:   request.ID,
			Type: MessageType(AcknowledgementType),
		}
		err := c.connection.WriteJSON(message)
		if err != nil {
			c.Manager.logger.Error("tried to send invalid message data", zap.Error(err))
		}
		c.Manager.logger.Info("acknowledged message recieved", zap.Any("id", message.ID))
	}
	handler, ok := m.handlers[string(request.Type)]
	if !ok {
		return fmt.Errorf("unsuported message")
	}
	// Execute the handler and return any nil
	handler(ctx, request, c)
	return nil

}

// ServeHTTP is a HTTP Handler can be used to upgrade a websocket connection
//
// it setup the client, the room
func (m *Manager) ServeHTTP(wr http.ResponseWriter, r *http.Request) {
	// Begin by upgrading the HTTP request
	conn, err := m.upgrader.Upgrade(wr, r, nil)
	if err != nil {
		return
	}
	// Create New Client
	client := NewClient(r.Context(), conn, m)
	if m.ackSentMessages {
		if m.ackInterval == 0 {
			m.ackInterval = 30 * time.Second
		}
		client.runServerSentMessageAcknowledgementService(r.Context(), m.ackInterval)
	}
	client.readMessages(r.Context())
}

// ServeHTTPWithGin is a Gin Handler can be used to upgrade a websocket connection
//
// it setup the client, the room
func (m *Manager) ServeHTTPWithGin(ctx *gin.Context) {
	// Begin by upgrading the HTTP request
	conn, err := m.upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		return
	}
	// Create New Client
	client := NewClient(ctx, conn, m)

	if m.ackSentMessages {
		if m.ackInterval == 0 {
			m.ackInterval = 30 * time.Second
		}
		client.runServerSentMessageAcknowledgementService(ctx, m.ackInterval)
	}
	client.readMessages(ctx)
}

// Disconnects the client from server
func (m *Manager) DisConnect(c *Client) {

	m.handlers[string(BeforeDisConnect)](context.Background(), Message{}, c)
	c.connection.Close()
}

// BeforeDisConnect a handler to be used every time client disconnects
//
// this could be used to do some cleanup functionality
// no message will be bassed to the handler
func (m *Manager) BeforeDisConnect(h MessageHandler) {
	m.handlers[string(BeforeDisConnect)] = h
}

func (m *Manager) addClientToRoom(room string, client *Client) bool {
	// Lock so we can manipulate safely
	m.Lock()
	defer m.Unlock()
	// check if client does not exist already
	// this is unlikely to happen because every time a connection is closed,
	// the client is deleted from the list
	if _, ok := m.roomList[room]; !ok {
		m.roomList[room] = make(clientList)
	}
	if _, ok := m.roomList[room][client.ID.String()]; !ok {
		// Add Client
		m.roomList[room][client.ID.String()] = client
	}
	return true
}

func (m *Manager) addClientToRooms(rooms []string, client *Client) bool {
	// Lock so we can manipulate safely
	m.Lock()
	defer m.Unlock()
	// check if client does not exist already
	// this is unlikely to happen because every time a connection is closed,
	// the client is deleted from the list
	for _, room := range rooms {
		if room == "" {
			continue
		}
		if _, ok := m.roomList[room]; !ok {
			m.roomList[room] = make(clientList)
		}
		if _, ok := m.roomList[room][client.ID.String()]; !ok {
			// Add Client
			m.roomList[room][client.ID.String()] = client
		}
	}
	return true
}
func (m *Manager) addClientToAllRooms(client *Client) bool {
	// Lock so we can manipulate safely
	m.Lock()
	defer m.Unlock()
	// check if client does not exist already
	// this is unlikely to happen because every time a connection is closed,
	// the client is deleted from the list
	for room := range m.roomList {
		if _, ok := m.roomList[room]; !ok {
			m.roomList[room] = make(clientList)
		}
		if _, ok := m.roomList[room][client.ID.String()]; !ok {
			// Add Client
			m.roomList[room][client.ID.String()] = client
		}
	}
	return true
}

// removeClient will remove the client and clean up
func (m *Manager) removeClient(room string, client *Client) {
	m.Lock()
	defer m.Unlock()

	// stop the acknowledgement service
	if m.ackSentMessages {
		client.done <- 1
	}
	delete(m.roomList[room], client.ID.String())
	// close connection
	err := client.connection.Close()
	if err != nil {
		m.logger.Warn("error while closing client connection", zap.Error(err))
	}
}
