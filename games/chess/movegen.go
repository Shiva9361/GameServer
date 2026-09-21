package chess

var (
	knightOffsets = [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	kingOffsets   = [8][2]int{{1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}, {0, -1}, {1, -1}}
	bishopDirs    = [4][2]int{{1, 1}, {-1, 1}, {-1, -1}, {1, -1}}
	rookDirs      = [4][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
)

// castleMask holds the rights that stay after a piece moves from or to a square
var castleMask = func() [64]uint8 {
	var mask [64]uint8
	for i := range mask {
		mask[i] = 0xF
	}
	mask[0] &^= CastleWhiteQueen
	mask[4] &^= CastleWhiteKing | CastleWhiteQueen
	mask[7] &^= CastleWhiteKing
	mask[56] &^= CastleBlackQueen
	mask[60] &^= CastleBlackKing | CastleBlackQueen
	mask[63] &^= CastleBlackKing
	return mask
}()

func onBoard(file, rank int) bool {
	return file >= 0 && file < 8 && rank >= 0 && rank < 8
}

// attacked says whether a piece of colour by attacks the square
func (p *Position) attacked(sq int, by Color) bool {
	f, r := fileOf(sq), rankOf(sq)

	// a pawn attacks the two squares diagonally in front of it, so it stands one rank behind the target
	behind := r - 1
	if by == Black {
		behind = r + 1
	}
	for _, df := range [2]int{-1, 1} {
		if onBoard(f+df, behind) && p.board[square(f+df, behind)] == makePiece(by, Pawn) {
			return true
		}
	}

	for _, o := range knightOffsets {
		if onBoard(f+o[0], r+o[1]) && p.board[square(f+o[0], r+o[1])] == makePiece(by, Knight) {
			return true
		}
	}

	for _, o := range kingOffsets {
		if onBoard(f+o[0], r+o[1]) && p.board[square(f+o[0], r+o[1])] == makePiece(by, King) {
			return true
		}
	}

	if p.slidingAttack(f, r, by, bishopDirs[:], Bishop) || p.slidingAttack(f, r, by, rookDirs[:], Rook) {
		return true
	}

	return false
}

// slidingAttack walks out from the square and looks for the first piece, a queen attacks along both kinds of lines
func (p *Position) slidingAttack(f, r int, by Color, dirs [][2]int, kind PieceType) bool {
	for _, d := range dirs {
		cf, cr := f+d[0], r+d[1]
		for onBoard(cf, cr) {
			piece := p.board[square(cf, cr)]
			if piece != Empty {
				if piece.Color() == by && (piece.Type() == kind || piece.Type() == Queen) {
					return true
				}
				break
			}
			cf, cr = cf+d[0], cr+d[1]
		}
	}
	return false
}

func (p *Position) kingSquare(c Color) int {
	king := makePiece(c, King)
	for sq, piece := range p.board {
		if piece == king {
			return sq
		}
	}
	return -1
}

// inCheck says whether the side to move is in check
func (p *Position) inCheck() bool {
	king := p.kingSquare(p.turn)
	return king >= 0 && p.attacked(king, p.turn.opposite())
}

func (p *Position) pseudoMoves() []Move {
	moves := make([]Move, 0, 48)

	for sq, piece := range p.board {
		if piece == Empty || piece.Color() != p.turn {
			continue
		}

		switch piece.Type() {
		case Pawn:
			moves = p.pawnMoves(sq, moves)
		case Knight:
			moves = p.stepMoves(sq, knightOffsets[:], moves)
		case Bishop:
			moves = p.slideMoves(sq, bishopDirs[:], moves)
		case Rook:
			moves = p.slideMoves(sq, rookDirs[:], moves)
		case Queen:
			moves = p.slideMoves(sq, bishopDirs[:], moves)
			moves = p.slideMoves(sq, rookDirs[:], moves)
		case King:
			moves = p.stepMoves(sq, kingOffsets[:], moves)
			moves = p.castlingMoves(sq, moves)
		}
	}

	return moves
}

func (p *Position) stepMoves(sq int, offsets [][2]int, moves []Move) []Move {
	f, r := fileOf(sq), rankOf(sq)

	for _, o := range offsets {
		nf, nr := f+o[0], r+o[1]
		if !onBoard(nf, nr) {
			continue
		}

		target := p.board[square(nf, nr)]
		if target == Empty || target.Color() != p.turn {
			moves = append(moves, Move{From: sq, To: square(nf, nr)})
		}
	}

	return moves
}

func (p *Position) slideMoves(sq int, dirs [][2]int, moves []Move) []Move {
	f, r := fileOf(sq), rankOf(sq)

	for _, d := range dirs {
		nf, nr := f+d[0], r+d[1]
		for onBoard(nf, nr) {
			target := p.board[square(nf, nr)]
			if target == Empty {
				moves = append(moves, Move{From: sq, To: square(nf, nr)})
			} else {
				if target.Color() != p.turn {
					moves = append(moves, Move{From: sq, To: square(nf, nr)})
				}
				break
			}
			nf, nr = nf+d[0], nr+d[1]
		}
	}

	return moves
}

var promotions = [4]PieceType{Queen, Rook, Bishop, Knight}

func (p *Position) pawnMoves(sq int, moves []Move) []Move {
	f, r := fileOf(sq), rankOf(sq)

	dir, startRank, lastRank := 1, 1, 7
	if p.turn == Black {
		dir, startRank, lastRank = -1, 6, 0
	}

	add := func(to int) {
		if rankOf(to) == lastRank {
			for _, kind := range promotions {
				moves = append(moves, Move{From: sq, To: to, Promotion: kind})
			}
			return
		}
		moves = append(moves, Move{From: sq, To: to})
	}

	nr := r + dir
	if !onBoard(f, nr) {
		return moves
	}

	if p.board[square(f, nr)] == Empty {
		add(square(f, nr))

		if r == startRank && p.board[square(f, r+2*dir)] == Empty {
			moves = append(moves, Move{From: sq, To: square(f, r+2*dir)})
		}
	}

	for _, df := range [2]int{-1, 1} {
		nf := f + df
		if !onBoard(nf, nr) {
			continue
		}

		target := square(nf, nr)
		occupant := p.board[target]

		if occupant != Empty && occupant.Color() != p.turn {
			add(target)
		} else if occupant == Empty && target == p.ep {
			moves = append(moves, Move{From: sq, To: target})
		}
	}

	return moves
}

// castlingMoves adds the king's two square moves. The king may not castle out of, through or into check,
// the rook is known to be at home because the right is lost as soon as it or the king moves
func (p *Position) castlingMoves(sq int, moves []Move) []Move {
	enemy := p.turn.opposite()

	kingSide, queenSide, home := CastleWhiteKing, CastleWhiteQueen, 4
	if p.turn == Black {
		kingSide, queenSide, home = CastleBlackKing, CastleBlackQueen, 60
	}

	if sq != home || p.attacked(home, enemy) {
		return moves
	}

	if p.castling&kingSide != 0 &&
		p.board[home+1] == Empty && p.board[home+2] == Empty &&
		p.board[home+3] == makePiece(p.turn, Rook) &&
		!p.attacked(home+1, enemy) && !p.attacked(home+2, enemy) {
		moves = append(moves, Move{From: home, To: home + 2})
	}

	if p.castling&queenSide != 0 &&
		p.board[home-1] == Empty && p.board[home-2] == Empty && p.board[home-3] == Empty &&
		p.board[home-4] == makePiece(p.turn, Rook) &&
		!p.attacked(home-1, enemy) && !p.attacked(home-2, enemy) {
		moves = append(moves, Move{From: home, To: home - 2})
	}

	return moves
}

// legalMoves are the pseudo legal moves that do not leave the mover's own king attacked
func (p *Position) legalMoves() []Move {
	moves := p.pseudoMoves()

	legal := moves[:0]
	for _, m := range moves {
		next := p.apply(m)

		king := next.kingSquare(p.turn)
		if king >= 0 && next.attacked(king, p.turn.opposite()) {
			continue
		}

		legal = append(legal, m)
	}

	return legal
}

// apply plays a move that is known to be pseudo legal and returns the resulting position
func (p Position) apply(m Move) Position {
	piece := p.board[m.From]
	captured := p.board[m.To]
	us := p.turn

	next := p
	next.ep = -1
	next.halfmove++

	if piece.Type() == Pawn || captured != Empty {
		next.halfmove = 0
	}

	// en passant takes the pawn that is beside the mover, not the one on the target square
	if piece.Type() == Pawn && captured == Empty && fileOf(m.From) != fileOf(m.To) {
		next.board[square(fileOf(m.To), rankOf(m.From))] = Empty
	}

	next.board[m.From] = Empty
	next.board[m.To] = piece

	if m.Promotion != None {
		next.board[m.To] = makePiece(us, m.Promotion)
	}

	if piece.Type() == Pawn && (m.To-m.From == 16 || m.From-m.To == 16) {
		next.ep = (m.From + m.To) / 2
	}

	// castling also moves the rook
	if piece.Type() == King && fileOf(m.To)-fileOf(m.From) == 2 {
		next.board[m.To-1] = next.board[m.To+1]
		next.board[m.To+1] = Empty
	} else if piece.Type() == King && fileOf(m.From)-fileOf(m.To) == 2 {
		next.board[m.To+1] = next.board[m.To-2]
		next.board[m.To-2] = Empty
	}

	next.castling &= castleMask[m.From] & castleMask[m.To]

	if us == Black {
		next.fullmove++
	}
	next.turn = us.opposite()

	return next
}
