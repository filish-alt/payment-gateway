package nexus

import (
	"context"
	"fmt"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// NewClient is used to initialize a new Client with all required values initialized
func NewClient(ctx context.Context, conn *websocket.Conn, manager *Manager) *Client {
	c := &Client{
		connection: conn,
		Manager:    manager,
		egress:     make(chan Response),
		done:       make(chan int),
		ID:         uuid.New(),
	}
	// call on connect with the client
	onConnectHandler, ok := c.Manager.handlers[string(Connect)]
	if ok {
		// no message is passed to the connect handler
		onConnectHandler(ctx, Message{}, c)
	}
	c.connection.SetCloseHandler(func(code int, text string) error {
		closeNormalClosure := websocket.FormatCloseMessage(code, text)
		if err := c.connection.WriteControl(websocket.CloseMessage,
			closeNormalClosure, time.Now().Add(time.Second)); err != nil {
			return err
		}
		return nil
	})

	return c
}

// readMessages will start the client to read messages and handle them
// appropriately.
// This is supposed to be run as a goroutine
func (c *Client) readMessages(ctx context.Context) {
	defer func() {
		// Graceful Close the Connection once this
		// function is done
		c.Manager.RemoveFromRoom(ctx, c.Room, c)
	}()
	// Set Max Size of Messages in Bytes
	// This is to prevent the RAM from being flooded with huge data
	c.connection.SetReadLimit(int64(readLimit))
	// Loop Forever
	for {
		_, payload, err := c.connection.ReadMessage()
		if err != nil {
			if err == websocket.ErrReadLimit {
				// send error message back to the client
				c.Manager.Send(Response{
					OK: false,
					Error: &ErrorResponse{
						Code:    404,
						Message: fmt.Sprintf("file size more than allowed:>%v", readLimit),
					},
				}, c.Room)

				continue
			}
			c.handleWebsocketErrors(err)

			return
		}

		if payload == nil {
			continue
		}

		startTime := time.Now()
		requestID := uuid.NewString()
		newCtx := context.WithValue(
			context.WithValue(
				ctx, ContextKey("x-ws-request-id"), requestID),
			ContextKey("request-start-time"), startTime)
		if err := c.Manager.routeMessage(newCtx, payload, c); err != nil {
			c.Manager.logger.Warn("failed to route websocket request to its message handler", zap.Error(err))
		}

		latency := time.Since(startTime)
		c.Manager.logger.Debug("client message processed",
			zap.Any("request-start-time", startTime),
			zap.Int64("request-latency", latency.Milliseconds()),
			zap.String("x-ws-request-id", requestID),
		)
	}
}
func (c *Client) addUnAcknowledgeMessage(message Response) {
	if message.ID != uuid.Nil {
		c.unacknowledgedMessages.Store(message.ID, message)
	}
	c.Manager.logger.Warn("aknowledgment not added to message due to nill id", zap.Any("id", message.ID))
}
func (c *Client) removeUnAcknowledgeMessage(id uuid.UUID) {
	c.unacknowledgedMessages.Delete(id)
}

// sends unacknowledge messages repeatedly based on the acknowledgement interval
// acknowledment has to be sent from the client by type "acknowledgement" to stop recifing specific messages with message id
func (c *Client) runServerSentMessageAcknowledgementService(ctx context.Context, ackInterval time.Duration) {
	go func(c *Client) {
		ticker := time.NewTicker(ackInterval)
		c.Manager.logger.Info("running server sent message acknowledgement service", zap.Any("interval", ackInterval))
		for {
			select {
			case <-ticker.C:
				c.unacknowledgedMessages.Range(func(key, value any) bool {
					message, ok := value.(Response)
					if !ok {
						c.Manager.logger.Error("could not found map value to acknowledgement message type", zap.Any("key", key))
						return false
					}
					c.SendMessage(message)
					c.Manager.logger.Info("sent server message acknowledgement", zap.Any("id", message.ID))
					return true
				})
			case <-c.done:
				return
			}

		}
	}(c)

}
func (c *Client) SendMessage(message Response) {
	c.Lock()
	defer c.Unlock()

	err := c.connection.WriteJSON(message)
	if err != nil {
		c.handleWebsocketErrors(err)
		return
	}
}

func (c *Client) handleWebsocketErrors(err error) {
	// If Connection is closed, we will Receive an error here
	// We only want to log Strange errors, but simple Disconnection
	if err == websocket.ErrCloseSent {
		c.Manager.logger.Error("websocket write on a closed pipe", zap.Error(err))
		return
	}
	if websocket.IsCloseError(err, websocket.CloseNormalClosure,
		websocket.CloseGoingAway, websocket.CloseAbnormalClosure, websocket.CloseNoStatusReceived) {
		c.Manager.logger.Error("websocket connection closed", zap.Error(err))
		return
	}
	if err == syscall.EPIPE {
		c.Manager.logger.Error("unable to read/write message", zap.Error(err))
		return
	}
	if err == syscall.ECONNRESET {
		c.Manager.logger.Error("unable to read/write message", zap.Error(err))
		return
	}
	if websocket.IsUnexpectedCloseError(err, websocket.CloseInternalServerErr,
		websocket.CloseMessageTooBig, websocket.CloseUnsupportedData, websocket.CloseNoStatusReceived) {
		c.Manager.logger.Error("unable to read/write message", zap.Error(err))
		return
	}

	c.Manager.logger.Error("failed to read/write websocket message", zap.Error(err))
}
