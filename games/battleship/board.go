package battleship

import "errors"

const Size = 10

// FleetSizes are the ships of each player, a fleet is always sent in this order
var FleetSizes = []int{5, 4, 3, 3, 2}

type Ship struct {
	Row      int  `json:"row"`
	Col      int  `json:"col"`
	Vertical bool `json:"vertical"`
	Size     int  `json:"size"`
}

type Square struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

func inside(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func (s Ship) squares() []Square {
	squares := make([]Square, s.Size)
	for i := range squares {
		squares[i] = Square{s.Row, s.Col}
		if s.Vertical {
			squares[i].Row += i
		} else {
			squares[i].Col += i
		}
	}
	return squares
}

// Sea is the side of one player
type Sea struct {
	ships  []Ship           // empty until the fleet is placed
	shipAt [Size][Size]int  // index in ships + 1, 0 is water
	shots  [Size][Size]bool // fired by the opponent
	hits   []int            // per ship
}

// place checks the whole fleet before changing anything. Ships may touch but not overlap
func (s *Sea) place(fleet []Ship) error {
	if len(fleet) != len(FleetSizes) {
		return errors.New("place all five ships")
	}

	var shipAt [Size][Size]int
	ships := make([]Ship, len(fleet))
	for i, ship := range fleet {
		ship.Size = FleetSizes[i] // the size is not up to the client
		// checked first so that absurd numbers cannot overflow below
		if !inside(ship.Row, ship.Col) {
			return errors.New("a ship is outside the grid")
		}
		for _, at := range ship.squares() {
			if !inside(at.Row, at.Col) {
				return errors.New("a ship is outside the grid")
			}
			if shipAt[at.Row][at.Col] != 0 {
				return errors.New("ships cannot overlap")
			}
			shipAt[at.Row][at.Col] = i + 1
		}
		ships[i] = ship
	}

	s.ships, s.shipAt, s.hits = ships, shipAt, make([]int, len(ships))
	return nil
}

func (s *Sea) sunk(ship int) bool {
	return s.hits[ship] == s.ships[ship].Size
}

func (s *Sea) allSunk() bool {
	for i := range s.ships {
		if !s.sunk(i) {
			return false
		}
	}
	return len(s.ships) > 0
}
