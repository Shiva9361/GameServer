package chess

import "github.com/Shiva9361/GameServer/gameserver"

type MoveView struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Promotion string `json:"promotion,omitempty"`
}

type PlayerView struct {
	Seat      int      `json:"seat"`
	Nickname  string   `json:"nickname"`
	Color     string   `json:"color"`
	IsCurrent bool     `json:"isCurrent"`
	Captured  []string `json:"captured"`
}

type View struct {
	Players       []PlayerView `json:"players"`
	Board         [8][8]string `json:"board"` // Board[0] is the eighth rank, Board[r][0] is the a file
	MyColor       string       `json:"myColor"`
	CurrentTurn   string       `json:"currentTurn"`
	LegalMoves    []MoveView   `json:"legalMoves,omitempty"`
	LastMove      *MoveView    `json:"lastMove,omitempty"`
	InCheck       bool         `json:"inCheck"`
	CheckSquare   string       `json:"checkSquare,omitempty"`
	Moves         []string     `json:"moves"`
	DrawOfferedBy string       `json:"drawOfferedBy,omitempty"`
	GameOver      bool         `json:"gameOver"`
	Winner        string       `json:"winner"`
	Reason        string       `json:"reason,omitempty"`
}

var promotionLetters = map[PieceType]string{Queen: "q", Rook: "r", Bishop: "b", Knight: "n"}

func moveView(m Move) MoveView {
	return MoveView{
		From:      squareName(m.From),
		To:        squareName(m.To),
		Promotion: promotionLetters[m.Promotion],
	}
}

func (g *ChessGame) View(playerID gameserver.PlayerID) any {
	seat, seated := g.playerIndex[playerID]

	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		CurrentTurn: g.players[g.pos.turn].Nickname,
		InCheck:     g.check,
		Moves:       append([]string{}, g.history...),
		GameOver:    g.over,
		Reason:      g.reason,
	}

	for rank := 7; rank >= 0; rank-- {
		for file := 0; file < 8; file++ {
			view.Board[7-rank][file] = g.pos.board[square(file, rank)].String()
		}
	}

	if seated {
		view.MyColor = Color(seat).String()
	}

	if g.check {
		view.CheckSquare = squareName(g.pos.kingSquare(g.pos.turn))
	}

	if g.lastMove != nil {
		last := moveView(*g.lastMove)
		view.LastMove = &last
	}

	if g.drawOffer >= 0 {
		view.DrawOfferedBy = g.players[g.drawOffer].Nickname
	}

	if g.over && g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}

	if !g.over && seated && Color(seat) == g.pos.turn {
		view.LegalMoves = make([]MoveView, 0, len(g.legal))
		for _, m := range g.legal {
			view.LegalMoves = append(view.LegalMoves, moveView(m))
		}
	}

	for i, player := range g.players {
		captured := make([]string, 0, len(g.captured[i]))
		for _, piece := range g.captured[i] {
			captured = append(captured, piece.String())
		}

		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			Color:     Color(i).String(),
			IsCurrent: !g.over && Color(i) == g.pos.turn,
			Captured:  captured,
		})
	}

	return view
}
