package prompt

import "net"

type PromptHandler interface {
	RetrievePort(prompt string) (string, error)
	RetrieveMessage(prompt string) (string, error)
	HandleExit(prompt string) error
	SendMessage(conn net.Conn, message string) error
	DisplayMessage(conn net.Conn, message string)
}
