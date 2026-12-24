// Package gametest plays the games from the outside. The bot only sees what a browser would see,
// so a view that lacks something a player needs shows up as a game that gets stuck
package gametest

import (
	"encoding/json"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

type view struct {
	CurrentTurn string            `json:"currentTurn"`
	GameOver    bool              `json:"gameOver"`
	Winner      string            `json:"winner"`
	LegalMoves  []json.RawMessage `json:"legalMoves"`

	TurnState int             `json:"turnState"` // ludo and uno
	Playable  []int           `json:"playable"`  // uno
	CanPass   bool            `json:"canPass"`
	CanRoll   bool            `json:"canRoll"` // snakes
	CanDraw   bool            `json:"canDraw"` // dots and boxes
	Board     json.RawMessage `json:"board"`

	Phase   string `json:"phase"` // battleship
	Seat    int    `json:"seat"`
	Players []struct {
		Placed bool `json:"placed"`
	} `json:"players"`
	Theirs struct {
		Shots [][]int `json:"shots"`
	} `json:"theirs"`
}

func command(kind string, payload any) *gameserver.Command {
	data, err := json.Marshal(payload)
	if err != nil {
		panic(err)
	}
	return &gameserver.Command{Type: gameserver.CommandType(kind), Payload: data}
}

// Next picks a random legal command for the player the view was made for, nil when they have to wait
func Next(gameID string, data []byte, nickname string, rng *rand.Rand) *gameserver.Command {
	var v view
	if err := json.Unmarshal(data, &v); err != nil {
		panic(err)
	}
	if v.GameOver {
		return nil
	}

	if gameID == "battleship" && v.Phase == "placing" {
		if v.Players[v.Seat].Placed {
			return nil
		}
		return command("place", map[string]any{"ships": randomFleet(rng)})
	}

	if v.CurrentTurn != nickname {
		return nil
	}

	anyMove := func() json.RawMessage {
		if len(v.LegalMoves) == 0 {
			return nil
		}
		return v.LegalMoves[rng.Intn(len(v.LegalMoves))]
	}

	switch gameID {
	case "lucky", "tilework", "realms", "gems", "temple":
		return nextModern(gameID, data, v.LegalMoves, rng)
	case "ludo":
		if v.TurnState == 0 {
			return command("roll", nil)
		}
		return command("move", map[string]any{"piece": anyMove()})
	case "uno":
		if len(v.Playable) > 0 {
			colors := []string{"red", "yellow", "green", "blue"}
			return command("play", map[string]any{
				"card":  v.Playable[rng.Intn(len(v.Playable))],
				"color": colors[rng.Intn(len(colors))],
			})
		}
		if v.CanPass {
			return command("pass", nil)
		}
		return command("draw", nil)
	case "connect4":
		return command("drop", map[string]any{"column": anyMove()})
	case "chess", "checkers":
		return command("move", anyMove())
	case "reversi":
		return command("place", anyMove())
	case "snakes":
		if v.CanRoll {
			return command("roll", nil)
		}
	case "dotsboxes":
		if v.CanDraw {
			return command("draw", randomLine(v.Board, rng))
		}
	case "battleship":
		var free []map[string]int
		for row := range v.Theirs.Shots {
			for col, shot := range v.Theirs.Shots[row] {
				if shot == 0 {
					free = append(free, map[string]int{"row": row, "col": col})
				}
			}
		}
		return command("fire", free[rng.Intn(len(free))])
	}
	return nil
}

func randomLine(data []byte, rng *rand.Rand) any {
	var board struct {
		Horizontal [][]int `json:"horizontal"`
		Vertical   [][]int `json:"vertical"`
	}
	if err := json.Unmarshal(data, &board); err != nil {
		panic(err)
	}
	var free []map[string]any
	for vertical, lines := range map[bool][][]int{false: board.Horizontal, true: board.Vertical} {
		for row := range lines {
			for col, owner := range lines[row] {
				if owner == 0 {
					free = append(free, map[string]any{"vertical": vertical, "row": row, "col": col})
				}
			}
		}
	}
	return free[rng.Intn(len(free))]
}

func randomFleet(rng *rand.Rand) []map[string]any {
	taken := map[[2]int]bool{}
	var fleet []map[string]any
	for _, size := range []int{5, 4, 3, 3, 2} {
	retry:
		for {
			row, col, vertical := rng.Intn(10), rng.Intn(10), rng.Intn(2) == 0
			squares := make([][2]int, size)
			for i := range squares {
				squares[i] = [2]int{row, col + i}
				if vertical {
					squares[i] = [2]int{row + i, col}
				}
				if squares[i][0] > 9 || squares[i][1] > 9 || taken[squares[i]] {
					continue retry
				}
			}
			for _, square := range squares {
				taken[square] = true
			}
			fleet = append(fleet, map[string]any{"row": row, "col": col, "vertical": vertical})
			break
		}
	}
	return fleet
}
