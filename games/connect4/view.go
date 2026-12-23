package connect4

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
}

type LastMove struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type View struct {
	Players      []PlayerView `json:"players"`
	Board        [][]int      `json:"board"`
	CurrentTurn  string       `json:"currentTurn"`
	LastMove     *LastMove    `json:"lastMove,omitempty"`
	WinningCells [][2]int     `json:"winningCells,omitempty"`
	LegalMoves   []int        `json:"legalMoves,omitempty"`
	GameOver     bool         `json:"gameOver"`
	Winner       string       `json:"winner"`
	Reason       string       `json:"reason,omitempty"`
}

func (g *Connect4Game) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:      make([]PlayerView, 0, len(g.players)),
		Board:        make([][]int, Rows),
		CurrentTurn:  g.players[g.currentTurn].Nickname,
		WinningCells: g.winningCells,
		GameOver:     g.over,
	}

	for row := range g.board {
		view.Board[row] = append([]int(nil), g.board[row][:]...)
	}

	if g.hasLast {
		view.LastMove = &LastMove{Row: g.lastRow, Col: g.lastCol}
	}

	if g.over {
		if g.winner >= 0 {
			view.Winner = g.players[g.winner].Nickname
			view.Reason = "connect4"
			if g.forfeit {
				view.Reason = "forfeit"
			}
		} else {
			view.Reason = "draw"
		}
	} else if playerID == g.currentPlayer() {
		view.LegalMoves = g.legalMoves()
	}

	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
		})
	}

	return view
}
