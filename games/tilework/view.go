package tilework

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
	Mat
	Gained int `json:"gained"` // in the last round
	Bonus  int `json:"bonus"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Factories   [][]int      `json:"factories"`
	Centre      []int        `json:"centre"`
	Marker      bool         `json:"marker"`
	Round       int          `json:"round"`
	CurrentTurn string       `json:"currentTurn"`
	LegalLines  [][]int      `json:"legalLines,omitempty"` // by color, the floor is always possible
	Last        *LastTake    `json:"last,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *TileGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Factories:   make([][]int, len(g.factories)),
		Centre:      append([]int{}, g.centre...),
		Marker:      g.marker,
		Round:       g.round,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		Last:        g.last,
		GameOver:    g.over,
		Reason:      g.reason,
	}
	for i, factory := range g.factories {
		view.Factories[i] = append([]int{}, factory...)
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	if !g.over && playerID == g.players[g.currentTurn].ID {
		for color := range Colors {
			view.LegalLines = append(view.LegalLines, g.mats[g.currentTurn].legalLines(color))
		}
	}
	for i, player := range g.players {
		p := PlayerView{Seat: i, Nickname: player.Nickname, IsCurrent: !g.over && i == g.currentTurn, Left: g.left[i], Mat: *g.mats[i]}
		p.Floor = append([]int{}, p.Floor...)
		if g.gained != nil {
			p.Gained = g.gained[i]
		}
		if g.bonus != nil {
			p.Bonus = g.bonus[i]
		}
		view.Players = append(view.Players, p)
	}
	return view
}
