package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

type SensorData struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
}

var currentData SensorData
var dataMutex sync.Mutex

// SimulateData runs loop to generate/publish data.
func SimulateData(client mqtt.Client) {
	for {
		temp := 20 + rand.Float64()*10
		hum := 40 + rand.Float64()*20
		PublishRetained(client, topics[0], fmt.Sprintf("%.1f", temp))
		PublishRetained(client, topics[1], fmt.Sprintf("%.1f", hum))
		time.Sleep(10 * time.Second)
	}
}