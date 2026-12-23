package reversi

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

func newTestGame() *ReversiGame {
	g := NewGame()
	g.Init(seats(2), rand.New(rand.NewSource(1)))
	return g
}

func TestOpening(t *testing.T) {
	g := newTestGame()
	want := []Square{{2, 3}, {3, 2}, {4, 5}, {5, 4}}
	if len(g.legal) != len(want) {
		t.Fatalf("expected %v, got %v", want, g.legal)
	}
	for i := range want {
		if g.legal[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, g.legal)
		}
	}

	for _, at := range []Square{{0, 0}, {3, 3}, {-1, 0}, {8, 8}} {
		if _, err := send(g, "a", CommandPlace, at); err == nil {
			t.Errorf("%v should be refused", at)
		}
	}
	if _, err := send(g, "b", CommandPlace, Square{2, 4}); err == nil {
		t.Error("seat 1 moved first")
	}
	if _, err := send(g, "a", CommandPlace, Square{2, 3}); err != nil {
		t.Fatal(err)
	}
	if g.board.count(0) != 4 || g.board.count(1) != 1 || g.currentTurn != 1 {
		t.Errorf("one disc should have turned over: %v", g.board)
	}
}

func TestFlipsInEveryDirection(t *testing.T) {
	var b Board
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr != 0 || dc != 0 {
				b[3+dr][3+dc], b[3+2*dr][3+2*dc], b[3+3*dr][3+3*dc] = 2, 2, 1
			}
		}
	}
	if got := len(b.flips(Square{3, 3}, 0)); got != 16 {
		t.Errorf("expected 16 discs to turn, got %d", got)
	}
	b[0][0] = 0 // this line is no longer closed
	if got := len(b.flips(Square{3, 3}, 0)); got != 14 {
		t.Errorf("an open line must not turn, got %d", got)
	}
}

func arrange(g *ReversiGame, rows map[int][Size]int) {
	g.board = Board{}
	for row, discs := range rows {
		g.board[row] = discs
	}
	g.legal = g.board.legalMoves(g.currentTurn)
}

func TestPass(t *testing.T) {
	g := newTestGame()
	// after alice plays (0,2) bob has nothing, but alice can still capture in row 5
	arrange(g, map[int][Size]int{0: {1, 2}, 5: {1, 2}})
	if over, err := send(g, "a", CommandPlace, Square{0, 2}); over || err != nil {
		t.Fatal(over, err)
	}
	view := g.View("a").(View)
	if view.CurrentTurn != "alice" || view.Passed != "bob" || len(view.LegalMoves) != 1 {
		t.Errorf("bob should have been skipped: %+v", view)
	}
}

func TestEndings(t *testing.T) {
	g := newTestGame()
	arrange(g, map[int][Size]int{0: {1, 2}})
	if over, _ := send(g, "a", CommandPlace, Square{0, 2}); !over || g.winner != 0 || g.reason != ReasonDiscs {
		t.Errorf("nobody can move, alice has more discs: %v %d %q", over, g.winner, g.reason)
	}

	g = newTestGame()
	arrange(g, map[int][Size]int{0: {1, 2}, 7: {2, 2, 2}})
	if over, _ := send(g, "a", CommandPlace, Square{0, 2}); !over || g.winner != -1 || g.reason != ReasonDraw {
		t.Errorf("three discs each is a draw: %v %d %q", over, g.winner, g.reason)
	}

	g = newTestGame()
	arrange(g, map[int][Size]int{0: {1, 2}, 7: {2, 2, 2, 2}})
	if over, _ := send(g, "a", CommandPlace, Square{0, 2}); !over || g.winner != 1 {
		t.Errorf("the winner is whoever has more discs, not who moved last: %v %d", over, g.winner)
	}
}
