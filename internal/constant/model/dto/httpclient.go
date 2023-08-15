package dto

import (
	"time"
)

type HTTPTransport struct {
	MaxIdleConnsPerHost int
	MaxIdleConns        int
	DialTimeout         time.Duration
	DialKeepAlive       time.Duration
	TLSHandshakeTimeout time.Duration
	TimeOut             time.Duration
}
