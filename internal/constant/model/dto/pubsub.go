package dto

import "context"

type PubSubEvent struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}

type ResponseHandler func(ctx context.Context, response []byte)
