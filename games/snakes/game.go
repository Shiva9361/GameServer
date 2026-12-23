package snakes

import (
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandRoll gameserver.CommandType = "roll"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "snakes",
		Name:       "Snakes & Ladders",
		Tagline:    "Climb to 100 and mind the snakes",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#8aa646",
	}
)

const (
	ReasonFinish  = "finish"
	ReasonForfeit = "forfeit"
)

// Roll is everything the client needs to replay the last turn
type Roll struct {
	Number int `json:"number"` // counts up, so that two equal rolls in a row can be told apart
	Seat   int `json:"seat"`
	Dice   int `json:"dice"`
	From   int `json:"from"`
	Landed int `json:"landed"` // before the snake or ladder
	To     int `json:"to"`
}

type SnakesGame struct {
	rng *rand.Rand

	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	positions []int // 0 is next to the board

	left []bool

	currentTurn int

	lastRoll *Roll

	winner int // seat, -1 while the game is running

	reason string

	over bool
}

func NewGame() *SnakesGame {
	return &SnakesGame{}
}

func (g *SnakesGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.rng = rng
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.positions = make([]int, len(players))
	g.left = make([]bool, len(players))
	g.currentTurn = 0
	g.lastRoll = nil
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *SnakesGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *SnakesGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *SnakesGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandRoll:
		return g.move(g.rng.Intn(6) + 1), nil
	default:
		return false, errors.New("unknown command")
	}
}

// move plays one roll. The last square needs an exact roll, one that is too high does not move
func (g *SnakesGame) move(dice int) bool {
	roll := &Roll{Number: 1, Seat: g.currentTurn, Dice: dice, From: g.positions[g.currentTurn]}
	if g.lastRoll != nil {
		roll.Number = g.lastRoll.Number + 1
	}

	roll.Landed = roll.From + dice
	if roll.Landed > LastSquare {
		roll.Landed = roll.From
	}
	roll.To = follow(roll.Landed)

	g.positions[g.currentTurn] = roll.To
	g.lastRoll = roll

	if roll.To == LastSquare {
		g.finish(g.currentTurn, ReasonFinish)
		return true
	}
	if dice != 6 {
		g.advance()
	}
	return false
}

func (g *SnakesGame) advance() {
	for range g.players {
		g.currentTurn = (g.currentTurn + 1) % len(g.players)
		if !g.left[g.currentTurn] {
			return
		}
	}
}

// Leave takes the pawn off the board, the last player left wins
func (g *SnakesGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over || g.left[seat] {
		return g.over
	}
	g.left[seat] = true

	remaining, last := 0, 0
	for i, left := range g.left {
		if !left {
			remaining++
			last = i
		}
	}
	if remaining == 1 {
		g.finish(last, ReasonForfeit)
		return true
	}

	if seat == g.currentTurn {
		g.advance()
	}
	return false
}

func (g *SnakesGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
}
