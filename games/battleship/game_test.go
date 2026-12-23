package battleship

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

// fleet has every ship horizontal in its own row, starting at column 0
func fleet() []Ship {
	return []Ship{{Row: 0}, {Row: 1}, {Row: 2}, {Row: 3}, {Row: 4}}
}

func newTestGame(t *testing.T) *BattleshipGame {
	t.Helper()
	g := NewGame()
	g.Init(seats(2), rand.New(rand.NewSource(1)))
	for _, id := range []string{"a", "b"} {
		if _, err := send(g, id, CommandPlace, PlacePayload{fleet()}); err != nil {
			t.Fatal(err)
		}
	}
	return g
}

func TestPlacement(t *testing.T) {
	with := func(i int, ship Ship) []Ship {
		ships := fleet()
		ships[i] = ship
		return ships
	}
	bad := map[string][]Ship{
		"nothing":          nil,
		"four ships":       fleet()[:4],
		"six ships":        append(fleet(), Ship{Row: 9}),
		"off the right":    with(0, Ship{Row: 0, Col: 6}),
		"off the bottom":   with(0, Ship{Row: 6, Col: 9, Vertical: true}),
		"negative":         with(0, Ship{Row: -1}),
		"overlap":          with(1, Ship{Row: 0, Col: 4}),
		"overlap crossing": with(0, Ship{Row: 0, Col: 0, Vertical: true}),
	}
	for name, ships := range bad {
		g := NewGame()
		g.Init(seats(2), nil)
		if _, err := send(g, "a", CommandPlace, PlacePayload{ships}); err == nil {
			t.Errorf("%s was accepted", name)
		}
		if g.placed(0) {
			t.Errorf("%s was placed anyway", name)
		}
	}

	g := NewGame()
	g.Init(seats(2), nil)
	if _, err := send(g, "b", CommandPlace, PlacePayload{with(0, Ship{Row: 0, Size: 1})}); err != nil {
		t.Fatal("either player can place first:", err)
	}
	if g.seas[1].ships[0].Size != 5 {
		t.Error("the client decided the size of a ship")
	}
	if _, err := send(g, "b", CommandPlace, PlacePayload{fleet()}); err == nil {
		t.Error("a fleet was moved after it was placed")
	}
	if _, err := send(g, "b", CommandFire, Square{0, 0}); err == nil {
		t.Error("fired before both fleets are placed")
	}
}

func TestFiring(t *testing.T) {
	g := newTestGame(t)
	if _, err := send(g, "b", CommandFire, Square{0, 0}); err == nil {
		t.Error("fired out of turn")
	}
	if _, err := send(g, "a", CommandFire, Square{10, 0}); err == nil {
		t.Error("fired outside the grid")
	}
	if _, err := send(g, "a", CommandFire, Square{4, 0}); err != nil || !g.lastShot.Hit || g.lastShot.Sunk != 0 {
		t.Errorf("expected a hit: %v %+v", err, g.lastShot)
	}
	if _, err := send(g, "b", CommandFire, Square{9, 9}); err != nil || g.lastShot.Hit {
		t.Errorf("expected a miss: %v %+v", err, g.lastShot)
	}
	if _, err := send(g, "a", CommandFire, Square{4, 0}); err == nil || g.currentTurn != 0 {
		t.Error("firing at the same square twice should be refused and not cost the turn")
	}
	if _, err := send(g, "a", CommandFire, Square{4, 1}); err != nil || g.lastShot.Sunk != 2 {
		t.Errorf("the destroyer should have sunk: %v %+v", err, g.lastShot)
	}
}

func TestShipsStaySecret(t *testing.T) {
	g := newTestGame(t)
	send(g, "a", CommandFire, Square{0, 0})
	send(g, "b", CommandFire, Square{9, 9})

	view := g.View("a").(View)
	if len(view.Theirs.Ships) != 0 {
		t.Fatalf("a ship that is only hit was shown: %+v", view.Theirs)
	}
	if len(view.Mine.Ships) != 5 || view.Theirs.Shots[0][0] != Hit || view.Theirs.Shots[0][1] != Unknown {
		t.Errorf("unexpected view: %+v", view)
	}
	if stranger := g.View("x").(View); stranger.Seat != -1 || len(stranger.Mine.Ships)+len(stranger.Theirs.Ships) != 0 {
		t.Error("a stranger sees ships")
	}

	send(g, "a", CommandFire, Square{4, 0})
	send(g, "b", CommandFire, Square{9, 8})
	send(g, "a", CommandFire, Square{4, 1})
	if ships := g.View("a").(View).Theirs.Ships; len(ships) != 1 || ships[0].Size != 2 {
		t.Errorf("only the sunk ship should be shown: %+v", ships)
	}

	g.Leave("b")
	if ships := g.View("a").(View).Theirs.Ships; len(ships) != 5 {
		t.Error("all ships are shown when the game is over")
	}
}

func TestSinkingEverythingWins(t *testing.T) {
	g := newTestGame(t)
	misses := 0
	for i, size := range FleetSizes {
		for col := range size {
			over, err := send(g, "a", CommandFire, Square{i, col})
			if err != nil {
				t.Fatal(err)
			}
			if last := i == 4 && col == size-1; over != last {
				t.Fatalf("over=%v after ship %d square %d", over, i, col)
			}
			if !over {
				if _, err := send(g, "b", CommandFire, Square{5 + misses/10, misses % 10}); err != nil {
					t.Fatal(err)
				}
				misses++
			}
		}
	}
	if view := g.View("b").(View); view.Winner != "alice" || view.Reason != ReasonSunk {
		t.Errorf("unexpected end: %+v", view)
	}
}
