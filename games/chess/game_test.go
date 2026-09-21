package chess

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

// seat 0 is white and seat 1 is black
func newTestGame() (*ChessGame, [2]gameserver.PlayerID) {
	ids := [2]gameserver.PlayerID{"white", "black"}
	g := NewGame()
	g.Init([]gameserver.PlayerInfo{
		{ID: ids[0], Nickname: "alice"},
		{ID: ids[1], Nickname: "bob"},
	}, rand.New(rand.NewSource(1)))
	return g, ids
}

func newTestGameFrom(t *testing.T, fen string) (*ChessGame, [2]gameserver.PlayerID) {
	t.Helper()
	g, ids := newTestGame()
	pos, err := parseFEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	g.start(pos)
	return g, ids
}

// move plays "e2e4" or "e7e8q" for whoever is to move
func move(g *ChessGame, ids [2]gameserver.PlayerID, uci string) (bool, error) {
	payload := MovePayload{From: uci[0:2], To: uci[2:4]}
	if len(uci) == 5 {
		payload.Promotion = uci[4:5]
	}
	raw, _ := json.Marshal(payload)
	return g.Handle(ids[g.pos.turn], gameserver.Command{Type: CommandMove, Payload: raw})
}

func play(t *testing.T, g *ChessGame, ids [2]gameserver.PlayerID, moves string) bool {
	t.Helper()
	finished := false
	list := strings.Fields(moves)
	for i, m := range list {
		var err error
		finished, err = move(g, ids, m)
		if err != nil {
			t.Fatalf("move %d (%s) rejected: %v", i+1, m, err)
		}
		if finished && i != len(list)-1 {
			t.Fatalf("game finished early on move %d (%s)", i+1, m)
		}
	}
	return finished
}

func command(g *ChessGame, id gameserver.PlayerID, t gameserver.CommandType) (bool, error) {
	return g.Handle(id, gameserver.Command{Type: t})
}

func viewOf(g *ChessGame, id gameserver.PlayerID) View {
	return g.View(id).(View)
}

func TestFoolsMate(t *testing.T) {
	g, ids := newTestGame()

	if !play(t, g, ids, "f2f3 e7e5 g2g4 d8h4") {
		t.Fatal("expected checkmate to finish the game")
	}

	view := viewOf(g, ids[0])
	if !view.GameOver || view.Winner != "bob" || view.Reason != ReasonCheckmate {
		t.Fatalf("unexpected result: over=%v winner=%q reason=%q", view.GameOver, view.Winner, view.Reason)
	}
	if want := []string{"f3", "e5", "g4", "Qh4#"}; !reflect.DeepEqual(view.Moves, want) {
		t.Fatalf("moves = %v, want %v", view.Moves, want)
	}
	if !view.InCheck || view.CheckSquare != "e1" {
		t.Fatalf("the mated king on e1 should be marked, got check=%v square=%q", view.InCheck, view.CheckSquare)
	}
	if len(view.LegalMoves) != 0 {
		t.Fatalf("no moves once the game is over, got %v", view.LegalMoves)
	}
}

func TestScholarsMate(t *testing.T) {
	g, ids := newTestGame()

	if !play(t, g, ids, "e2e4 e7e5 d1h5 b8c6 f1c4 g8f6 h5f7") {
		t.Fatal("expected checkmate")
	}

	view := viewOf(g, ids[1])
	if view.Winner != "alice" || view.Reason != ReasonCheckmate {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}
	if last := view.Moves[len(view.Moves)-1]; last != "Qxf7#" {
		t.Fatalf("last move = %q, want Qxf7#", last)
	}
}

func TestRejectedMoves(t *testing.T) {
	g, ids := newTestGame()

	if _, err := move(g, [2]gameserver.PlayerID{ids[1], ids[1]}, "e2e4"); err == nil {
		t.Error("black moving first should be rejected")
	}

	for _, bad := range []string{"e2e5", "e1e2", "e7e5", "a1a3", "b1b3", "e4e5"} {
		if _, err := move(g, ids, bad); err == nil {
			t.Errorf("%s should be rejected in the start position", bad)
		}
	}

	raw, _ := json.Marshal(MovePayload{From: "z9", To: "e4"})
	if _, err := g.Handle(ids[0], gameserver.Command{Type: CommandMove, Payload: raw}); err == nil {
		t.Error("a square that does not exist should be rejected")
	}
	if _, err := g.Handle(ids[0], gameserver.Command{Type: CommandMove, Payload: []byte("nonsense")}); err == nil {
		t.Error("a broken payload should be rejected")
	}
	if _, err := g.Handle("stranger", gameserver.Command{Type: CommandResign}); err == nil {
		t.Error("somebody who is not playing cannot resign")
	}
	if _, err := command(g, ids[0], "shout"); err == nil {
		t.Error("an unknown command should be rejected")
	}

	if len(g.history) != 0 || g.pos.turn != White {
		t.Fatal("rejected commands must not change the game")
	}
}

func TestPinnedPieceCannotMove(t *testing.T) {
	// the knight on e2 shields the white king from the rook on e8
	g, ids := newTestGameFrom(t, "4r2k/8/8/8/8/8/4N3/4K3 w - - 0 1")

	if _, err := move(g, ids, "e2c3"); err == nil {
		t.Fatal("a pinned knight must not move")
	}
	if _, err := move(g, ids, "e1d1"); err != nil {
		t.Fatalf("the king can step aside: %v", err)
	}
}

func TestEnPassant(t *testing.T) {
	g, ids := newTestGame()

	play(t, g, ids, "e2e4 a7a6 e4e5 d7d5")

	if got := viewOf(g, ids[0]).LegalMoves; !containsMove(got, "e5", "d6") {
		t.Fatal("e5xd6 en passant should be legal right after d7d5")
	}

	play(t, g, ids, "e5d6")

	view := viewOf(g, ids[0])
	if view.Board[3][3] != "" {
		t.Fatalf("the captured d5 pawn should be gone, found %q", view.Board[3][3])
	}
	if view.Board[2][3] != "wP" {
		t.Fatalf("the capturing pawn should be on d6, found %q", view.Board[2][3])
	}
	if got := view.Moves[len(view.Moves)-1]; got != "exd6" {
		t.Fatalf("en passant notation = %q, want exd6", got)
	}
	if got := view.Players[0].Captured; !reflect.DeepEqual(got, []string{"bP"}) {
		t.Fatalf("white should have captured a black pawn, got %v", got)
	}

	// the right expires after one move
	g, ids = newTestGame()
	play(t, g, ids, "e2e4 a7a6 e4e5 d7d5 h2h3 h7h6")
	if _, err := move(g, ids, "e5d6"); err == nil {
		t.Fatal("en passant is only possible immediately")
	}
}

func TestCastling(t *testing.T) {
	g, ids := newTestGameFrom(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")

	play(t, g, ids, "e1g1")

	view := viewOf(g, ids[0])
	if view.Board[7][6] != "wK" || view.Board[7][5] != "wR" || view.Board[7][7] != "" || view.Board[7][4] != "" {
		t.Fatalf("white castled king side wrongly: %v", view.Board[7])
	}

	play(t, g, ids, "e8c8")

	view = viewOf(g, ids[0])
	if view.Board[0][2] != "bK" || view.Board[0][3] != "bR" || view.Board[0][0] != "" || view.Board[0][4] != "" {
		t.Fatalf("black castled queen side wrongly: %v", view.Board[0])
	}
	if want := []string{"O-O", "O-O-O"}; !reflect.DeepEqual(view.Moves, want) {
		t.Fatalf("moves = %v, want %v", view.Moves, want)
	}
}

func TestCastlingRules(t *testing.T) {
	// the rook on f8 covers f1, so the king cannot pass over it but castling long is fine
	g, ids := newTestGameFrom(t, "5r1k/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	if _, err := move(g, ids, "e1g1"); err == nil {
		t.Error("castling through an attacked square should be rejected")
	}
	if _, err := move(g, ids, "e1c1"); err != nil {
		t.Errorf("castling long should be allowed: %v", err)
	}

	// castling out of check
	g, ids = newTestGameFrom(t, "4r2k/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	if _, err := move(g, ids, "e1g1"); err == nil {
		t.Error("castling out of check should be rejected")
	}
	if _, err := move(g, ids, "e1c1"); err == nil {
		t.Error("castling out of check should be rejected")
	}

	// castling into check
	g, ids = newTestGameFrom(t, "6rk/8/8/8/8/8/8/R3K2R w KQ - 0 1")
	if _, err := move(g, ids, "e1g1"); err == nil {
		t.Error("castling into check should be rejected")
	}

	// the right is gone after the rook has moved, even if it comes back
	g, ids = newTestGameFrom(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")
	play(t, g, ids, "h1h2 a8a7 h2h1 a7a8")
	if _, err := move(g, ids, "e1g1"); err == nil {
		t.Error("castling after the rook moved should be rejected")
	}
	if _, err := move(g, ids, "e1c1"); err != nil {
		t.Errorf("the other rook did not move, castling long should be allowed: %v", err)
	}
}

func TestPromotion(t *testing.T) {
	g, ids := newTestGameFrom(t, "8/P6k/8/8/8/8/8/K7 w - - 0 1")

	if _, err := move(g, ids, "a7a8"); err == nil || !strings.Contains(err.Error(), "promote") {
		t.Fatalf("promoting without a piece should ask for one, got %v", err)
	}
	if _, err := move(g, ids, "a7a8k"); err == nil {
		t.Fatal("promoting to a king should be rejected")
	}
	if _, err := move(g, ids, "a7a8p"); err == nil {
		t.Fatal("promoting to a pawn should be rejected")
	}

	view := viewOf(g, ids[0])
	count := 0
	for _, m := range view.LegalMoves {
		if m.From == "a7" && m.To == "a8" {
			count++
		}
	}
	if count != 4 {
		t.Fatalf("expected 4 promotion choices, got %d", count)
	}

	if _, err := move(g, ids, "a7a8n"); err != nil {
		t.Fatal(err)
	}

	view = viewOf(g, ids[0])
	if view.Board[0][0] != "wN" {
		t.Fatalf("the pawn should have become a knight, found %q", view.Board[0][0])
	}
	if got := view.Moves[0]; got != "a8=N" {
		t.Fatalf("notation = %q, want a8=N", got)
	}
}

func TestPromotionWithCheck(t *testing.T) {
	g, ids := newTestGameFrom(t, "7k/P7/8/8/8/8/8/K7 w - - 0 1")

	play(t, g, ids, "a7a8q")

	view := viewOf(g, ids[0])
	if got := view.Moves[0]; got != "a8=Q+" {
		t.Fatalf("notation = %q, want a8=Q+", got)
	}
	if !view.InCheck || view.CheckSquare != "h8" {
		t.Fatalf("black king on h8 should be in check, got check=%v square=%q", view.InCheck, view.CheckSquare)
	}
}

func TestStalemate(t *testing.T) {
	g, ids := newTestGameFrom(t, "7k/8/6K1/8/8/8/8/5Q2 w - - 0 1")

	if !play(t, g, ids, "f1f7") {
		t.Fatal("stalemate should finish the game")
	}

	view := viewOf(g, ids[0])
	if !view.GameOver || view.Winner != "" || view.Reason != ReasonStalemate {
		t.Fatalf("expected a stalemate, got over=%v winner=%q reason=%q", view.GameOver, view.Winner, view.Reason)
	}
	if view.InCheck {
		t.Fatal("a stalemated king is not in check")
	}
}

func TestInsufficientMaterial(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		want bool
	}{
		{"bare kings", "4k3/8/8/8/8/8/8/4K3 w - - 0 1", true},
		{"knight", "4k3/8/8/8/8/8/8/3NK3 w - - 0 1", true},
		{"bishop", "4k3/8/8/8/8/8/8/3BK3 w - - 0 1", true},
		// c1, e3 and f8 are dark squares, f1 and c8 are light ones
		{"bishops on the same colour", "4k3/8/8/8/8/4B3/8/2B1K3 w - - 0 1", true},
		{"one bishop each on the same colour", "4kb2/8/8/8/8/8/8/2B1K3 w - - 0 1", true},
		{"bishops on opposite colours", "4k3/8/8/8/8/8/8/2B1KB2 w - - 0 1", false},
		{"one bishop each on opposite colours", "2b1k3/8/8/8/8/8/8/2B1K3 w - - 0 1", false},
		{"two knights", "4k3/8/8/8/8/8/8/2NNK3 w - - 0 1", false},
		{"bishop and knight", "4k3/8/8/8/8/8/8/2NBK3 w - - 0 1", false},
		{"pawn", "4k3/8/8/8/8/8/P7/4K3 w - - 0 1", false},
		{"rook", "4k3/8/8/8/8/8/8/3RK3 w - - 0 1", false},
		{"queen", "4k3/8/8/8/8/8/8/3QK3 w - - 0 1", false},
	}

	for _, tt := range tests {
		p, err := parseFEN(tt.fen)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.insufficientMaterial(); got != tt.want {
			t.Errorf("%s: insufficientMaterial = %v, want %v", tt.name, got, tt.want)
		}
	}

	// the game ends the moment the last piece that could mate is taken
	g, ids := newTestGameFrom(t, "k7/8/8/8/8/8/r7/K7 w - - 0 1")
	if !play(t, g, ids, "a1a2") {
		t.Fatal("king against king should end the game")
	}
	if view := viewOf(g, ids[0]); view.Reason != ReasonInsufficient || view.Winner != "" {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}
}

func TestThreefoldRepetition(t *testing.T) {
	g, ids := newTestGame()

	// the start position occurs after 0, 4 and 8 plies
	if !play(t, g, ids, "g1f3 g8f6 f3g1 f6g8 g1f3 g8f6 f3g1 f6g8") {
		t.Fatal("the third occurrence of the start position should end the game")
	}

	if view := viewOf(g, ids[0]); view.Reason != ReasonRepetition || view.Winner != "" {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}
}

func TestRepetitionNeedsSameRights(t *testing.T) {
	// moving the king away and back loses the castling right, so the position is not the same
	g, ids := newTestGameFrom(t, "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1")

	for i := 0; i < 2; i++ {
		if finished := play(t, g, ids, "e1e2 e8e7 e2e1 e7e8"); finished {
			t.Fatalf("round %d: the game must not end, the castling rights differ from the start", i)
		}
	}
}

func TestFiftyMoveRule(t *testing.T) {
	g, ids := newTestGameFrom(t, "k7/8/8/8/8/8/8/K6R w - - 99 80")

	if !play(t, g, ids, "h1h2") {
		t.Fatal("the hundredth quiet ply should end the game")
	}
	if view := viewOf(g, ids[0]); view.Reason != ReasonFiftyMoves || view.Winner != "" {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}

	// a capture resets the clock
	g, ids = newTestGameFrom(t, "k7/8/8/8/8/8/7r/K6R w - - 99 80")
	if play(t, g, ids, "h1h2") {
		t.Fatal("capturing on the hundredth ply should not end the game")
	}
	if g.pos.halfmove != 0 {
		t.Fatalf("a capture should reset the clock, it is at %d", g.pos.halfmove)
	}
}

func TestMateBeatsFiftyMoveRule(t *testing.T) {
	g, ids := newTestGameFrom(t, "7k/8/6K1/8/8/8/8/R7 w - - 99 80")

	if !play(t, g, ids, "a1a8") {
		t.Fatal("expected checkmate")
	}
	if view := viewOf(g, ids[0]); view.Reason != ReasonCheckmate || view.Winner != "alice" {
		t.Fatalf("checkmate on the hundredth ply should win, got winner=%q reason=%q", view.Winner, view.Reason)
	}
}

func TestResign(t *testing.T) {
	g, ids := newTestGame()
	play(t, g, ids, "e2e4")

	// the player who is not on the move can resign too
	finished, err := command(g, ids[0], CommandResign)
	if err != nil || !finished {
		t.Fatalf("resigning should finish the game, finished=%v err=%v", finished, err)
	}

	if view := viewOf(g, ids[1]); view.Winner != "bob" || view.Reason != ReasonResignation {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}
}

func TestDrawOffers(t *testing.T) {
	g, ids := newTestGame()

	if _, err := command(g, ids[1], CommandAcceptDraw); err == nil {
		t.Fatal("accepting a draw nobody offered should be rejected")
	}
	if _, err := command(g, ids[1], CommandDeclineDraw); err == nil {
		t.Fatal("declining a draw nobody offered should be rejected")
	}

	if _, err := command(g, ids[0], CommandOfferDraw); err != nil {
		t.Fatal(err)
	}
	if got := viewOf(g, ids[1]).DrawOfferedBy; got != "alice" {
		t.Fatalf("both players should see who offered, got %q", got)
	}
	if _, err := command(g, ids[0], CommandOfferDraw); err == nil {
		t.Fatal("offering twice should be rejected")
	}
	if _, err := command(g, ids[0], CommandAcceptDraw); err == nil {
		t.Fatal("accepting your own offer should be rejected")
	}

	// declined
	if _, err := command(g, ids[1], CommandDeclineDraw); err != nil {
		t.Fatal(err)
	}
	if got := viewOf(g, ids[0]).DrawOfferedBy; got != "" {
		t.Fatalf("the offer should be gone after declining, got %q", got)
	}

	// the offerer moving does not withdraw the offer, the opponent moving does
	command(g, ids[0], CommandOfferDraw)
	play(t, g, ids, "e2e4")
	if got := viewOf(g, ids[1]).DrawOfferedBy; got != "alice" {
		t.Fatalf("the offer should survive the offerer's own move, got %q", got)
	}
	play(t, g, ids, "e7e5")
	if got := viewOf(g, ids[0]).DrawOfferedBy; got != "" {
		t.Fatalf("playing on should turn the offer down, got %q", got)
	}

	// accepted
	command(g, ids[1], CommandOfferDraw)
	finished, err := command(g, ids[0], CommandAcceptDraw)
	if err != nil || !finished {
		t.Fatalf("accepting should finish the game, finished=%v err=%v", finished, err)
	}
	if view := viewOf(g, ids[0]); view.Reason != ReasonAgreement || view.Winner != "" || !view.GameOver {
		t.Fatalf("unexpected result: winner=%q reason=%q", view.Winner, view.Reason)
	}
}

func TestMutualDrawOfferIsAnAgreement(t *testing.T) {
	g, ids := newTestGame()

	command(g, ids[0], CommandOfferDraw)
	finished, err := command(g, ids[1], CommandOfferDraw)
	if err != nil || !finished {
		t.Fatalf("both offering should agree a draw, finished=%v err=%v", finished, err)
	}
}

func TestNothingAfterGameOver(t *testing.T) {
	g, ids := newTestGame()
	play(t, g, ids, "f2f3 e7e5 g2g4 d8h4")

	for _, c := range []gameserver.CommandType{CommandResign, CommandOfferDraw, CommandAcceptDraw, CommandDeclineDraw} {
		if _, err := command(g, ids[0], c); err == nil {
			t.Errorf("%s after the game should be rejected", c)
		}
	}
	if _, err := move(g, ids, "a2a3"); err == nil {
		t.Error("moving after the game should be rejected")
	}
}

func TestViewIsPerPlayer(t *testing.T) {
	g, ids := newTestGame()

	white, black := viewOf(g, ids[0]), viewOf(g, ids[1])

	if white.MyColor != "white" || black.MyColor != "black" {
		t.Fatalf("colours = %q and %q", white.MyColor, black.MyColor)
	}
	if len(white.LegalMoves) != 20 {
		t.Fatalf("white should see 20 legal moves, got %d", len(white.LegalMoves))
	}
	if len(black.LegalMoves) != 0 {
		t.Fatalf("black is not on the move, got %d legal moves", len(black.LegalMoves))
	}
	if white.CurrentTurn != "alice" || !white.Players[0].IsCurrent || white.Players[1].IsCurrent {
		t.Fatalf("turn markers are wrong: %+v", white)
	}
	if white.Board[0][0] != "bR" || white.Board[7][4] != "wK" || white.Board[6][0] != "wP" || white.Board[3][3] != "" {
		t.Fatalf("board is not oriented with the eighth rank first: %v", white.Board)
	}

	if stranger := viewOf(g, "nobody"); stranger.MyColor != "" || len(stranger.LegalMoves) != 0 {
		t.Fatalf("an unknown player gets no colour and no moves: %+v", stranger)
	}
}

func TestLastMoveAndCaptures(t *testing.T) {
	g, ids := newTestGame()

	play(t, g, ids, "e2e4 d7d5 e4d5")

	view := viewOf(g, ids[1])
	if view.LastMove == nil || view.LastMove.From != "e4" || view.LastMove.To != "d5" {
		t.Fatalf("last move = %+v", view.LastMove)
	}
	if got := view.Players[0].Captured; !reflect.DeepEqual(got, []string{"bP"}) {
		t.Fatalf("white captured %v", got)
	}
	if got := view.Players[1].Captured; len(got) != 0 {
		t.Fatalf("black captured %v", got)
	}
}

func TestNotationDisambiguation(t *testing.T) {
	tests := []struct {
		name string
		fen  string
		move string
		want string
	}{
		{"by file", "4k3/8/8/8/8/1N3N2/8/4K3 w - - 0 1", "b3d2", "Nbd2"},
		{"by file, other knight", "4k3/8/8/8/8/1N3N2/8/4K3 w - - 0 1", "f3d2", "Nfd2"},
		{"by rank", "4k3/8/8/R7/8/8/8/R3K3 w - - 0 1", "a5a3", "R5a3"},
		{"by rank, other rook", "4k3/8/8/R7/8/8/8/R3K3 w - - 0 1", "a1a3", "R1a3"},
		{"not needed when the other piece cannot move there", "4k3/8/8/8/8/1N3N2/8/4K3 w - - 0 1", "b3a5", "Na5"},
		{"a pinned piece does not count", "4r2k/8/8/8/8/5N2/4N3/4K3 w - - 0 1", "f3d4", "Nd4"},
		{"capture", "4k3/8/8/3p4/8/1N6/8/4K3 w - - 0 1", "b3d4", "Nd4"},
		{"pawn capture", "4k3/8/8/3p4/4P3/8/8/4K3 w - - 0 1", "e4d5", "exd5"},
		{"check", "4k3/8/8/8/8/8/8/R3K3 w - - 0 1", "a1a8", "Ra8+"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, ids := newTestGameFrom(t, tt.fen)
			if _, err := move(g, ids, tt.move); err != nil {
				t.Fatal(err)
			}
			if got := g.history[0]; got != tt.want {
				t.Fatalf("notation = %q, want %q", got, tt.want)
			}
		})
	}
}

func containsMove(moves []MoveView, from, to string) bool {
	for _, m := range moves {
		if m.From == from && m.To == to {
			return true
		}
	}
	return false
}
