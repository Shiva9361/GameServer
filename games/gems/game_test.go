package gems

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func start(count int) *GemGame {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i].ID = gameserver.PlayerID(string(rune('a' + i)))
		players[i].Nickname = string(rune('A' + i))
	}
	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g
}

func do(t *testing.T, g *GemGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) bool {
	t.Helper()
	finished, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)})
	if err != nil {
		t.Fatalf("%s %s %s: %v", player, kind, payload, err)
	}
	return finished
}

func refuse(t *testing.T, g *GemGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) {
	t.Helper()
	if _, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)}); err == nil {
		t.Errorf("%s %s %s was accepted", player, kind, payload)
	}
}

func TestDeck(t *testing.T) {
	if len(Cards) != 90 || len(Patrons) != 10 {
		t.Fatalf("%d cards, %d patrons", len(Cards), len(Patrons))
	}
	levels := map[int]int{}
	for i, card := range Cards {
		levels[card.Level]++
		if card.ID != i {
			t.Error("the id is the index")
		}
	}
	if levels[0] != 40 || levels[1] != 30 || levels[2] != 20 {
		t.Errorf("%v", levels)
	}
	for players, gems := range map[int]int{2: 4, 3: 5, 4: 7} {
		g := start(players)
		if g.bank != [6]int{gems, gems, gems, gems, gems, 5} || len(g.patrons) != players+1 {
			t.Errorf("%d players: %v", players, g.bank)
		}
	}
}

func TestTake(t *testing.T) {
	g := start(2)
	for _, bad := range []string{`{"colors":[]}`, `{"colors":[0,1]}`, `{"colors":[0]}`, `{"colors":[0,0,1]}`, `{"colors":[0,1,5]}`, `{"colors":[0,1,2,3]}`, `{"colors":[-1,1,2]}`} {
		refuse(t, g, "a", CommandTake, bad)
	}
	do(t, g, "a", CommandTake, `{"colors":[0,1,2]}`)
	refuse(t, g, "b", CommandTake, `{"colors":[0,0]}`) // three left
	do(t, g, "b", CommandTake, `{"colors":[3,3]}`)
	g.bank = [6]int{1, 0, 0, 1, 0, 5}
	do(t, g, "a", CommandTake, `{"colors":[0,3]}`) // there are no three colors
}

func TestTenGemsAreTheLimit(t *testing.T) {
	g := start(2)
	g.hands[0].gems = [6]int{2, 2, 2, 2, 1, 0}
	do(t, g, "a", CommandTake, `{"colors":[0,1,2]}`)
	refuse(t, g, "b", CommandTake, `{"colors":[0,1,2]}`)
	refuse(t, g, "a", CommandTake, `{"colors":[0,1,2]}`)
	refuse(t, g, "a", CommandReturn, `{"color":5}`)
	refuse(t, g, "a", CommandReturn, `{"color":77}`)
	do(t, g, "a", CommandReturn, `{"color":3}`)
	do(t, g, "a", CommandReturn, `{"color":3}`)
	if g.hands[0].total() != 10 || g.currentTurn != 1 {
		t.Errorf("%d gems, turn %d", g.hands[0].total(), g.currentTurn)
	}
}

func TestBuyWithDiscountAndGold(t *testing.T) {
	g := start(2)
	card := Cards[0] // costs one of the colors 1 to 4
	g.table[0][0] = card.ID
	h := g.hands[0]
	refuse(t, g, "a", CommandBuy, `{"card":0}`)
	h.cards[1] = 1
	h.gems = [6]int{0, 0, 1, 1, 0, 1}
	do(t, g, "a", CommandBuy, `{"card":0}`)
	if h.gems != [6]int{} || h.cards[0] != 1 || g.bank[Gold] != 6 || g.table[0][0] == 0 {
		t.Errorf("gems %v, cards %v, bank %v", h.gems, h.cards, g.bank)
	}
	refuse(t, g, "b", CommandBuy, `{"card":-1}`)
	refuse(t, g, "b", CommandBuy, `{}`)
}

func TestReserve(t *testing.T) {
	g := start(2)
	id := g.table[2][1]
	do(t, g, "a", CommandReserve, fmt.Sprintf(`{"card":%d}`, id))
	do(t, g, "b", CommandReserve, `{"level":2}`)
	if g.hands[0].gems[Gold] != 1 || g.table[2][1] == id {
		t.Error("a reserved card gives gold and is replaced")
	}
	refuse(t, g, "a", CommandReserve, `{"level":3}`)
	refuse(t, g, "a", CommandReserve, `{}`)
	if seen := g.View("a").(View).Players[1].Reserved[0]; seen.Card != nil || seen.Level != 2 {
		t.Errorf("a can see the hidden card of b: %+v", seen)
	}
	if g.View("b").(View).Players[1].Reserved[0].Card == nil {
		t.Error("b can not see their own card")
	}
	refuse(t, g, "a", CommandBuy, fmt.Sprintf(`{"card":%d}`, g.hands[1].reserved[0].Card))
	g.hands[0].reserved = append(g.hands[0].reserved, Reserved{Card: 1}, Reserved{Card: 2})
	refuse(t, g, "a", CommandReserve, `{"level":0}`)
}

func TestPatronsAndTheLastRound(t *testing.T) {
	g := start(3)
	g.patrons = []Patron{Patrons[0], Patrons[0]}
	h := g.hands[1]
	h.cards = Patrons[0].Needs
	h.points = 12
	do(t, g, "a", CommandTake, `{"colors":[0,1,2]}`)
	do(t, g, "b", CommandTake, `{"colors":[0,1,2]}`)
	if h.points != 15 || len(g.patrons) != 1 || !g.lastRound || g.over {
		t.Errorf("one patron a turn, points %d", h.points)
	}
	if !do(t, g, "c", CommandTake, `{"colors":[0,1,2]}`) || g.winner != 1 {
		t.Error("the round is played to the end and then b wins")
	}
}

func TestTieGoesToFewerCards(t *testing.T) {
	g := start(2)
	g.hands[0].points, g.hands[1].points = 16, 16
	g.hands[0].bought, g.hands[1].bought = 12, 11
	g.count()
	if g.winner != 1 {
		t.Errorf("winner %d", g.winner)
	}
}
