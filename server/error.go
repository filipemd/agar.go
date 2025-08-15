package main

import (
	"fmt"

	"github.com/filipemd/agar-go/server/protocol"
	"github.com/gorilla/websocket"
	"google.golang.org/protobuf/proto"
)

func SendErrorMessage(conn *websocket.Conn, code protocol.ErrorCode, message string) {
	err_msg := &protocol.ServerMessage{
		Type: &protocol.ServerMessage_Error{
			Error: &protocol.Error{
				Code:    code,
				Message: message,
			},
		},
	}

	data, err := proto.Marshal(err_msg)
	if err != nil {
		fmt.Println("Error marshaling error message: ", err)
	}

	fmt.Printf("Error sent to client: code=%s message=%s\n", code.String(), message)

	if err := conn.WriteMessage(websocket.BinaryMessage, data); err != nil {
		fmt.Println("Error writing error message: ", err)
	}
}
