package dotsboxes

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
	Score     int    `json:"score"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Board       Board        `json:"board"`
	CurrentTurn string       `json:"currentTurn"`
	CanDraw     bool         `json:"canDraw"`
	LastLine    *Line        `json:"lastLine,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *DotsGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		Board:       g.board,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		CanDraw:     !g.over && g.players[g.currentTurn].ID == playerID,
		LastLine:    g.lastLine,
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
			Score:     g.board.score(i),
		})
	}
	return view
}
