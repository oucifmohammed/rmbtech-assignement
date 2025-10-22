# Disclaimer : I used LLM to understand the different parts of the code and organize the project properly.

# How the app works

- Sequence Diagram

```mermaid
sequenceDiagram
participant A as App (main.go)
participant B as HiveMQ Broker
participant C as Local Broker
participant D as Web Browser
participant E as MQTT Explorer

Note over A: 1. App starts all components
A->>A: Start local broker (port 1884)
A->>A: Connect remote client (HiveMQ)
A->>A: Connect local client

Note over A: 2. Data Simulation Loop (every 10s)
A->>B: Publish temp=25.5 (retained)
A->>B: Publish hum=52.3 (retained)
Note over A: 3. Subscription & Message Handling
B->>A: Sends temp=25.5 (topic match)
A->>A: messageHandler() → Update currentData
A->>C: Forward temp=25.5 (retained)
Note over A: 4. Web UI Polling (every 5s)
D->>A: GET /data
A->>D: JSON {temp:25.5, hum:52.3}
D->>D: Update display (green/red colors)
Note over E: 5. External MQTT Client
E->>C: Subscribe rmbtech/interview/rug/mohammedoucif/#
C->>E: temp=25.5 (retained, instant)
```

- Why two brokers ?

```mermaid
graph LR
    X[Your App] ---|Remote Storage<br/>Persistent| Y[HiveMQ Public]
    X ---|Local Access<br/>Real-time| Z[Embedded Broker]

    A[Web UI] -.-> X
    B[MQTT Explorer] -.-> Z
    C[IoT Devices] -.-> Z

    style Y fill:#ff9800
    style Z fill:#4caf50
```

- Data Journey

  1. Simulated: 25.5°C → HiveMQ topic (persistent storage)
  2. Received: App subscribes → gets 25.5°C instantly
  3. Processed: currentData.Temperature = 25.5 (thread-safe)
  4. Mirrored: Local broker gets 25.5°C (retained)
  5. Displayed: Web UI shows 25.5°C (green, <25°C)
  6. Accessible: MQTT Explorer sees 25.5°C (localhost:1884)

- Key features
  | Feature | How It Works | Why Important |
  |---|---|---|
  | Persistent Sessions | setting CleanSession to false when creating the remote client | Subscriptions survive disconnects |
  | Retained Messages | Publish(topic, 1, true, payload) | New subscribers get last value instantly |
  | Thread Safety | dataMutex.Lock()/Unlock() | Multiple goroutines safely update state |
  | Data Mirroring | HiveMQ → Local broker forwarding | Local access without internet |
  | Real-time Updates | MQTT push + HTTP polling | Instant web UI + device updates |

# How the app is made

- [main.go](./main.go) - App Orchestrator : it starts all components and handles shutdown.

```go
func main() {
    StartEmbeddedBroker() // Local MQTT broker
    NewLocalClient() // Connect to local broker
    client := NewRemoteClient() // Connect to HiveMQ
    go SimulateData(client) // Generate sensor data
    go StartWebServer() // Web dashboard
}
```

- [broker.go](./broker.go) - Local MQTT Broker : it runs embedded Mochi MQTT server on port 1884.

```go
func StartEmbeddedBroker() {
    server := mqtt.New(nil)           // Create broker
    server.AddHook(new(auth.AllowHook)) // Allow all connections
    tcp := listeners.NewTCP(":1884")  // Listen on port 1884
    server.AddListener(tcp)           // Add TCP listener
    go server.Serve()                 // Start in background
}
```

- [client.go](./client.go) - MQTT Connections & Message Handling : it connects to brokers, handles messages, forwards data.

```go
func NewRemoteClient() mqtt.Client     // Connects to HiveMQ
func NewLocalClient()                  // Connects to local broker
func onConnect(client)                 // Subscribes to topics on connect
func messageHandler(msg)               // Updates data, forwards to local
func PublishRetained(client, topic)    // Publishes with retain=true
```

- [data.go](./data.go) - Sensor Data & State : it defines data structure, simulates sensor readings.

```go
type SensorData struct {
    Temperature float64 `json:"temperature"`
    Humidity    float64 `json:"humidity"`
}
var currentData SensorData
var dataMutex sync.Mutex

func SimulateData(client)  // Publishes random temp/humidity every 10s
```

- [web.go](./web.go) - Web Dashboard : it serves HTML dashboard and JSON data endpoint.

```go
func ServeHTML()     // Returns dashboard page
func ServeData()     // Returns currentData as JSON
func StartWebServer() // Runs HTTP server on :8080
```

# How to use it

- To run the app use commands based on what operating system you are using

  - Linux
    1. chmod +x mqtt-app-linux
    2. ./mqtt-app-linux
  - macOS
    1. chmod +x mqtt-app-macos
    2. ./mqtt-app-macos
  - Windows
    - mqtt-app.exe

- 3 Ways to View Data
  | Method | URL/Connection | What You See |
  |---|---|---|
  | Web Dashboard | http://localhost:8080 | Live temp/humidity with colors |
  | Local MQTT | localhost:1884 | Raw MQTT messages in [MQTT Explorer](https://mqtt-explorer.com/) |
  | Remote MQTT | broker.hivemq.com:1883 | Persistent storage (our topics), you can also see MQTT messages in [MQTT Explorer](https://mqtt-explorer.com/) |

- The steps to test it with MQTT Explorer
  1. Install: Download from @mqtt-explorer.com
  2. Connect:
     - Local: Host localhost, Port 1884, no credentials.
     - Remote: Host broker.hivemq.com, Port 1883, no credentials.
  3. Subscribe: Add rmbtech/interview/rug/mohammedoucif/# to see temperature/humidity updates.
  4. Test: View real-time messages; publish (e.g., "30.5" to temperature) to test app.
