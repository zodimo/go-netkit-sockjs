package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/zodimo/go-netkit-sockjs/client"
)

func main() {

	url := "http://localhost:8081/sockjs"

	client := client.NewClient(url)

	receiver, err := client.Connect(context.Background())
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	application := NewApplication()
	receiver.Receive(application)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("Shutting down...")
	application.Shutdown()

}
