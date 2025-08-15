package main

import (
	"fmt"
	"math/rand"
	"os"
	"sync"
	"testing"

	"github.com/filipemd/agar-go/server/protocol"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

const port = 8080

var connection_mutex sync.Mutex

func connect_to_server(t *testing.T) *websocket.Conn {
	connection_mutex.Lock()
	defer connection_mutex.Unlock()

	c, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://localhost:%d/ws", port), nil)
	if err != nil {
		t.Fatal("dial:", err)
	}

	return c
}

func write_message_to_server(c *websocket.Conn, message []byte, t *testing.T) {
	connection_mutex.Lock()
	err := c.WriteMessage(websocket.BinaryMessage, message)
	connection_mutex.Unlock()
	if err != nil {
		t.Fatal("Error writing to server:", err)
	}
}

func send_prot_to_server(c *websocket.Conn, m proto.Message, t *testing.T) {
	bytes, err := proto.Marshal(m)
	if err != nil {
		t.Fatal("Error marshaling data:", err)
	}
	write_message_to_server(c, bytes, t)
}

func get_server_message(c *websocket.Conn, t *testing.T) *protocol.ServerMessage {
	connection_mutex.Lock()
	_, message, err := c.ReadMessage()
	connection_mutex.Unlock()
	if err != nil {
		t.Fatal("Error reading message from server:", err)
	}
	server_data := &protocol.ServerMessage{}
	if err = proto.Unmarshal(message, server_data); err != nil {
		t.Fatal("Error marshaling server output:", err)
	}

	return server_data
}

func TestMain(m *testing.M) {
	go StartServer("localhost:8081")

	code := m.Run() // run tests

	// teardown code

	os.Exit(code)
}

func TestInvalidOutput(t *testing.T) {
	c := connect_to_server(t)
	defer c.Close()

	server_message := get_server_message(c, t)

	fmt.Println(server_message.String())

	if server_message.GetError() != nil && server_message.GetError().Code != protocol.ErrorCode_PROTOCOL_ERROR {
		t.Error("Test failed! Server didn't sent error with invalid input.")
	}
}

func TestRaceConditions(t *testing.T) {
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := connect_to_server(t)
			defer c.Close()

			for range rand.Intn(200) {
				client_data := &protocol.ClientMessage{
					Move:  protocol.Move(rand.Intn(4)),
					Press: true,
				}
				send_prot_to_server(c, client_data, t)
			}
		}()
	}

	wg.Wait()
}
