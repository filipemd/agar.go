# Agar.go

Simple multiplayer game I made using Go for the server and Rust for the client. The client is a bit weak and has some hacks.

Before running the server with `go run .` in the `server` folder, run `make protobuf` or manually type the command listed there. For this, you will need to have protobuf installed on your computer along with Go support.

Points that can be improved:

 - Make the client run on the Web using WebAssembly;
 - Add a player limit on the server and, if exceeded, create a new room;
 - Add more tests;
 - Prevent DDoS attacks.

Just to be clear, it’s not because I listed these points that I will implement them, but it’s a "maybe."

The project is licensed under the MIT License — yes, I like restrictive licenses, but since this is a smaller and less "unique" project, I decided to use a permissive license.