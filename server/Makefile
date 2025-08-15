all:
	go run .
protobuf:
	protoc --proto_path=.. --go_out=. protocol.proto

.PHONY: all protobuf