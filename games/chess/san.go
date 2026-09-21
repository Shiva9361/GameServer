package chess

import "strings"

// notation is the standard algebraic notation of a legal move in the position, without the check or mate suffix.
// legal are all the legal moves in the position, they are needed to tell apart pieces that can go to the same square
func (p *Position) notation(m Move, legal []Move) string {
	piece := p.board[m.From]

	if piece.Type() == King {
		switch fileOf(m.To) - fileOf(m.From) {
		case 2:
			return "O-O"
		case -2:
			return "O-O-O"
		}
	}

	// an en passant capture is a diagonal pawn move to an empty square
	capture := p.board[m.To] != Empty || (piece.Type() == Pawn && fileOf(m.From) != fileOf(m.To))

	var sb strings.Builder

	if piece.Type() == Pawn {
		if capture {
			sb.WriteByte(byte('a' + fileOf(m.From)))
		}
	} else {
		sb.WriteByte(pieceLetters[piece.Type()-1])
		sb.WriteString(p.disambiguation(m, legal))
	}

	if capture {
		sb.WriteByte('x')
	}

	sb.WriteString(squareName(m.To))

	if m.Promotion != None {
		sb.WriteByte('=')
		sb.WriteByte(pieceLetters[m.Promotion-1])
	}

	return sb.String()
}

// disambiguation is the file, the rank or both of the origin when another piece of the same kind could also make the move
func (p *Position) disambiguation(m Move, legal []Move) string {
	kind := p.board[m.From].Type()

	ambiguous, sameFile, sameRank := false, false, false

	for _, other := range legal {
		if other.From == m.From || other.To != m.To || p.board[other.From].Type() != kind {
			continue
		}

		ambiguous = true
		if fileOf(other.From) == fileOf(m.From) {
			sameFile = true
		}
		if rankOf(other.From) == rankOf(m.From) {
			sameRank = true
		}
	}

	switch {
	case !ambiguous:
		return ""
	case !sameFile:
		return string(rune('a' + fileOf(m.From)))
	case !sameRank:
		return string(rune('1' + rankOf(m.From)))
	default:
		return squareName(m.From)
	}
}
