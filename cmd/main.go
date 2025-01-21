package main

import (
	"log"
	"os"
	"paymentgateway/initiator"
)

func main() {
	if os.Getenv("environment") == "san" {
		log.Println("Sandbox environment detected. Initializing sandbox...")
		initiator.InitiateSandBox()
		
		return
	}
	
	initiator.Initiate()
}
