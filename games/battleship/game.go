package battleship

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandPlace gameserver.CommandType = "place"
	CommandFire  gameserver.CommandType = "fire"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "battleship",
		Name:       "Battleship",
		Tagline:    "Hide your fleet and sink theirs",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#5b8fa8",
	}
)

const (
	PhasePlacing = "placing"
	PhaseFiring  = "firing"
)

const (
	ReasonSunk    = "sunk"
	ReasonForfeit = "forfeit"
)

type PlacePayload struct {
	Ships []Ship `json:"ships"`
}

type Shot struct {
	Seat int    `json:"seat"` // who fired
	At   Square `json:"at"`
	Hit  bool   `json:"hit"`
	Sunk int    `json:"sunk"` // size of the ship that went down, 0 when none did
}

type BattleshipGame struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	seas [2]Sea

	currentTurn int

	lastShot *Shot

	winner int // seat, -1 while the game is running

	reason string

	over bool
}

func NewGame() *BattleshipGame {
	return &BattleshipGame{}
}

func (g *BattleshipGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.seas = [2]Sea{}
	g.currentTurn = 0
	g.lastShot = nil
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *BattleshipGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *BattleshipGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *BattleshipGame) placed(seat int) bool {
	return len(g.seas[seat].ships) > 0
}

func (g *BattleshipGame) phase() string {
	if g.placed(0) && g.placed(1) {
		return PhaseFiring
	}
	return PhasePlacing
}

func (g *BattleshipGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	seat, seated := g.playerIndex[playerID]
	if !seated {
		return false, errors.New("you are not playing")
	}

	switch command.Type {
	case CommandPlace:
		if g.placed(seat) {
			return false, errors.New("your fleet is already at sea")
		}
		var payload PlacePayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, errors.New("that is not a fleet")
		}
		return false, g.seas[seat].place(payload.Ships)
	case CommandFire:
		if g.phase() != PhaseFiring {
			return false, errors.New("wait until both fleets are placed")
		}
		if seat != g.currentTurn {
			return false, errors.New("not your turn")
		}
		var at Square
		if err := json.Unmarshal(command.Payload, &at); err != nil {
			return false, errors.New("that is not a square")
		}
		return g.handleFire(at)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *BattleshipGame) handleFire(at Square) (bool, error) {
	if !inside(at.Row, at.Col) {
		return false, errors.New("no such square")
	}

	target := &g.seas[1-g.currentTurn]
	if target.shots[at.Row][at.Col] {
		return false, errors.New("you already fired there")
	}
	target.shots[at.Row][at.Col] = true

	shot := &Shot{Seat: g.currentTurn, At: at}
	if ship := target.shipAt[at.Row][at.Col] - 1; ship >= 0 {
		shot.Hit = true
		target.hits[ship]++
		if target.sunk(ship) {
			shot.Sunk = target.ships[ship].Size
		}
	}
	g.lastShot = shot

	if target.allSunk() {
		g.finish(g.currentTurn, ReasonSunk)
		return true, nil
	}

	g.currentTurn = 1 - g.currentTurn
	return false, nil
}

// Leave gives the game to the other player
func (g *BattleshipGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over {
		return g.over
	}
	g.finish(1-seat, ReasonForfeit)
	return true
}

func (g *BattleshipGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
}
