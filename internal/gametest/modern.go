package gametest

import (
	"encoding/json"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

func nextModern(gameID string, data []byte, legal []json.RawMessage, rng *rand.Rand) *gameserver.Command {
	decode := func(v any) {
		if err := json.Unmarshal(data, v); err != nil {
			panic(err)
		}
	}

	switch gameID {
	case "lucky":
		var v struct {
			Phase   string `json:"phase"`
			CanStay bool   `json:"canStay"`
			Targets []int  `json:"targets"`
		}
		decode(&v)
		switch {
		case v.Phase == "scored":
			return command("deal", nil)
		case v.Phase == "target":
			return command("target", map[string]int{"seat": v.Targets[rng.Intn(len(v.Targets))]})
		case v.CanStay && rng.Intn(3) == 0:
			return command("stay", nil)
		}
		return command("hit", nil)

	case "tilework":
		var v struct {
			Factories  [][]int `json:"factories"`
			Centre     []int   `json:"centre"`
			LegalLines [][]int `json:"legalLines"`
		}
		decode(&v)
		var takes []map[string]int
		add := func(source int, tiles []int) {
			for _, color := range tiles {
				for _, line := range v.LegalLines[color] {
					takes = append(takes, map[string]int{"source": source, "color": color, "line": line})
				}
				if len(v.LegalLines[color]) == 0 {
					takes = append(takes, map[string]int{"source": source, "color": color, "line": -1})
				}
			}
		}
		add(-1, v.Centre)
		for i, factory := range v.Factories {
			add(i, factory)
		}
		return command("take", takes[rng.Intn(len(takes))])

	case "realms":
		var v struct {
			Step        string `json:"step"`
			MustDiscard bool   `json:"mustDiscard"`
			Next        []struct {
				Seat int `json:"seat"`
			} `json:"next"`
		}
		decode(&v)
		if v.MustDiscard {
			return command("discard", nil)
		}
		if v.Step == "place" {
			return command("place", legal[rng.Intn(len(legal))])
		}
		var free []int
		for i, slot := range v.Next {
			if slot.Seat < 0 {
				free = append(free, i)
			}
		}
		return command("pick", map[string]int{"slot": free[rng.Intn(len(free))]})

	case "gems":
		var v struct {
			Bank       [6]int `json:"bank"`
			Affordable []int  `json:"affordable"`
			CanReserve bool   `json:"canReserve"`
			MustReturn bool   `json:"mustReturn"`
			CanPass    bool   `json:"canPass"`
			Table      [3][]*struct {
				ID int `json:"id"`
			} `json:"table"`
			Players []struct {
				IsCurrent bool   `json:"isCurrent"`
				Gems      [6]int `json:"gems"`
			} `json:"players"`
		}
		decode(&v)
		if v.MustReturn {
			for _, player := range v.Players {
				for _, color := range rng.Perm(6) {
					if player.IsCurrent && player.Gems[color] > 0 {
						return command("return", map[string]int{"color": color})
					}
				}
			}
		}
		if v.CanPass {
			return command("pass", nil)
		}
		if len(v.Affordable) > 0 && rng.Intn(5) > 0 {
			return command("buy", map[string]int{"card": v.Affordable[rng.Intn(len(v.Affordable))]})
		}
		var colors []int
		for _, color := range rng.Perm(5) {
			if v.Bank[color] > 0 && len(colors) < 3 {
				colors = append(colors, color)
			}
			if v.Bank[color] >= 4 && rng.Intn(6) == 0 {
				return command("take", map[string][]int{"colors": {color, color}})
			}
		}
		if v.CanReserve && (len(colors) == 0 || rng.Intn(8) == 0) {
			for {
				if card := v.Table[rng.Intn(3)][rng.Intn(4)]; card != nil {
					return command("reserve", map[string]int{"card": card.ID})
				}
			}
		}
		if len(colors) == 0 {
			return command("buy", map[string]int{"card": v.Affordable[0]})
		}
		return command("take", map[string][]int{"colors": colors})

	case "temple":
		if len(legal) > 0 {
			return command("move", legal[rng.Intn(len(legal))])
		}
		var v struct {
			Players []struct {
				IsCurrent bool `json:"isCurrent"`
				Hand      []struct {
					ID int `json:"id"`
				} `json:"hand"`
			} `json:"players"`
		}
		decode(&v)
		for _, player := range v.Players {
			if player.IsCurrent {
				return command("pass", map[string]int{"card": player.Hand[rng.Intn(2)].ID})
			}
		}
	}
	return nil
}
