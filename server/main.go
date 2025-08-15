package main

import (
	"fmt"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/filipemd/agar-go/server/protocol"

	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var global_clientid atomic.Uint64
var GameMessageChannel = make(chan GameMessage, 1024)

func ws_read_loop(id uint64, conn *websocket.Conn) {
	for {
		conn_message_type, message, err := conn.ReadMessage()
		if err != nil {
			GameMessageChannel <- GameMessage{
				move:         Move_None,
				id:           id,
				message_type: Message_Disconnect,
			}
			return
		}

		switch conn_message_type {
		case websocket.BinaryMessage:
			var client_message protocol.ClientMessage
			if err := proto.Unmarshal(message, &client_message); err != nil {
				SendErrorMessage(
					conn,
					protocol.ErrorCode_PROTOCOL_ERROR,
					fmt.Sprintf("Failed to parse input: %s", err),
				)
				return
			}

			var game_message_type MessageType
			if client_message.GetPress() {
				game_message_type = Message_Move
			} else {
				game_message_type = Message_Release
			}
			GameMessageChannel <- GameMessage{
				move:         MoveEnum(client_message.GetMove()),
				id:           id,
				message_type: game_message_type,
			}
		default:
			fmt.Println("Unknown message type")
		}
	}
}

func ws_write_loop(id uint64, conn *websocket.Conn, done <-chan struct{}) {
	for {
		select {
		case msg := <-GameStateBroadcastMessage:
			game_state_message := &protocol.GameState{
				MainPlayerId:    id,
				MainPlayerAngle: msg.Angles[id],
				Players:         msg.Players,
				Dots:            msg.Dots,
			}

			message := &protocol.ServerMessage{
				Type: &protocol.ServerMessage_GameState{
					GameState: game_state_message,
				},
			}
			data, err := proto.Marshal(message)
			if err != nil {
				fmt.Println("Error marshaling game state message to client:", err)
				continue
			}

			if err := conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
				fmt.Println("Error writing game state message to client: ", err)
			}
		case <-done:
			return
		}
	}
}

func ws_handler(writer http.ResponseWriter, request *http.Request) {
	conn, err := upgrader.Upgrade(writer, request, nil)
	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()

	id := global_clientid.Add(1)

	fmt.Println("Player ID", id, "connected.")

	GameMessageChannel <- GameMessage{
		move:         Move_None,
		id:           id,
		message_type: Message_Connect,
	}

	done := make(chan struct{})

	go func() {
		ws_read_loop(id, conn)
		close(done)
	}()

	go func() {
		ws_write_loop(id, conn, done)
		fmt.Println("Client", id, "exited.")
	}()

	<-done
}

var Game GameState

func StartServer(host string) {
	Game = CreateGame()
	Game.RunGame()

	http.HandleFunc("/ws", ws_handler)
	fmt.Println("WebSocket server started on", host)
	err := http.ListenAndServe(host, nil)

	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func main() {
	host := "localhost:8080"
	if len(os.Args) > 1 {
		host = os.Args[1]
	}
	StartServer(host)
}
