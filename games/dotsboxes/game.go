package dotsboxes

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandDraw gameserver.CommandType = "draw"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "dotsboxes",
		Name:       "Dots & Boxes",
		Tagline:    "Close a box, claim it and go again",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#a8688f",
	}
)

const (
	ReasonBoxes   = "boxes"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"
)

type DotsGame struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	board Board

	left []bool

	currentTurn int

	lastLine *Line

	winner int // seat, -1 for a draw or while the game is running

	reason string

	over bool
}

func NewGame() *DotsGame {
	return &DotsGame{}
}

func (g *DotsGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.board = Board{}
	g.left = make([]bool, len(players))
	g.currentTurn = 0
	g.lastLine = nil
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *DotsGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *DotsGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *DotsGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandDraw:
		var line Line
		if err := json.Unmarshal(command.Payload, &line); err != nil {
			return false, errors.New("that is not a line")
		}
		return g.handleDraw(line)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *DotsGame) handleDraw(line Line) (bool, error) {
	place := g.board.line(line)
	if place == nil {
		return false, errors.New("no such line")
	}
	if *place != 0 {
		return false, errors.New("that line is already drawn")
	}

	*place = g.currentTurn + 1
	g.lastLine = &line

	if g.board.claim(g.currentTurn) == 0 {
		g.advance()
		return false, nil
	}
	if !g.board.full() {
		return false, nil // closing a box gives another turn
	}

	best, winner := -1, -1
	for seat := range g.players {
		if g.left[seat] {
			continue
		}
		switch score := g.board.score(seat); {
		case score > best:
			best, winner = score, seat
		case score == best:
			winner = -1
		}
	}
	if winner < 0 {
		g.finish(-1, ReasonDraw)
	} else {
		g.finish(winner, ReasonBoxes)
	}
	return true, nil
}

func (g *DotsGame) advance() {
	for range g.players {
		g.currentTurn = (g.currentTurn + 1) % len(g.players)
		if !g.left[g.currentTurn] {
			return
		}
	}
}

// Leave keeps the boxes of the player on the board, but they can no longer win. The last player left does
func (g *DotsGame) Leave(playerID gameserver.PlayerID) bool {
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

func (g *DotsGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
}
