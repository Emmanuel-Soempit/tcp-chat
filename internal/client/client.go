package client

import (
	"bufio"
	"net"
	"tcp-chat/internal/room"
	"tcp-chat/internal/trace"
	"tcp-chat/internal/utils/prompt"
)

// Client is a struct that represents a client in the chat application
type Client struct {
	Listener net.Listener
	Username string
	Trace    trace.Tracer
	Prompt   prompt.PromptHandler
	Room     *room.Room
}

func NewClient(listener net.Listener, username string, prompt prompt.PromptHandler) *Client {
	return &Client{
		Listener: listener,
		Username: username,
		Trace:    trace.Off(),
		Prompt:   prompt,
		Room:     room.NewRoom(prompt),
	}
}

func (c *Client) Receive() {
	c.Trace.Trace("Starting to receive messages...")
	go func() {
		for {
			conn, err := c.Listener.Accept()
			if err != nil {
				c.Trace.Trace("Error accepting connection: ", err)
				conn.Close()
			}
			if c.Room.Conn == nil {
				c.Room.Conn = conn
				go c.Room.Run()
			}
			c.Trace.Trace("Connection received successfully...")

			// go c.Prompt.DisplayMessage(conn, c.Username)
			scanner := bufio.NewScanner(conn)
			for scanner.Scan() {
				message := scanner.Text()
				c.Room.IncomingChan <- message
			}
		}
	}()
}

func (c *Client) Send(peerPort string) {

	var conn net.Conn
	var err error

	if peerPort != "" {
		c.Trace.Trace("Starting to send messages...")
		conn, err = net.Dial("tcp", ":"+peerPort)
		if err != nil {
			c.Trace.Trace("Error dialing peer: ", err)
			return
		}

		c.Room.Conn = conn
		go c.Room.Run()
		defer conn.Close()

		for {
			if c.Room.Conn != nil {
				// c.Prompt.HandleExit("You (from send): ")

				message, err := c.Prompt.RetrieveMessage("You (from send): ")
				if err != nil {
					c.Trace.Trace("Error retrieving message: ", err)
					return
				}
				c.Room.OutgoingChan <- message
			}

		}
	}

	for {
		_, err := c.Prompt.RetrieveMessage("Waiting...")
		if err != nil {
			c.Trace.Trace("Error retrieving message: ", err)
			return
		}
	}

}

// func handleIncoming(conn net.Conn) {
// 	defer conn.Close()
// 	fmt.Println("[Incoming] Connection from:", conn.RemoteAddr())
// 	scanner := bufio.NewScanner(conn)
// 	for scanner.Scan() {
// 		fmt.Println("[Peer]:", scanner.Text())
// 	}
// }
