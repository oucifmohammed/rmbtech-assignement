package main

import (
	"encoding/json"
	"log"
	"net/http"
)

// ServeHTML returns dashboard page.
func ServeHTML(w http.ResponseWriter, r *http.Request) {
	html := `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>IoT Sensor Dashboard</title>
    <style>
        body { font-family: Arial, sans-serif; background: #f4f4f4; text-align: center; padding: 50px; }
        .container { background: white; padding: 20px; border-radius: 10px; box-shadow: 0 0 10px rgba(0,0,0,0.1); max-width: 400px; margin: auto; }
        h1 { color: #333; }
        .value { font-size: 2em; }
        .high { color: red; }
        .normal { color: green; }
    </style>
</head>
<body>
    <div class="container">
        <h1>IoT Sensor Data</h1>
        <p>Temperature: <span id="temp" class="value">Loading...</span> °C</p>
        <p>Humidity: <span id="hum" class="value">Loading...</span> %</p>
    </div>
    <script>
        function updateData() {
            fetch('/data')
                .then(response => response.json())
                .then(data => {
                    document.getElementById('temp').textContent = data.temperature.toFixed(1);
                    document.getElementById('hum').textContent = data.humidity.toFixed(1);
                    document.getElementById('temp').className = data.temperature > 25 ? 'value high' : 'value normal';
                    document.getElementById('hum').className = data.humidity > 50 ? 'value high' : 'value normal';
                })
                .catch(error => console.error('Error:', error));
        }
        setInterval(updateData, 5000); // Update every 5 seconds
        updateData(); // Initial load
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

// ServeData returns JSON.
func ServeData(w http.ResponseWriter, r *http.Request) {
	dataMutex.Lock()
	data := currentData
	dataMutex.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// StartWebServer runs HTTP.
func StartWebServer() {
	http.HandleFunc("/", ServeHTML)
	http.HandleFunc("/data", ServeData)
	log.Println("Web server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Web failed: %v", err)
	}
}