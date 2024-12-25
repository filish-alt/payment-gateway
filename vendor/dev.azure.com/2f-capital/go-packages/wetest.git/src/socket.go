package src

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/posener/wstest"
)

// Socket holds the web socket connection and it's methods.
type Socket struct {
	// Conn is the web socket connection. Its type is not guaranteed to stay the same.
	// So it should not be directly used.
	Conn *websocket.Conn
	// Config contains setup configurations.
	Config *websocket.Dialer
	// Response holds the response data from the web socket.
	// Currently, this is only updated for Connect method.
	Response *http.Response
}

// ConnectSocket establishes a new web socket connection with the given url.
// Note that it will use `a.Server` as the handler for the web socket connection.
func (a *ApiTest) ConnectSocket(url string, requestHeader http.Header, preDialSetup func() error) error {
	a.Socket.Config = wstest.NewDialer(a.Server)

	if preDialSetup != nil {
		if err := preDialSetup(); err != nil {
			return err
		}
	}

	conn, res, err := a.Socket.Config.Dial(url, requestHeader)
	if err != nil {
		return err
	}

	if res.StatusCode != http.StatusSwitchingProtocols {
		return fmt.Errorf("socket connection failed")
	}

	a.Socket.Conn = conn
	a.Socket.Response = res

	return nil
}
