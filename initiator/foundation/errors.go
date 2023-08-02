package foundation

import (
	"paymentgateway/platform"
	"paymentgateway/platform/errorsp"
)

func InitErrorsp() platform.Errors {
	return errorsp.INIT()
}
