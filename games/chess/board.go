package chess

import (
	"fmt"
	"strconv"
	"strings"
)

type Color int8

const (
	White Color = iota
	Black
)

func (c Color) opposite() Color {
	return 1 - c
}

func (c Color) String() string {
	if c == White {
		return "white"
	}
	return "black"
}

type PieceType int8

const (
	None PieceType = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

// Piece is the colour in bit 3 and the piece type in the low bits, the zero value is an empty square
type Piece uint8

const Empty Piece = 0

func makePiece(c Color, t PieceType) Piece {
	return Piece(uint8(c)<<3 | uint8(t))
}

func (p Piece) Type() PieceType {
	return PieceType(p & 7)
}

func (p Piece) Color() Color {
	return Color(p >> 3)
}

const pieceLetters = "PNBRQK"

// String is the two letter name used in the view, like wP or bK
func (p Piece) String() string {
	if p == Empty {
		return ""
	}
	colour := "w"
	if p.Color() == Black {
		colour = "b"
	}
	return colour + string(pieceLetters[p.Type()-1])
}

// castling rights
const (
	CastleWhiteKing uint8 = 1 << iota
	CastleWhiteQueen
	CastleBlackKing
	CastleBlackQueen
)

// Squares are numbered from a1 = 0 to h1 = 7, a2 = 8 and on to h8 = 63
func square(file, rank int) int {
	return rank*8 + file
}

func fileOf(sq int) int {
	return sq & 7
}

func rankOf(sq int) int {
	return sq >> 3
}

func squareName(sq int) string {
	return string(rune('a'+fileOf(sq))) + string(rune('1'+rankOf(sq)))
}

func parseSquare(name string) (int, bool) {
	if len(name) != 2 || name[0] < 'a' || name[0] > 'h' || name[1] < '1' || name[1] > '8' {
		return 0, false
	}
	return square(int(name[0]-'a'), int(name[1]-'1')), true
}

type Position struct {
	board    [64]Piece
	turn     Color
	castling uint8
	ep       int // square behind a pawn that just moved two squares, -1 when there is none
	halfmove int // plies since the last capture or pawn move
	fullmove int
}

type Move struct {
	From      int
	To        int
	Promotion PieceType
}

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func startPosition() Position {
	p, err := parseFEN(startFEN)
	if err != nil {
		panic(err)
	}
	return p
}

func parseFEN(fen string) (Position, error) {
	fields := strings.Fields(fen)
	if len(fields) < 4 {
		return Position{}, fmt.Errorf("fen needs at least 4 fields: %q", fen)
	}

	p := Position{ep: -1, fullmove: 1}

	rows := strings.Split(fields[0], "/")
	if len(rows) != 8 {
		return Position{}, fmt.Errorf("fen needs 8 ranks: %q", fields[0])
	}

	for i, row := range rows {
		rank := 7 - i
		file := 0
		for _, ch := range row {
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
				continue
			}

			colour := White
			if ch >= 'a' && ch <= 'z' {
				colour = Black
				ch -= 'a' - 'A'
			}

			kind := strings.IndexRune(pieceLetters, ch)
			if kind < 0 || file > 7 {
				return Position{}, fmt.Errorf("bad fen rank %q", row)
			}

			p.board[square(file, rank)] = makePiece(colour, PieceType(kind+1))
			file++
		}
		if file != 8 {
			return Position{}, fmt.Errorf("fen rank %q does not have 8 files", row)
		}
	}

	switch fields[1] {
	case "w":
		p.turn = White
	case "b":
		p.turn = Black
	default:
		return Position{}, fmt.Errorf("bad side to move %q", fields[1])
	}

	for _, ch := range fields[2] {
		switch ch {
		case 'K':
			p.castling |= CastleWhiteKing
		case 'Q':
			p.castling |= CastleWhiteQueen
		case 'k':
			p.castling |= CastleBlackKing
		case 'q':
			p.castling |= CastleBlackQueen
		case '-':
		default:
			return Position{}, fmt.Errorf("bad castling rights %q", fields[2])
		}
	}

	if fields[3] != "-" {
		sq, ok := parseSquare(fields[3])
		if !ok {
			return Position{}, fmt.Errorf("bad en passant square %q", fields[3])
		}
		p.ep = sq
	}

	if len(fields) > 4 {
		n, err := strconv.Atoi(fields[4])
		if err != nil {
			return Position{}, fmt.Errorf("bad halfmove clock %q", fields[4])
		}
		p.halfmove = n
	}

	if len(fields) > 5 {
		n, err := strconv.Atoi(fields[5])
		if err != nil {
			return Position{}, fmt.Errorf("bad move number %q", fields[5])
		}
		p.fullmove = n
	}

	return p, nil
}

func (p *Position) placement() string {
	var sb strings.Builder

	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			piece := p.board[square(file, rank)]
			if piece == Empty {
				empty++
				continue
			}
			if empty > 0 {
				sb.WriteByte(byte('0' + empty))
				empty = 0
			}
			letter := pieceLetters[piece.Type()-1]
			if piece.Color() == Black {
				letter += 'a' - 'A'
			}
			sb.WriteByte(letter)
		}
		if empty > 0 {
			sb.WriteByte(byte('0' + empty))
		}
		if rank > 0 {
			sb.WriteByte('/')
		}
	}

	return sb.String()
}

// key identifies a position for the repetition rule: pieces, side to move, castling rights and en passant,
// the latter only when a capture is actually possible
func (p *Position) key() string {
	castling := ""
	for i, letter := range "KQkq" {
		if p.castling&(1<<i) != 0 {
			castling += string(letter)
		}
	}
	if castling == "" {
		castling = "-"
	}

	ep := "-"
	if p.ep >= 0 && p.epCapturePossible() {
		ep = squareName(p.ep)
	}

	return fmt.Sprintf("%s %s %s %s", p.placement(), p.turn.String()[:1], castling, ep)
}

// epCapturePossible says whether a pawn of the side to move stands next to the pawn that moved two squares
func (p *Position) epCapturePossible() bool {
	pawn := makePiece(p.turn, Pawn)

	// the capturing pawn is one rank behind the en passant square as seen from the side that moves
	rank := rankOf(p.ep) - 1
	if p.turn == Black {
		rank = rankOf(p.ep) + 1
	}

	for _, df := range [2]int{-1, 1} {
		f := fileOf(p.ep) + df
		if f >= 0 && f < 8 && rank >= 0 && rank < 8 && p.board[square(f, rank)] == pawn {
			return true
		}
	}
	return false
}
