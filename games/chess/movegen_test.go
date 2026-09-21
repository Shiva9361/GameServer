package chess

import "testing"

func perft(p Position, depth int) int {
	if depth == 0 {
		return 1
	}

	moves := p.legalMoves()
	if depth == 1 {
		return len(moves)
	}

	nodes := 0
	for _, m := range moves {
		nodes += perft(p.apply(m), depth-1)
	}
	return nodes
}

// The node counts are the published perft results, see https://www.chessprogramming.org/Perft_Results
func TestPerft(t *testing.T) {
	tests := []struct {
		name  string
		fen   string
		nodes []int // nodes at depth 1, 2, 3...
	}{
		{"start position", startFEN, []int{20, 400, 8902, 197281}},
		{"kiwipete", "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1", []int{48, 2039, 97862}},
		{"endgame with en passant pins", "8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1", []int{14, 191, 2812, 43238}},
		{"promotions and castling", "r3k2r/Pppp1ppp/1b3nbN/nP6/BBP1P3/q4N2/Pp1P2PP/R2Q1RK1 w kq - 0 1", []int{6, 264, 9467}},
		{"discovered checks", "rnbq1k1r/pp1Pbppp/2p5/8/2B5/8/PPP1NnPP/RNBQK2R w KQ - 1 8", []int{44, 1486, 62379}},
		{"middlegame", "r4rk1/1pp1qppp/p1np1n2/2b1p1B1/2B1P1b1/P1NP1N2/1PP1QPPP/R4RK1 w - - 0 10", []int{46, 2079, 89890}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parseFEN(tt.fen)
			if err != nil {
				t.Fatal(err)
			}

			for i, want := range tt.nodes {
				if got := perft(p, i+1); got != want {
					t.Errorf("depth %d: got %d nodes, want %d", i+1, got, want)
				}
			}
		})
	}
}

func TestFENRoundTrip(t *testing.T) {
	p, err := parseFEN("r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1")
	if err != nil {
		t.Fatal(err)
	}

	want := "r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R"
	if got := p.placement(); got != want {
		t.Errorf("placement = %q, want %q", got, want)
	}
	if got := p.key(); got != want+" w KQkq -" {
		t.Errorf("key = %q", got)
	}

	for _, bad := range []string{"", "8/8/8 w - -", "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR x KQkq -", "9/8/8/8/8/8/8/8 w - -"} {
		if _, err := parseFEN(bad); err == nil {
			t.Errorf("parseFEN(%q) should fail", bad)
		}
	}
}

func TestSquareNames(t *testing.T) {
	for _, tt := range []struct {
		name string
		sq   int
	}{{"a1", 0}, {"h1", 7}, {"e2", 12}, {"a8", 56}, {"h8", 63}} {
		if got, ok := parseSquare(tt.name); !ok || got != tt.sq {
			t.Errorf("parseSquare(%q) = %d, %v", tt.name, got, ok)
		}
		if got := squareName(tt.sq); got != tt.name {
			t.Errorf("squareName(%d) = %q", tt.sq, got)
		}
	}

	for _, bad := range []string{"", "e", "e9", "i1", "e22", "E2"} {
		if _, ok := parseSquare(bad); ok {
			t.Errorf("parseSquare(%q) should fail", bad)
		}
	}
}
