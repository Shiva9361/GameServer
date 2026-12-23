package reversi

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Discs     int    `json:"discs"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Board       Board        `json:"board"`
	CurrentTurn string       `json:"currentTurn"`
	LegalMoves  []Square     `json:"legalMoves,omitempty"`
	LastMove    *Square      `json:"lastMove,omitempty"`
	Flipped     []Square     `json:"flipped,omitempty"`
	Passed      string       `json:"passed,omitempty"` // who was skipped for having no move
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *ReversiGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		Board:       g.board,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		LastMove:    g.lastMove,
		Flipped:     g.flipped,
		GameOver:    g.over,
		Reason:      g.reason,
	}

	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	if g.passed >= 0 {
		view.Passed = g.players[g.passed].Nickname
	}
	if !g.over && playerID == g.players[g.currentTurn].ID {
		view.LegalMoves = append(view.LegalMoves, g.legal...)
	}

	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
			Discs:     g.board.count(i),
		})
	}
	return view
}
