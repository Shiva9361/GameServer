package checkers

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Pieces    int    `json:"pieces"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Board       Board        `json:"board"`
	CurrentTurn string       `json:"currentTurn"`
	LegalMoves  []Move       `json:"legalMoves,omitempty"`
	Chain       *Square      `json:"chain,omitempty"`
	LastMove    *Move        `json:"lastMove,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *CheckersGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		Board:       g.board,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		Chain:       g.chain,
		LastMove:    g.lastMove,
		GameOver:    g.over,
		Reason:      g.reason,
	}

	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	if !g.over && playerID == g.players[g.currentTurn].ID {
		view.LegalMoves = append(view.LegalMoves, g.legal...)
	}

	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
			Pieces:    g.board.count(i),
		})
	}
	return view
}
