package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"tcp-chat/internal/client"
	"tcp-chat/internal/trace"
	"tcp-chat/internal/utils/prompt"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	prompt := prompt.NewPrompt(reader)

	listenPort, err := prompt.RetrievePort("Enter your listening port: ")
	if err != nil {
		log.Fatal(err)
	}

	peerPort, err := prompt.RetrievePort("Enter the port of the peer: ")
	if err != nil {
		log.Fatal(err)
	}

	ln, err := net.Listen("tcp", ":"+listenPort)
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	// Create the room

	// Create the client
	c := client.NewClient(ln, "John", prompt)
	c.Trace = trace.New(os.Stdout)

	go c.Room.Run()

	c.Receive()
	c.Send(peerPort)

}
