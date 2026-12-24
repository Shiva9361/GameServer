package tilework

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func start(count int) *TileGame {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i].ID = gameserver.PlayerID(string(rune('a' + i)))
		players[i].Nickname = string(rune('A' + i))
	}
	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g
}

func do(t *testing.T, g *TileGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) bool {
	t.Helper()
	finished, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)})
	if err != nil {
		t.Fatalf("%s %s %s: %v", player, kind, payload, err)
	}
	return finished
}

func refuse(t *testing.T, g *TileGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) {
	t.Helper()
	if _, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)}); err == nil {
		t.Errorf("%s %s %s was accepted", player, kind, payload)
	}
}

func TestSetup(t *testing.T) {
	for players, factories := range map[int]int{2: 5, 3: 7, 4: 9} {
		g := start(players)
		if len(g.factories) != factories || len(g.bag) != 100-4*factories {
			t.Errorf("%d players: %d factories, %d tiles left", players, len(g.factories), len(g.bag))
		}
	}
}

func TestTakingTiles(t *testing.T) {
	g := start(2)
	g.factories = [][]int{{0, 0, 1, 2}, {3, 3, 3, 3}}
	refuse(t, g, "b", CommandTake, `{"source":0,"color":0,"line":1}`)
	refuse(t, g, "a", CommandTake, `{"source":0,"color":4,"line":1}`)
	refuse(t, g, "a", CommandTake, `{"source":-1,"color":0,"line":1}`)
	do(t, g, "a", CommandTake, `{"source":0,"color":0,"line":0}`)
	if g.mats[0].Lines[0] != (Line{0, 1}) || len(g.mats[0].Floor) != 1 {
		t.Errorf("one tile fits and one falls: %+v", g.mats[0])
	}
	if len(g.centre) != 2 {
		t.Errorf("the rest goes to the centre, got %v", g.centre)
	}

	do(t, g, "b", CommandTake, `{"source":-1,"color":1,"line":4}`)
	if g.starter != 1 || g.marker || g.mats[1].Floor[0] != Marker {
		t.Error("the first to take from the centre gets the marker")
	}
	refuse(t, g, "a", CommandTake, `{"source":1,"color":3,"line":0}`) // full
	do(t, g, "a", CommandTake, `{"source":-1,"color":2,"line":2}`)
	refuse(t, g, "b", CommandTake, `{"source":1,"color":3,"line":4}`) // another color is on it
	g.mats[1].Wall[3][Column(3, 3)] = true
	refuse(t, g, "b", CommandTake, `{"source":1,"color":3,"line":3}`) // already on the wall
	do(t, g, "b", CommandTake, `{"source":1,"color":3,"line":-1}`)

	// that was the last tile: 1 point minus 1 for a, minus 1-1-2-2-2 for b who can not go below zero
	if g.round != 2 || g.currentTurn != 1 || g.mats[0].Score != 0 || g.mats[1].Score != 0 {
		t.Errorf("round %d, turn %d, scores %d %d", g.round, g.currentTurn, g.mats[0].Score, g.mats[1].Score)
	}
	if !g.mats[0].Wall[0][0] || g.mats[0].Lines[2].Count != 1 {
		t.Error("full lines move to the wall and the others wait")
	}
}

func TestScoring(t *testing.T) {
	m := Mat{}
	for _, at := range [][2]int{{2, 0}, {2, 1}, {2, 3}, {0, 2}, {1, 2}} {
		m.Wall[at[0]][at[1]] = true
	}
	m.Wall[2][2] = true
	if got := m.worth(2, 2); got != 4+3 {
		t.Errorf("a row of 4 and a column of 3, got %d", got)
	}
	m = Mat{}
	m.Wall[4][4] = true
	if got := m.worth(4, 4); got != 1 {
		t.Errorf("a tile alone, got %d", got)
	}

	m = Mat{}
	for i := range Size {
		m.Wall[0][i] = true
		m.Wall[i][0] = true
		m.Wall[i][Column(i, 2)] = true
	}
	if got := m.bonus(); got != 2+7+10 {
		t.Errorf("bonus %d", got)
	}
}

func TestEndAndTie(t *testing.T) {
	g := start(2)
	for seat := range 2 {
		for col := 1; col < Size; col++ {
			g.mats[seat].Wall[0][col] = true
		}
	}
	g.mats[0].Lines[0] = Line{0, 1}
	g.factories, g.centre = [][]int{{4}}, nil
	if !do(t, g, "a", CommandTake, `{"source":0,"color":4,"line":-1}`) || g.winner != 0 {
		t.Errorf("a full row ends the game, winner %d", g.winner)
	}
	if g.mats[0].Score != 5-1+2 {
		t.Errorf("score %d", g.mats[0].Score)
	}
}

// no tile may get lost or appear
func TestTilesAreConserved(t *testing.T) {
	g := start(4)
	rng := rand.New(rand.NewSource(7))
	for !g.over {
		total := len(g.bag) + len(g.lid) + len(g.centre)
		for _, factory := range g.factories {
			total += len(factory)
		}
		for _, mat := range g.mats {
			for row := range Size {
				total += mat.Lines[row].Count
				for _, on := range mat.Wall[row] {
					if on {
						total++
					}
				}
			}
			for _, tile := range mat.Floor {
				if tile != Marker {
					total++
				}
			}
		}
		if total != 100 {
			t.Fatalf("%d tiles in round %d", total, g.round)
		}
		take := Take{rng.Intn(len(g.factories)+1) - 1, rng.Intn(Colors), rng.Intn(Size+1) - 1}
		data, _ := json.Marshal(take)
		g.Handle(g.players[g.currentTurn].ID, gameserver.Command{Type: CommandTake, Payload: data})
	}
}
