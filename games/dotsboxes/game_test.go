package dotsboxes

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

func newTestGame(n int) *DotsGame {
	g := NewGame()
	g.Init(seats(n), rand.New(rand.NewSource(1)))
	return g
}

func TestClosingABox(t *testing.T) {
	g := newTestGame(2)
	for i, line := range []Line{{false, 0, 0}, {false, 1, 0}, {true, 0, 0}} {
		if _, err := send(g, []string{"a", "b"}[i%2], CommandDraw, line); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := send(g, "b", CommandDraw, Line{true, 0, 1}); err != nil {
		t.Fatal(err)
	}
	if g.board.Boxes[0][0] != 2 || g.board.score(1) != 1 {
		t.Errorf("bob closed the box: %v", g.board.Boxes)
	}
	if g.currentTurn != 1 {
		t.Error("bob goes again")
	}
	if _, err := send(g, "b", CommandDraw, Line{true, 0, 1}); err == nil {
		t.Error("the same line was drawn twice")
	}
	send(g, "b", CommandDraw, Line{false, 5, 4})
	if g.currentTurn != 0 {
		t.Error("a line without a box ends the turn")
	}
}

func TestLineBounds(t *testing.T) {
	g := newTestGame(2)
	for _, line := range []Line{{false, 6, 0}, {false, 0, 5}, {true, 5, 0}, {true, 0, 6}, {false, -1, 0}, {true, 0, -1}} {
		if _, err := send(g, "a", CommandDraw, line); err == nil {
			t.Errorf("%+v does not exist", line)
		}
	}
	lines := 0
	for _, vertical := range []bool{false, true} {
		for row := range 10 {
			for col := range 10 {
				if g.board.line(Line{vertical, row, col}) != nil {
					lines++
				}
			}
		}
	}
	if lines != 60 {
		t.Errorf("a 5x5 board has 60 lines, got %d", lines)
	}
}

// lastBox leaves one line to draw, with the other boxes shared out as given
func lastBox(g *DotsGame, boxes ...int) {
	for row := range g.board.Horizontal {
		for col := range g.board.Horizontal[row] {
			g.board.Horizontal[row][col] = 1
		}
	}
	for row := range g.board.Vertical {
		for col := range g.board.Vertical[row] {
			g.board.Vertical[row][col] = 1
		}
	}
	at := 1
	for seat, count := range boxes {
		for range count {
			g.board.Boxes[at/Size][at%Size] = seat + 1
			at++
		}
	}
	g.board.Horizontal[0][0] = 0
}

func TestEndings(t *testing.T) {
	g := newTestGame(2)
	lastBox(g, 11, 13)
	if over, err := send(g, "a", CommandDraw, Line{false, 0, 0}); !over || err != nil || g.winner != 1 {
		t.Errorf("bob has 13 of 25: %v %v %d", over, err, g.winner)
	}

	g = newTestGame(3)
	lastBox(g, 9, 10, 5)
	if over, _ := send(g, "a", CommandDraw, Line{false, 0, 0}); !over || g.winner != -1 || g.reason != ReasonDraw {
		t.Errorf("10 to 10 is a draw: %v %d %q", over, g.winner, g.reason)
	}

	g = newTestGame(3)
	lastBox(g, 9, 13, 2)
	g.Leave("b")
	if over, _ := send(g, "a", CommandDraw, Line{false, 0, 0}); !over || g.winner != 0 {
		t.Errorf("bob left and cannot win: %v %d", over, g.winner)
	}
}
