package main

import (
	"log"

	"github.com/moroz/opaque-demo/config"
	"github.com/moroz/opaque-demo/handlers"
)

func main() {
	opaqueServer, err := config.DefaultOpaqueServer()
	if err != nil {
		log.Fatal(err)
	}

	r := handlers.Router(opaqueServer)

	log.Fatal(r.Start(config.ListenOn))
}
