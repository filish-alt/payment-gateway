package main

import (
	"os"
	"paymentgateway/initiator"
)

func main() {
	if os.Getenv("environment") == "san" {
		initiator.InitiateSandBox()
		return
	}
	initiator.Initiate()
}

