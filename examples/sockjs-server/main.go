package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/igm/sockjs-go/v3/sockjs"
)

// echoHandler echoes back any message received
func echoHandler(session sockjs.Session) {
	log.Println("New SockJS connection established")
	// Create a done channel to signal when the session ends
	done := make(chan struct{})

	// Main loop to handle incoming messages
	for {
		msg, err := session.Recv()
		if err != nil {
			log.Printf("Error receiving message: %v", err)
			close(done)
			break
		}

		log.Printf("Received message: %s", msg)
		echo := fmt.Sprintf("Echo: %s", msg)
		if err := session.Send(echo); err != nil {
			log.Printf("Error sending echo response: %v", err)
			close(done)
			break
		}
	}

	log.Println("SockJS connection closed")
}

func main() {
	// Create a new SockJS handler
	handler := sockjs.NewHandler("/sockjs", sockjs.DefaultOptions, echoHandler)

	// Set up HTTP server
	http.Handle("/sockjs/", handler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "index.html")
			return
		}
		http.NotFound(w, r)
	})

	// Start the server
	serverAddr := "localhost:8081"
	log.Printf("Starting SockJS server on http://%s", serverAddr)
	log.Printf("WebSocket endpoint: ws://%s/sockjs/websocket", serverAddr)

	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
