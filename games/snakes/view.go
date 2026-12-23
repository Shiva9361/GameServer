package snakes

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
	Position  int    `json:"position"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Links       []Link       `json:"links"` // the client draws the board from this
	CurrentTurn string       `json:"currentTurn"`
	CanRoll     bool         `json:"canRoll"`
	LastRoll    *Roll        `json:"lastRoll,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *SnakesGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		Links:       Links,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		CanRoll:     !g.over && g.players[g.currentTurn].ID == playerID,
		LastRoll:    g.lastRoll,
		GameOver:    g.over,
		Reason:      g.reason,
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
			Left:      g.left[i],
			Position:  g.positions[i],
		})
	}
	return view
}
