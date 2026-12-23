package ludo

import "github.com/Shiva9361/GameServer/gameserver"

type PieceView struct {
	State    PieceState `json:"state"`
	Progress int        `json:"progress"`
}

type PlayerView struct {
	Seat      int         `json:"seat"`
	Nickname  string      `json:"nickname"`
	Pieces    []PieceView `json:"pieces"`
	Finished  int         `json:"finished"`
	IsCurrent bool        `json:"isCurrent"`
	Left      bool        `json:"left"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	CurrentTurn string       `json:"currentTurn"`
	TurnState   TurnState    `json:"turnState"`
	Dice        int          `json:"dice"`
	Finished    []string     `json:"finished"`
	LegalMoves  []int        `json:"legalMoves,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
}

func (g *LudoGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		CurrentTurn: g.players[g.currentTurn].Nickname,
		TurnState:   g.turnState,
		Dice:        g.dice,
		Finished:    make([]string, 0, len(g.finished)),
		GameOver:    g.over,
	}

	if g.over && len(g.finished) > 0 {
		view.Winner = g.players[g.playerIndex[g.finished[0]]].Nickname
	}

	if !g.over && playerID == g.currentPlayer() && g.turnState == WaitingForMove {
		view.LegalMoves = g.legalMoves(playerID)
	}

	for _, id := range g.finished {
		view.Finished = append(view.Finished, g.players[g.playerIndex[id]].Nickname)
	}

	for _, player := range g.players {
		state := g.playerStates[player.ID]

		pv := PlayerView{
			Seat:      g.playerIndex[player.ID],
			Nickname:  player.Nickname,
			Finished:  state.Finished,
			IsCurrent: !g.over && player.ID == g.currentPlayer(),
			Left:      state.Left,
			Pieces:    make([]PieceView, PiecesPerPlayer),
		}

		for i, piece := range state.Pieces {
			pv.Pieces[i] = PieceView{
				State:    piece.state,
				Progress: piece.Progress,
			}
		}

		view.Players = append(view.Players, pv)
	}

	return view
}
