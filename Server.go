package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

// ChatServer holds the chat messages
type ChatServer struct {
	messages []string   // stores all chat messages
	lock     sync.Mutex // used to avoid concurrent write errors
}

// Message struct represents a single message from the client
type Message struct {
	Text string
}

// SendMessage adds a new message to the chat history and returns all messages
func (cs *ChatServer) SendMessage(msg Message, reply *[]string) error {
	cs.lock.Lock()
	defer cs.lock.Unlock()

	// Add the message to the list
	cs.messages = append(cs.messages, msg.Text)

	// Return full chat history
	*reply = cs.messages

	// Print message on server console
	fmt.Println(msg.Text)
	return nil
}

func main() {
	server := new(ChatServer)
	err := rpc.Register(server)
	if err != nil {
		fmt.Println("Error registering RPC:", err)
		return
	}

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		fmt.Println("Listen error:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server running on port 1234...")
	fmt.Println("----- Chat Room -----")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go rpc.ServeConn(conn)
	}
}
