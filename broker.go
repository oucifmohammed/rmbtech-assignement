package main

import (
	"log"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

func StartEmbeddedBroker() {

	// Creates a new MQTT server instance using the Mochi library's New function.
	server := mqtt.New(nil)

	/*
		The AllowHook permits all connections (no auth required). 
		The underscore (_) ignores the return value, and nil uses default hook options.
	*/
	_ = server.AddHook(new(auth.AllowHook), nil)

	
	tcp := listeners.NewTCP(listeners.Config{ID: "local", Address: ":1884"})

	if err := server.AddListener(tcp); err != nil {
		log.Fatalf("Failed to add listener: %v", err)
	}

	go func() {
		if err := server.Serve(); err != nil {
			log.Fatalf("Broker failed: %v", err)
		}
	}()

	log.Println("Embedded MQTT broker started on :1884")
}