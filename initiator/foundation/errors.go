package foundation

import (
	"paymentgateway/platform/errorsp"
)

func InitErrorsp() errorsp.Errors {

	return errorsp.INIT()
}
