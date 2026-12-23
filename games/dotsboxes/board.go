package dotsboxes

const Size = 5 // boxes per side

// Board holds seat + 1 for everything that is taken, 0 is free
type Board struct {
	Horizontal [Size + 1][Size]int `json:"horizontal"`
	Vertical   [Size][Size + 1]int `json:"vertical"`
	Boxes      [Size][Size]int     `json:"boxes"`
}

type Line struct {
	Vertical bool `json:"vertical"`
	Row      int  `json:"row"`
	Col      int  `json:"col"`
}

// line returns the place of a line on the board, nil when there is no such line
func (b *Board) line(l Line) *int {
	if l.Row < 0 || l.Col < 0 {
		return nil
	}
	if l.Vertical {
		if l.Row >= Size || l.Col > Size {
			return nil
		}
		return &b.Vertical[l.Row][l.Col]
	}
	if l.Row > Size || l.Col >= Size {
		return nil
	}
	return &b.Horizontal[l.Row][l.Col]
}

// claim gives every closed box that has no owner to the seat and returns how many there were
func (b *Board) claim(seat int) int {
	claimed := 0
	for row := 0; row < Size; row++ {
		for col := 0; col < Size; col++ {
			if b.Boxes[row][col] == 0 &&
				b.Horizontal[row][col] != 0 && b.Horizontal[row+1][col] != 0 &&
				b.Vertical[row][col] != 0 && b.Vertical[row][col+1] != 0 {
				b.Boxes[row][col] = seat + 1
				claimed++
			}
		}
	}
	return claimed
}

func (b *Board) score(seat int) int {
	n := 0
	for row := range b.Boxes {
		for _, owner := range b.Boxes[row] {
			if owner == seat+1 {
				n++
			}
		}
	}
	return n
}

func (b *Board) full() bool {
	return b.score(-1) == 0 // boxes that belong to nobody
}
