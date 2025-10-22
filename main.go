package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

const yourName = "mohammedoucif"

var topics = []string{
	fmt.Sprintf("rmbtech/interview/rug/%s/temperature", yourName),
	fmt.Sprintf("rmbtech/interview/rug/%s/humidity", yourName),
}

func main() {
	StartEmbeddedBroker() // From broker.go
	NewLocalClient()      // From client.go
	client := NewRemoteClient()
	go SimulateData(client) // From data.go
	go StartWebServer()     // From web.go

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)
	<-sigs
	log.Println("Shutting down...")
	client.Disconnect(250)
	localClient.Disconnect(250)
}