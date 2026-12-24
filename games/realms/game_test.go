package realms

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func start(count int) *RealmGame {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i].ID = gameserver.PlayerID(string(rune('a' + i)))
		players[i].Nickname = string(rune('A' + i))
	}
	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g
}

func do(t *testing.T, g *RealmGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) bool {
	t.Helper()
	finished, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)})
	if err != nil {
		t.Fatalf("%s %s %s: %v", player, kind, payload, err)
	}
	return finished
}

func refuse(t *testing.T, g *RealmGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) {
	t.Helper()
	if _, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)}); err == nil {
		t.Errorf("%s %s %s was accepted", player, kind, payload)
	}
}

func TestDominoes(t *testing.T) {
	squares, crowns := map[int]int{}, map[int]int{}
	for _, domino := range Dominoes {
		for _, half := range domino {
			squares[half.Land]++
			crowns[half.Land] += half.Crowns
		}
	}
	if want := (map[int]int{Field: 26, Forest: 22, Lake: 18, Meadow: 14, Marsh: 10, Mine: 6}); fmt.Sprint(squares) != fmt.Sprint(want) {
		t.Errorf("squares %v", squares)
	}
	if want := (map[int]int{Field: 5, Forest: 6, Lake: 6, Meadow: 6, Marsh: 6, Mine: 10}); fmt.Sprint(crowns) != fmt.Sprint(want) {
		t.Errorf("crowns %v", crowns)
	}
}

func TestPlacing(t *testing.T) {
	g := newGrid()
	domino := Domino{{Field, 0}, {Forest, 0}}
	for at, want := range map[Place]bool{
		{4, 5, 0}:  true,  // next to the castle
		{4, 6, 2}:  true,  // the other half touches it
		{4, 4, 0}:  false, // on the castle
		{4, 3, 0}:  false, // half on it
		{3, 5, 0}:  false, // only a corner
		{0, 0, 0}:  false,
		{8, 8, 0}:  false,
		{-1, 4, 1}: false,
		{4, 5, 7}:  false,
	} {
		if g.fits(domino, at) != want {
			t.Errorf("%v: expected %v", at, want)
		}
	}
	g.put(domino, Place{4, 5, 0}) // field on 5, forest on 6
	if g.fits(Domino{{Lake, 0}, {Lake, 0}}, Place{4, 7, 0}) {
		t.Error("a lake does not go next to a forest")
	}
	if !g.fits(Domino{{Forest, 0}, {Lake, 0}}, Place{4, 7, 0}) {
		t.Error("five wide is allowed")
	}
	g.put(Domino{{Forest, 0}, {Lake, 0}}, Place{4, 7, 0})
	if g.fits(domino, Place{4, 3, 2}) || g.fits(domino, Place{4, 3, 1}) {
		t.Error("six wide is not")
	}
}

func TestScoreIsSquaresTimesCrowns(t *testing.T) {
	g := newGrid()
	g[4][5], g[4][6], g[3][6] = Half{Field, 1}, Half{Field, 0}, Half{Field, 2} // 3 * 3
	g[5][5], g[5][6] = Half{Lake, 0}, Half{Lake, 0}                            // no crowns
	g[3][4] = Half{Field, 1}                                                   // on its own, 1
	if got := g.score(); got != (Score{10, 3, 4}) {
		t.Errorf("%+v", got)
	}
}

func TestTheLowDominoGoesFirst(t *testing.T) {
	g := start(2)
	if len(g.deck) != 20 || len(g.next) != 4 {
		t.Fatalf("two players use 24 dominoes: %d and %d", len(g.deck), len(g.next))
	}
	first := g.current()
	id := g.players[first].ID
	refuse(t, g, id, CommandPlace, `{"row":4,"col":5,"dir":0}`)
	refuse(t, g, id, CommandPick, `{"slot":4}`)
	refuse(t, g, id, CommandPick, `{}`)
	do(t, g, id, CommandPick, `{"slot":3}`)
	for slot := 0; slot < 3; slot++ {
		refuse(t, g, g.players[g.current()].ID, CommandPick, `{"slot":3}`)
		do(t, g, g.players[g.current()].ID, CommandPick, fmt.Sprintf(`{"slot":%d}`, slot))
	}
	if g.step != StepPlace || g.line[3].Seat != first || g.at != 0 || g.line[0].Domino > g.line[1].Domino {
		t.Errorf("step %s, line %v", g.step, g.line)
	}
	id = g.players[g.current()].ID
	refuse(t, g, id, CommandDiscard, ``)
	refuse(t, g, id, CommandPick, `{"slot":0}`)
	do(t, g, id, CommandPlace, `{"row":4,"col":5,"dir":0}`)
	do(t, g, id, CommandPick, `{"slot":0}`)
}

func TestLeaverFreesTheirDomino(t *testing.T) {
	g := start(3)
	seat := g.current()
	do(t, g, g.players[seat].ID, CommandPick, `{"slot":0}`)
	g.Leave(g.players[seat].ID)
	if g.next[0].Seat != nobody {
		t.Error("the domino is still claimed")
	}
	do(t, g, g.players[g.current()].ID, CommandPick, `{"slot":0}`)
	do(t, g, g.players[g.current()].ID, CommandPick, `{"slot":1}`)
	if g.step != StepPlace || g.current() == seat {
		t.Error("the next round did not start")
	}
}
