package main

import (
	"log"

	"github.com/moroz/opaque-demo/config"
	"github.com/moroz/opaque-demo/handlers"
)

func main() {
	r := handlers.Router()
	log.Fatal(r.Start(config.ListenOn))
}
