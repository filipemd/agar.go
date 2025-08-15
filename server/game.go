package main

import (
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/filipemd/agar-go/server/protocol"
)

const GameFPS = 30

type GameStateBroadcast struct {
	Players map[uint64]*protocol.Player

	// Um ângulo para cada jogador
	Angles map[uint64]float32

	// Pontos do mapa
	Dots []*protocol.Vector2
}

var GameStateBroadcastMessage = make(chan GameStateBroadcast, 1024)

const DefaultPlayerSize = 10
const PlayerRotationSpeed = 360
const PlayerMovementSpeed = 300

const MapRadius = 2000
const DotsAmount = 1000

const DotSizeIncrease = 0.5

const PlayerMassTransferFraction = 0.5

type MoveEnum uint8

const (
	Move_Up MoveEnum = iota
	Move_Down
	Move_Left
	Move_Right
	Move_None
)

type MessageType uint8

const (
	Message_Move MessageType = iota
	Message_Release
	Message_Connect
	Message_Disconnect
)

type GameMessage struct {
	move         MoveEnum
	message_type MessageType
	id           uint64
}

type Vector2 struct {
	X float32
	Y float32
}

// Distância
func (v1 Vector2) distance_to(v2 Vector2) float32 {
	dx := float64(v2.X - v1.X)
	dy := float64(v2.Y - v1.Y)
	return float32(math.Sqrt(dx*dx + dy*dy))
}

type player_movement struct {
	up, down, left, right bool
}

type Player struct {
	Position Vector2
	Size     float32
	Angle    float32

	Movement player_movement
}

type GameState struct {
	players_mutex sync.Mutex
	players       map[uint64]*Player

	dots []Vector2
}

func random_point_in_map() Vector2 {
	theta := rand.Float64() * 2 * math.Pi      // Random angle
	r := MapRadius * math.Sqrt(rand.Float64()) // Random radius with sqrt for uniform distribution
	x := float32(r * math.Cos(theta))
	y := float32(r * math.Sin(theta))

	return Vector2{
		x,
		y,
	}
}

func CreateGame() GameState {
	dots := make([]Vector2, DotsAmount)
	for i := range DotsAmount {
		dots[i] = random_point_in_map()
	}

	return GameState{
		players: make(map[uint64]*Player),
		dots:    dots,
	}
}

func (game *GameState) get_player(id uint64) *Player {
	var player *Player
	if _, exists := game.players[id]; !exists {
		player = &Player{
			Position: random_point_in_map(),
			Movement: player_movement{false, false, false, false},
			Size:     DefaultPlayerSize,
		}
	} else {
		player = game.players[id]
	}

	return player
}

func (game *GameState) handle_messages() {
	for {
		client_data := <-GameMessageChannel

		game.players_mutex.Lock()
		if client_data.message_type == Message_Disconnect {
			delete(game.players, client_data.id)
			game.players_mutex.Unlock()
			continue
		}

		player := game.get_player(client_data.id)

		movement_value := true
		if client_data.message_type == Message_Release {
			movement_value = false
		}
		switch client_data.move {
		case Move_Up:
			player.Movement.up = movement_value
		case Move_Down:
			player.Movement.down = movement_value
		case Move_Left:
			player.Movement.left = movement_value
		case Move_Right:
			player.Movement.right = movement_value
		}

		game.players[client_data.id] = player
		game.players_mutex.Unlock()
	}
}

func deg2rad(deg float64) float64 {
	return deg * (math.Pi / 180)
}

func (game *GameState) update_player(player *Player, delta float64) {
	if player.Movement.left {
		player.Angle -= float32(delta * PlayerRotationSpeed)
	} else if player.Movement.right {
		player.Angle += float32(delta * PlayerRotationSpeed)
	}

	// Se não atingiu o limite do mapa
	next_position := player.Position
	if player.Movement.up {
		radians := deg2rad(float64(player.Angle))
		next_position.Y += float32(math.Sin(radians) * PlayerMovementSpeed * delta)
		next_position.X += float32(math.Cos(radians) * PlayerMovementSpeed * delta)
	} else if player.Movement.down {
		radians := deg2rad(float64(player.Angle))
		next_position.Y -= float32(math.Sin(radians) * PlayerMovementSpeed * delta)
		next_position.X -= float32(math.Cos(radians) * PlayerMovementSpeed * delta)
	}

	// Verifica colisão com a borda
	if next_position.distance_to(Vector2{0, 0}) <= MapRadius {
		player.Position = next_position
	}

	// Normaliza o ângulo
	player.Angle = float32(math.Mod(float64(player.Angle), 360))
	if player.Angle < 0 {
		player.Angle += 360
	}

	// Caso um ponto fique com o jogador, o ponto some e o jogador fica maior
	for i := len(game.dots) - 1; i >= 0; i-- {
		dot := game.dots[i]
		// Se o ponto intersecta com o círculo
		if player.Position.distance_to(dot) < player.Size {
			// O(1)
			game.dots[i] = game.dots[len(game.dots)-1] // Swap with the last element
			game.dots = game.dots[:len(game.dots)-1]   // Remove the last element

			player.Size += DotSizeIncrease
			break
		}
	}
}

func (game *GameState) transfer_player_masses(delta float64) {
	checked := make(map[uint64]bool, len(game.players))

	for id1, p1 := range game.players {
		if p1.Size <= 2 {
			delete(game.players, id1)
		}
		checked[id1] = true
		for id2, p2 := range game.players {
			if checked[id2] {
				continue
			}

			if p1.Position.distance_to(p2.Position) < p1.Size+p2.Size {
				if p1.Size > p2.Size {
					p1.Size += float32(float64(p2.Size) * PlayerMassTransferFraction * delta)
					p2.Size -= float32(float64(p1.Size) * PlayerMassTransferFraction * delta)
				} else if p1.Size < p2.Size {
					p1.Size -= float32(float64(p2.Size) * PlayerMassTransferFraction * delta)
					p2.Size += float32(float64(p1.Size) * PlayerMassTransferFraction * delta)
				}
			}
		}
	}
}

func (game *GameState) to_broadcast() GameStateBroadcast {
	var result GameStateBroadcast

	result.Players = make(map[uint64]*protocol.Player, len(game.players))
	result.Angles = make(map[uint64]float32, len(game.players))
	result.Dots = make([]*protocol.Vector2, len(game.dots))
	for id, player := range game.players {
		result.Players[id] = &protocol.Player{
			Position: &protocol.Vector2{
				X: player.Position.X,
				Y: player.Position.Y,
			},
			Size: player.Size,
		}
		result.Angles[id] = player.Angle
	}
	for i, dot := range game.dots {
		result.Dots[i] = &protocol.Vector2{
			X: dot.X,
			Y: dot.Y,
		}
	}

	return result
}

func (game *GameState) loop() {
	const frameDuration = time.Second / GameFPS

	var prev time.Time = time.Now()

	for {
		now := time.Now()
		delta := now.Sub(prev).Seconds()
		prev = now

		game.players_mutex.Lock()
		broadcast := game.to_broadcast()
		for _, player := range game.players {
			game.update_player(player, delta)

			// O broadcast tem que ser mandado um pra cada cliente
			GameStateBroadcastMessage <- broadcast
		}
		game.transfer_player_masses(delta)
		game.players_mutex.Unlock()

		elapsed := time.Since(now)
		if sleep := frameDuration - elapsed; sleep > 0 {
			time.Sleep(sleep)
		}
	}
}

func (game *GameState) RunGame() {
	go game.handle_messages()
	go game.loop()
}
