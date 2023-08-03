package dto

import (
	"time"
)

type HttpTransport struct {
	MaxIdleConnsPerHost int
	MaxIdleConns        int
	DialTimeout         time.Duration
	DialKeepAlive       time.Duration
	TLSHandshakeTimeout time.Duration
	TimeOut             time.Duration
}
