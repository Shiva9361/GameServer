package gameserver

import (
	crand "crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"math/rand"
	"sync"

	"github.com/gorilla/websocket"
)

type CommandType string

const (
	CommandStart CommandType = "start"
)

type PlayerID string
type RoomID string

type Player struct {
	ID       PlayerID
	Nickname string

	Conn *websocket.Conn
}

type ClientView struct {
	Type string `json:"type"`
	View any    `json:"view"`
}

type PlayerView struct {
	Nickname string `json:"nickname"`
	Ready    bool   `json:"ready"`
}

type PlayerInfo struct {
	ID       PlayerID `json:"id"`
	Nickname string   `json:"nickname"`
}

type Command struct {
	Type    CommandType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type LobbyState struct {
	Type    string       `json:"type"`
	Players []PlayerView `json:"players"`
	Host    string       `json:"host"`
	RoomID  string       `json:"roomID"`
}

type Game interface {
	Init(players []PlayerInfo, rng *rand.Rand)
	Handle(playerID PlayerID, cmd Command) (finished bool, err error)
	View(playerID PlayerID) any
	MinPlayers() int
	MaxPlayers() int
}

type GameFactory func() Game

type RoomEvent interface{}

type JoinEvent struct {
	Player *Player
}

type ConnectionEvent struct {
	PlayerID PlayerID
	Conn     *websocket.Conn
	Result   chan error
}

type LeaveEvent struct {
	PlayerID PlayerID
}

type CommandEvent struct {
	PlayerID PlayerID
	Command  Command
}

type Room struct {
	ID       RoomID
	Players  map[PlayerID]*Player // UUID to Player mapping so that we don't drop players when they disconnect and reconnect
	Host     PlayerID
	RNG      *rand.Rand
	GameID   string
	Game     Game
	Joinable bool
	over     bool
	events   chan RoomEvent
}

type RoomManager struct {
	sync.RWMutex
	Rooms map[RoomID]*Room
}

func GenerateRoomID() RoomID {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	b := make([]byte, 6)

	for i := range b {
		n, err := crand.Int(crand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic(err)
		}
		b[i] = alphabet[n.Int64()]
	}

	return RoomID(b)
}

func (r *Room) Run() {
	for event := range r.events {
		switch e := event.(type) {
		case JoinEvent:
			if r.Joinable && len(r.Players) < r.Game.MaxPlayers() {
				r.Players[e.Player.ID] = e.Player
				// send updated lobby to all
				r.broadcastLobbyState()
			}
		case ConnectionEvent:
			if player, exists := r.Players[e.PlayerID]; exists {
				r.disconnect(player.ID)
				player.Conn = e.Conn
				if !r.Joinable { // we can send view only if the game has started :)
					view := r.Game.View(player.ID)
					clientview := ClientView{
						Type: "game",
						View: view,
					}
					if err := player.Conn.WriteJSON(clientview); err != nil {
						r.disconnect(player.ID)
						e.Result <- err
						break
					}
				} else {
					r.broadcastLobbyState()
				}
				e.Result <- nil
			} else {
				e.Result <- fmt.Errorf("player not found in room")
			}
		case LeaveEvent:
			r.disconnect(e.PlayerID)

		case CommandEvent:

			if e.Command.Type == CommandStart {
				if e.PlayerID != r.Host || len(r.Players) < r.Game.MinPlayers() || !r.Joinable {
					fmt.Println("Invalid start command")
					continue
				}
				r.startGame()
				continue
			}

			if r.Joinable || r.over {
				continue
			}

			finished, err := r.Game.Handle(e.PlayerID, e.Command)
			if err != nil {
				r.sendError(e.PlayerID, err)
				continue
			}
			if !finished {
				r.broadcastViews("game")
			} else {
				r.over = true
				r.broadcastViews("game-over")
				// set a timer to delete the room after a few minutes
				// TODO
			}
		}
	}
}

func (r *Room) startGame() {
	r.Joinable = false
	players := make([]PlayerInfo, 0, len(r.Players))
	for _, player := range r.Players {
		playerinfo := PlayerInfo{
			ID:       player.ID,
			Nickname: player.Nickname,
		}
		players = append(players, playerinfo)
	}
	r.Game.Init(players, r.RNG)
	r.broadcastViews("start")
}

func (r *Room) broadcastViews(Type string) {
	for _, player := range r.Players {
		if player.Conn == nil {
			continue
		}
		response := ClientView{
			Type: Type,
			View: r.Game.View(player.ID),
		}
		if err := player.Conn.WriteJSON(response); err != nil {
			player.Conn.Close()
			player.Conn = nil
		}
	}
}

// sendError tells only the player who sent a rejected command why it was rejected
func (r *Room) sendError(playerID PlayerID, cause error) {
	player, exists := r.Players[playerID]
	if !exists || player.Conn == nil {
		return
	}
	response := ClientView{
		Type: "error",
		View: cause.Error(),
	}
	if err := player.Conn.WriteJSON(response); err != nil {
		player.Conn.Close()
		player.Conn = nil
	}
}

func (r *Room) broadcastLobbyState() {
	lobbyState := LobbyState{
		Type:    "lobby",
		Players: make([]PlayerView, 0, len(r.Players)),
		Host:    r.Players[r.Host].Nickname,
		RoomID:  string(r.ID),
	}

	for _, player := range r.Players {
		lobbyState.Players = append(lobbyState.Players, PlayerView{
			Nickname: player.Nickname,
			Ready:    player.Conn != nil,
		})
	}

	for _, player := range r.Players {
		if player.Conn == nil {
			continue
		}

		if err := player.Conn.WriteJSON(lobbyState); err != nil {
			player.Conn.Close()
			player.Conn = nil
		}
	}
}

func (r *Room) disconnect(playerID PlayerID) {
	player, exists := r.Players[playerID]
	if !exists {
		return
	}

	if player.Conn != nil {
		player.Conn.Close()
		player.Conn = nil
	}
}
