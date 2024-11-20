package state

import "time"

type Cbemobile struct {
	ExpireAt time.Duration `json:"expire_at"`
}
