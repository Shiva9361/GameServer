package ludo

const (
	MainTrackLength = 52
	GoalTrackLength = 6
	PiecesPerPlayer = 4
)

const FinishProgress = MainTrackLength + GoalTrackLength - 2 // progress starts at 0 for home square so 56 is the goal not 57

var StartSquare = map[int]int{
	0: 0,  // R
	1: 13, // G
	2: 26, // Y
	3: 39, // B
}

var SafeSquares = map[int]bool{
	0:  true,
	8:  true,
	13: true,
	21: true,
	26: true,
	34: true,
	39: true,
	47: true,
}

func boardSquare(playerIndex int, progress int) int {
	if progress >= (MainTrackLength - 1) {
		return -1 // Goal track, not on main board
	}
	return (StartSquare[playerIndex] + progress) % MainTrackLength
}
