package room

import (
	"fmt"
	"net"
	"tcp-chat/internal/trace"
	"tcp-chat/internal/utils/prompt"
)

type Room struct {
	IncomingChan chan string
	OutgoingChan chan string
	Conn         net.Conn
	Trace        trace.Tracer
	Prompt       prompt.PromptHandler
}

func NewRoom(prompt prompt.PromptHandler) *Room {
	return &Room{
		IncomingChan: make(chan string),
		OutgoingChan: make(chan string),
		Conn:         nil,
		Trace:        trace.Off(),
		Prompt:       prompt,
	}
}

func (r *Room) Run() {
	r.Trace.Trace("Room running...")
	if r.Conn == nil {
		r.Trace.Trace("No connection found")
		return
	}
	r.Trace.Trace("Connection found")
	for {
		select {
		case msg := <-r.IncomingChan:
			// Print message to console
			r.Trace.Trace("Received message: ", string(msg))
			fmt.Println("[Peer]:", msg)
			message, err := r.Prompt.RetrieveMessage("You (After Connect)")
			if err != nil {
				r.Trace.Trace("Error retrieving message: ", err)
				return
			}
			r.OutgoingChan <- message
		case msg := <-r.OutgoingChan:
			// Send message to client
			r.Trace.Trace("Sending message: ", string(msg))
			_, err := fmt.Fprintln(r.Conn, msg)
			if err != nil {
				r.Trace.Trace("Error sending message: ", err)
				return
			}
		}
	}
}

// Mask
type EmptyRoom struct{}

func (r *EmptyRoom) Run() {}

func Off() RoomImpl {
	return &EmptyRoom{}
}
