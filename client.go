package main

import (
	"fmt"
	"log"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var localClient mqtt.Client

// NewRemoteClient creates and connects to HiveMQ.
func NewRemoteClient() mqtt.Client {
	opts := mqtt.NewClientOptions()
	opts.AddBroker("tcp://broker.hivemq.com:1883")
	opts.SetClientID("golang-mqtt-app")
	opts.SetCleanSession(false) // Subscriptions survive disconnects.
	opts.OnConnect = onConnect
	opts.OnConnectionLost = onConnectionLost
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Remote connect failed: %v", token.Error())
	}
	return client
}

// NewLocalClient connects to embedded broker.
func NewLocalClient() {
	localOpts := mqtt.NewClientOptions().AddBroker("tcp://localhost:1884").SetClientID("local-publisher")
	localClient = mqtt.NewClient(localOpts)
	if token := localClient.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Local connect failed: %v", token.Error())
	}
}

// onConnect subscribes and publishes initial retained.
func onConnect(client mqtt.Client) {
	log.Println("Connected to remote broker")
	for _, topic := range topics {
		if token := client.Subscribe(topic, 1, messageHandler); token.Wait() && token.Error() != nil {
			log.Printf("Subscribe failed: %v", token.Error())
		} else {
			log.Printf("Subscribed to %s", topic)
		}
	}
	PublishRetained(client, topics[0], "25.0")
	PublishRetained(client, topics[1], "50.0")
}

func onConnectionLost(client mqtt.Client, err error) {
	log.Printf("Connection lost: %v", err)
}

// messageHandler updates state, forwards to local.
func messageHandler(client mqtt.Client, msg mqtt.Message) {
	payload := string(msg.Payload())
	log.Printf("Received: %s on %s", payload, msg.Topic())
	dataMutex.Lock()
	if msg.Topic() == topics[0] {
		fmt.Sscanf(payload, "%f", &currentData.Temperature)
	} else if msg.Topic() == topics[1] {
		fmt.Sscanf(payload, "%f", &currentData.Humidity)
	}
	dataMutex.Unlock()
	PublishRetained(localClient, msg.Topic(), payload)
}

// PublishRetained sends with retain=true.
func PublishRetained(client mqtt.Client, topic, payload string) {
	if token := client.Publish(topic, 1, true, payload); token.Wait() && token.Error() != nil {
		log.Printf("Publish failed: %v", token.Error())
	}
}