package chess

// insufficientMaterial is true when neither side can ever deliver checkmate: bare kings, a king and a single minor
// piece against a bare king, or only bishops that all stand on the same colour of square
func (p *Position) insufficientMaterial() bool {
	knights, lightBishops, darkBishops := 0, 0, 0

	for sq, piece := range p.board {
		switch piece.Type() {
		case Pawn, Rook, Queen:
			return false
		case Knight:
			knights++
		case Bishop:
			if (fileOf(sq)+rankOf(sq))%2 == 0 {
				darkBishops++
			} else {
				lightBishops++
			}
		}
	}

	if knights+lightBishops+darkBishops <= 1 {
		return true
	}

	return knights == 0 && (lightBishops == 0 || darkBishops == 0)
}
