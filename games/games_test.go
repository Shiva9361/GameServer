// Package games_test holds the checks that every game has to pass
package games_test

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/games/battleship"
	"github.com/Shiva9361/GameServer/games/checkers"
	"github.com/Shiva9361/GameServer/games/chess"
	"github.com/Shiva9361/GameServer/games/connect4"
	"github.com/Shiva9361/GameServer/games/dotsboxes"
	"github.com/Shiva9361/GameServer/games/gems"
	"github.com/Shiva9361/GameServer/games/lucky"
	"github.com/Shiva9361/GameServer/games/ludo"
	"github.com/Shiva9361/GameServer/games/realms"
	"github.com/Shiva9361/GameServer/games/reversi"
	"github.com/Shiva9361/GameServer/games/snakes"
	"github.com/Shiva9361/GameServer/games/temple"
	"github.com/Shiva9361/GameServer/games/tilework"
	"github.com/Shiva9361/GameServer/games/uno"
	"github.com/Shiva9361/GameServer/gameserver"
	"github.com/Shiva9361/GameServer/internal/gametest"
)

var all = map[string]gameserver.GameFactory{
	"ludo":       func() gameserver.Game { return ludo.NewGame() },
	"uno":        func() gameserver.Game { return uno.NewGame() },
	"chess":      func() gameserver.Game { return chess.NewGame() },
	"connect4":   func() gameserver.Game { return connect4.NewGame() },
	"checkers":   func() gameserver.Game { return checkers.NewGame() },
	"reversi":    func() gameserver.Game { return reversi.NewGame() },
	"battleship": func() gameserver.Game { return battleship.NewGame() },
	"snakes":     func() gameserver.Game { return snakes.NewGame() },
	"lucky":      func() gameserver.Game { return lucky.NewGame() },
	"tilework":   func() gameserver.Game { return tilework.NewGame() },
	"realms":     func() gameserver.Game { return realms.NewGame() },
	"gems":       func() gameserver.Game { return gems.NewGame() },
	"temple":     func() gameserver.Game { return temple.NewGame() },
	"dotsboxes":  func() gameserver.Game { return dotsboxes.NewGame() },
}

func newGame(id string, count int, rng *rand.Rand) (gameserver.Game, []gameserver.PlayerInfo) {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i] = gameserver.PlayerInfo{ID: gameserver.PlayerID(fmt.Sprint("id-", i)), Nickname: fmt.Sprint("player", i)}
	}
	game := all[id]()
	game.Init(players, rng)
	return game, players
}

type result struct {
	GameOver    bool   `json:"gameOver"`
	Winner      string `json:"winner"`
	CurrentTurn string `json:"currentTurn"`
}

func look(t *testing.T, game gameserver.Game, id gameserver.PlayerID) ([]byte, result) {
	t.Helper()
	data, err := json.Marshal(game.View(id))
	if err != nil {
		t.Fatalf("the view cannot be encoded: %v", err)
	}
	var r result
	if err := json.Unmarshal(data, &r); err != nil {
		t.Fatal(err)
	}
	return data, r
}

const maxMoves = 20000

// playout plays random legal moves until the game ends. With leaveChance players also drop out along the way
func playout(t *testing.T, id string, count int, seed int64, leaveChance float64) {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	game, players := newGame(id, count, rng)
	left := map[gameserver.PlayerID]bool{}

	for move := 0; move < maxMoves; move++ {
		if rng.Float64() < leaveChance {
			p := players[rng.Intn(count)]
			if !left[p.ID] {
				left[p.ID] = true
				if game.Leave(p.ID) {
					checkEnd(t, game, players, left)
					return
				}
				if len(left) >= count-1 {
					t.Fatalf("%s/%d seed %d: one player left and the game goes on", id, count, seed)
				}
			}
		}

		acted := false
		for _, i := range rng.Perm(count) {
			p := players[i]
			data, view := look(t, game, p.ID)
			if view.GameOver {
				t.Fatalf("%s/%d seed %d: the view is over but the game did not say so", id, count, seed)
			}
			if left[p.ID] {
				if view.CurrentTurn == p.Nickname {
					t.Fatalf("%s/%d seed %d: it is the turn of %s, who left", id, count, seed, p.Nickname)
				}
				continue
			}
			cmd := gametest.Next(id, data, p.Nickname, rng)
			if cmd == nil {
				continue
			}
			finished, err := game.Handle(p.ID, *cmd)
			if err != nil {
				t.Fatalf("%s/%d seed %d move %d: %s %s rejected: %v", id, count, seed, move, cmd.Type, cmd.Payload, err)
			}
			if finished {
				checkEnd(t, game, players, left)
				return
			}
			acted = true
			break
		}
		if !acted {
			t.Fatalf("%s/%d seed %d: nobody can move after %d moves", id, count, seed, move)
		}
	}
	t.Fatalf("%s/%d seed %d: no end after %d moves", id, count, seed, maxMoves)
}

func checkEnd(t *testing.T, game gameserver.Game, players []gameserver.PlayerInfo, left map[gameserver.PlayerID]bool) {
	t.Helper()
	_, first := look(t, game, players[0].ID)
	for _, p := range players {
		data, view := look(t, game, p.ID)
		if !view.GameOver || view.Winner != first.Winner {
			t.Fatalf("%s sees a different end: %s", p.Nickname, data)
		}
		if _, err := game.Handle(p.ID, gameserver.Command{Type: "roll"}); err == nil {
			t.Fatal("a finished game accepted a command")
		}
	}
	if len(left) == len(players)-1 && first.Winner == "" {
		t.Fatal("the last player left did not win")
	}
}

func forEachSize(t *testing.T, test func(t *testing.T, id string, count int)) {
	for id, factory := range all {
		game := factory()
		for count := game.MinPlayers(); count <= game.MaxPlayers(); count++ {
			t.Run(fmt.Sprintf("%s/%d", id, count), func(t *testing.T) {
				t.Parallel()
				test(t, id, count)
			})
		}
	}
}

func TestPlayouts(t *testing.T) {
	forEachSize(t, func(t *testing.T, id string, count int) {
		for seed := int64(0); seed < 15; seed++ {
			playout(t, id, count, seed, 0)
		}
	})
}

func TestPlayoutsWithDropouts(t *testing.T) {
	forEachSize(t, func(t *testing.T, id string, count int) {
		for seed := int64(100); seed < 140; seed++ {
			playout(t, id, count, seed, 0.03)
		}
	})
}

func TestLeaveTwoPlayers(t *testing.T) {
	for id := range all {
		for leaver := range 2 {
			game, players := newGame(id, 2, rand.New(rand.NewSource(1)))
			if !game.Leave(players[leaver].ID) {
				t.Errorf("%s: goes on with one player", id)
			}
			if _, view := look(t, game, players[leaver].ID); !view.GameOver || view.Winner != players[1-leaver].Nickname {
				t.Errorf("%s: expected %s to win, got %+v", id, players[1-leaver].Nickname, view)
			}
		}
	}
}

func TestStrangersCannotPlay(t *testing.T) {
	for id := range all {
		game, players := newGame(id, 2, rand.New(rand.NewSource(1)))
		before, _ := look(t, game, players[0].ID)
		for _, kind := range []string{"roll", "move", "play", "draw", "drop", "place", "fire", "resign"} {
			if _, err := game.Handle("stranger", gameserver.Command{Type: gameserver.CommandType(kind), Payload: []byte(`{}`)}); err == nil {
				t.Errorf("%s: a stranger could %s", id, kind)
			}
		}
		look(t, game, "stranger") // must not panic
		if after, _ := look(t, game, players[0].ID); string(before) != string(after) {
			t.Errorf("%s: a stranger changed the game", id)
		}
	}
}

// FuzzHandle sends whatever a hostile client could send. A game may refuse it but never panic,
// and a refused command must leave the game as it was
func FuzzHandle(f *testing.F) {
	kinds := []string{"roll", "move", "play", "draw", "pass", "drop", "place", "fire", "resign", "offerDraw", "acceptDraw", "",
		"take", "reserve", "buy", "return", "pick", "discard", "hit", "stay", "target", "deal"}
	for i, payload := range []string{
		``, `null`, `{}`, `[]`, `"x"`, `{"piece":-1}`, `{"piece":4}`, `{"column":99}`, `{"card":-5,"color":"wild"}`,
		`{"from":"z9","to":""}`, `{"from":{"row":-1,"col":9},"to":{"row":8,"col":-3}}`, `{"row":9223372036854775807,"col":-9223372036854775808}`,
		`{"vertical":true,"row":5,"col":6}`, `{"ships":[{"row":9223372036854775807,"col":0,"vertical":true},{},{},{},{}]}`, `{"ships":[]}`,
		`{"source":-9223372036854775808,"color":9,"line":5}`, `{"source":0,"color":0,"line":-2}`, `{"colors":[0,1,2]}`, `{"colors":[9223372036854775807]}`,
		`{"card":9223372036854775807,"level":-7}`, `{"slot":-1}`, `{"slot":2}`, `{"row":4,"col":5,"dir":9223372036854775807}`, `{"seat":-1}`, `{"seat":1}`, `{}`,
	} {
		f.Add(uint8(i%len(kinds)), []byte(payload), int64(i))
	}

	f.Fuzz(func(t *testing.T, kind uint8, payload []byte, seed int64) {
		for id := range all {
			rng := rand.New(rand.NewSource(seed))
			game, players := newGame(id, 2, rng)
			// get past the opening first
			for range int(uint64(seed) % 12) {
				for _, p := range players {
					data, _ := look(t, game, p.ID)
					if cmd := gametest.Next(id, data, p.Nickname, rng); cmd != nil {
						game.Handle(p.ID, *cmd)
					}
				}
			}
			for _, p := range players {
				before, _ := look(t, game, p.ID)
				_, err := game.Handle(p.ID, gameserver.Command{Type: gameserver.CommandType(kinds[int(kind)%len(kinds)]), Payload: payload})
				after, _ := look(t, game, p.ID)
				if err != nil && string(before) != string(after) {
					t.Fatalf("%s: a refused command changed the game\n%s\n%s", id, before, after)
				}
			}
		}
	})
}
