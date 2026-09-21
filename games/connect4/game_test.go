package connect4

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func newTestGame() (*Connect4Game, [2]gameserver.PlayerID) {
	ids := [2]gameserver.PlayerID{"p0", "p1"}
	g := NewGame()
	g.Init([]gameserver.PlayerInfo{
		{ID: ids[0], Nickname: "alice"},
		{ID: ids[1], Nickname: "bob"},
	}, rand.New(rand.NewSource(1)))
	return g, ids
}

func drop(g *Connect4Game, id gameserver.PlayerID, col int) (bool, error) {
	payload, _ := json.Marshal(DropPayload{Column: col})
	return g.Handle(id, gameserver.Command{Type: CommandDrop, Payload: payload})
}

// play alternates the players through the columns, failing the test on any rejected move,
// and returns the result of the last move
func play(t *testing.T, g *Connect4Game, ids [2]gameserver.PlayerID, cols []int) bool {
	t.Helper()
	finished := false
	for i, col := range cols {
		var err error
		finished, err = drop(g, ids[i%2], col)
		if err != nil {
			t.Fatalf("move %d (column %d) rejected: %v", i, col, err)
		}
		if finished && i != len(cols)-1 {
			t.Fatalf("game finished early on move %d", i)
		}
	}
	return finished
}

func TestWins(t *testing.T) {
	tests := []struct {
		name string
		cols []int // alice plays the even indexes
	}{
		{"horizontal", []int{0, 0, 1, 1, 2, 2, 3}},
		{"vertical", []int{0, 1, 0, 1, 0, 1, 0}},
		{"diagonal up-right", []int{0, 1, 1, 2, 3, 2, 2, 3, 3, 6, 3}},
		{"diagonal up-left", []int{6, 5, 5, 4, 3, 4, 4, 3, 3, 0, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, ids := newTestGame()
			if !play(t, g, ids, tt.cols) {
				t.Fatal("expected the last move to finish the game")
			}

			view := g.View(ids[0]).(View)
			if !view.GameOver || view.Winner != "alice" || view.Reason != "connect4" {
				t.Fatalf("unexpected result: over=%v winner=%q reason=%q", view.GameOver, view.Winner, view.Reason)
			}
			if len(view.WinningCells) < ConnectN {
				t.Fatalf("expected at least %d winning cells, got %v", ConnectN, view.WinningCells)
			}
		})
	}
}

func TestRejectedMoves(t *testing.T) {
	g, ids := newTestGame()

	if _, err := drop(g, ids[1], 0); err == nil {
		t.Error("moving out of turn should be rejected")
	}
	if _, err := drop(g, ids[0], -1); err == nil {
		t.Error("negative column should be rejected")
	}
	if _, err := drop(g, ids[0], Cols); err == nil {
		t.Error("column past the edge should be rejected")
	}
	if _, err := g.Handle(ids[0], gameserver.Command{Type: "nope"}); err == nil {
		t.Error("unknown command should be rejected")
	}
	if g.currentPlayer() != ids[0] {
		t.Error("rejected moves must not advance the turn")
	}

	// fill column 0 without anybody connecting four
	for i := 0; i < Rows; i++ {
		if _, err := drop(g, ids[i%2], 0); err != nil {
			t.Fatalf("move %d rejected: %v", i, err)
		}
	}
	if _, err := drop(g, ids[0], 0); err == nil {
		t.Error("dropping into a full column should be rejected")
	}
	if got := g.View(ids[0]).(View).LegalMoves; len(got) != Cols-1 {
		t.Errorf("expected %d legal columns, got %v", Cols-1, got)
	}
}

func TestDraw(t *testing.T) {
	// a full board (42 discs) in which nobody connects four
	g, ids := newTestGame()

	cols := []int{
		3, 2, 3, 1, 2, 6, 5, 3, 3, 4, 6, 5, 4, 3, 2, 2, 0, 2, 2, 4, 3,
		1, 1, 1, 1, 5, 0, 5, 5, 4, 0, 5, 6, 4, 6, 0, 4, 1, 0, 6, 0, 6,
	}

	if !play(t, g, ids, cols) {
		t.Fatal("board is full, game should be finished")
	}

	view := g.View(ids[0]).(View)
	if !view.GameOver || view.Winner != "" || view.Reason != "draw" {
		t.Fatalf("expected a draw, got over=%v winner=%q reason=%q", view.GameOver, view.Winner, view.Reason)
	}
	if len(view.WinningCells) != 0 {
		t.Fatalf("a draw has no winning cells, got %v", view.WinningCells)
	}
}

func TestNoMovesAfterGameOver(t *testing.T) {
	g, ids := newTestGame()
	play(t, g, ids, []int{0, 1, 0, 1, 0, 1, 0})

	if _, err := drop(g, ids[1], 5); err == nil {
		t.Fatal("moves after the game is over should be rejected")
	}
	if legal := g.View(ids[1]).(View).LegalMoves; len(legal) != 0 {
		t.Fatalf("no legal moves expected after game over, got %v", legal)
	}
}

func TestViewMarksMover(t *testing.T) {
	g, ids := newTestGame()

	mover := g.View(ids[0]).(View)
	other := g.View(ids[1]).(View)

	if len(mover.LegalMoves) != Cols {
		t.Errorf("mover should see %d legal columns, got %v", Cols, mover.LegalMoves)
	}
	if len(other.LegalMoves) != 0 {
		t.Errorf("waiting player should see no legal columns, got %v", other.LegalMoves)
	}
	if mover.CurrentTurn != "alice" || !mover.Players[0].IsCurrent || mover.Players[1].IsCurrent {
		t.Errorf("turn markers are wrong: %+v", mover)
	}
}
