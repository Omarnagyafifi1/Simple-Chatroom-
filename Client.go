package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"strings"
)

func main() {
	// Connect to the server
	client, err := rpc.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}
	defer client.Close()

	fmt.Println("Connected to server\n")

	reader := bufio.NewReader(os.Stdin)

	// Ask for user's name
	fmt.Print("Enter your name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	for {
		// Ask for message
		fmt.Print("Enter your message (or 'exit' to quit): ")
		message, _ := reader.ReadString('\n')
		message = strings.TrimSpace(message)

		// Exit condition
		if message == "exit" {
			fmt.Println("Exiting chat...")
			break
		}

		fullMessage := fmt.Sprintf("%s: %s", name, message)

		// Send message to server
		var chatHistory []string
		err = client.Call("ChatServer.SendMessage", struct{ Text string }{fullMessage}, &chatHistory)
		if err != nil {
			fmt.Println("Error sending message:", err)
			break
		}

		// Print chat history
		fmt.Println("----- Chat History -----")
		for _, msg := range chatHistory {
			fmt.Println(msg)
		}
		fmt.Println("-------------------------")
	}
}
