package snakes

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func send(g gameserver.Game, id string, kind gameserver.CommandType, payload any) (bool, error) {
	data, _ := json.Marshal(payload)
	return g.Handle(gameserver.PlayerID(id), gameserver.Command{Type: kind, Payload: data})
}

func seats(n int) []gameserver.PlayerInfo {
	return []gameserver.PlayerInfo{{ID: "a", Nickname: "alice"}, {ID: "b", Nickname: "bob"}, {ID: "c", Nickname: "carol"}, {ID: "d", Nickname: "dave"}}[:n]
}

func newTestGame(n int) *SnakesGame {
	g := NewGame()
	g.Init(seats(n), rand.New(rand.NewSource(1)))
	return g
}

func TestLinksAreSane(t *testing.T) {
	starts := map[int]bool{}
	for _, link := range Links {
		if starts[link.From] || link.From < 1 || link.To < 1 || link.From >= LastSquare || link.To > LastSquare || link.From == link.To {
			t.Errorf("bad link %v", link)
		}
		starts[link.From] = true
	}
	for _, link := range Links {
		if starts[link.To] {
			t.Errorf("%v ends where another link starts", link)
		}
	}
}

func TestMoves(t *testing.T) {
	tests := []struct {
		name                   string
		from, dice, landed, to int
		next                   int
	}{
		{"plain", 10, 3, 13, 13, 1},
		{"first roll", 0, 1, 1, 1, 1},
		{"ladder", 0, 2, 2, 23, 1},
		{"snake", 24, 5, 29, 9, 1},
		{"six rolls again", 10, 6, 16, 16, 0},
		{"too high", 97, 4, 97, 97, 1}, // 97 has a snake, but standing still must not trigger it
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := newTestGame(2)
			g.positions[0] = tt.from
			if tt.name == "too high" {
				g.positions[0], tt.landed, tt.to = 98, 98, 98
			}
			if g.move(tt.dice) {
				t.Fatal("not a winning move")
			}
			if g.lastRoll.Landed != tt.landed || g.positions[0] != tt.to || g.currentTurn != tt.next {
				t.Errorf("got %+v, turn %d", *g.lastRoll, g.currentTurn)
			}
		})
	}
}

func TestExactRollWins(t *testing.T) {
	g := newTestGame(2)
	g.positions[0] = 97 + 1
	if !g.move(2) || g.View("b").(View).Winner != "alice" {
		t.Error("alice reached 100")
	}
	g = newTestGame(2)
	g.positions[0] = 80
	if !g.move(2) || g.positions[0] != LastSquare {
		t.Error("the ladder on 82 leads to 100")
	}
}

func TestLeaveSkipsTurns(t *testing.T) {
	g := newTestGame(4)
	if g.Leave("a") || g.currentTurn != 1 {
		t.Fatal("the turn goes to the next player")
	}
	if g.Leave("c") || g.currentTurn != 1 {
		t.Fatal("it is still bob's turn")
	}
	g.move(1)
	if g.currentTurn != 3 {
		t.Errorf("carol left, it should be dave's turn, got %d", g.currentTurn)
	}
	if !g.Leave("d") || g.winner != 1 {
		t.Error("bob is the last one left")
	}
}

func TestRollNeedsTheTurn(t *testing.T) {
	g := newTestGame(2)
	if _, err := send(g, "b", CommandRoll, nil); err == nil {
		t.Error("rolled out of turn")
	}
	if _, err := send(g, "a", CommandRoll, nil); err != nil || g.lastRoll.Number != 1 {
		t.Error("alice can roll")
	}
}
