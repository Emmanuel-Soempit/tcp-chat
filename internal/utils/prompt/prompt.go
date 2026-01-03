package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"tcp-chat/internal/trace"
)

type Prompt struct {
	reader *bufio.Reader
	Trace  trace.Tracer
}

func NewPrompt(reader *bufio.Reader) PromptHandler {
	return &Prompt{
		reader: reader,
		Trace:  trace.New(os.Stdout),
	}
}

func (p *Prompt) RetrievePort(prompt string) (string, error) {
	fmt.Println(prompt)
	reader, err := p.reader.ReadString('\n')
	if err != nil {
		p.Trace.Trace("Error reading port: ", err)
		return "", err
	}
	peerPort := strings.TrimSpace(reader)
	return peerPort, nil
}

func (p *Prompt) RetrieveMessage(prompt string) (string, error) {
	fmt.Println(prompt)
	reader, err := p.reader.ReadString('\n')
	if err != nil {
		p.Trace.Trace("Error reading message: ", err)
		return "", err
	}
	message := strings.TrimSpace(reader)
	return message, nil
}

func (p *Prompt) HandleExit(prompt string) error {
	fmt.Print("You: ")
	msg, err := p.reader.ReadString('\n')
	if err != nil {
		p.Trace.Trace("Error reading message: ", err)
		return err
	}
	msg = strings.TrimSpace(msg)

	if msg == "/quit" {
		fmt.Println("Exiting...")
		return errors.New("exiting")
	}
	return nil
}

func (p *Prompt) SendMessage(conn net.Conn, message string) error {
	_, err := fmt.Fprintln(conn, message)
	return err
}

func (p *Prompt) DisplayMessage(conn net.Conn, message string) {
	defer conn.Close()
	fmt.Println("[Incoming] Connection from:", conn.RemoteAddr())
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println("[Peer]:", scanner.Text())
		message, er := p.RetrieveMessage("You (After Connect)")
		if er != nil {
			p.Trace.Trace("Error occured", er)
		}
		err := p.SendMessage(conn, message)
		if err != nil {
			p.Trace.Trace("Error occured", err)
		}
	}
}

// Todo, use channel
