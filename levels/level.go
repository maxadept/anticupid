package levels

import (
	"anticupid/entities"
	"fmt"
)

const (
	TerrainEmpty = 0 // now CellGrass
	TerrainRoad  = 1 // CellNormalRoad
)

// isRoadLayoutCell checks if a layout int value represents any road cell type.
func isRoadLayoutCell(v int) bool {
	return v >= TerrainRoad && v <= 5
}

// PreplacedTower defines a tower placed before the game starts.
type PreplacedTower struct {
	SlotIndex int
	TowerType entities.TowerType
}

// LevelDef defines a level configuration
type LevelDef struct {
	Number        int
	Name          string
	StartMoney    int
	RoadLayout    [16][9]int
	Waves         []WaveDef
	AvailableTowers []entities.TowerType
	PreplacedTowers []PreplacedTower
}

// WaveDef defines a single wave within a level
type WaveDef struct {
	Batches []SpawnBatch
}

// SpawnBatch defines a batch of enemies to spawn
type SpawnBatch struct {
	MenCount    int
	WomenCount  int
	PauseAfter  float64 // seconds after this batch
	EnemyType   entities.EnemyType
}

// ValidateRoadLayout checks that the road layout is valid:
// - col 0 and col 15 must have at least one road cell
// - BFS connectivity from col 0 to col 15
func ValidateRoadLayout(layout [16][9]int) error {
	hasStart := false
	for row := 0; row < 9; row++ {
		if isRoadLayoutCell(layout[0][row]) {
			hasStart = true
			break
		}
	}
	if !hasStart {
		return fmt.Errorf("col 0 must have at least one road cell")
	}

	hasEnd := false
	for row := 0; row < 9; row++ {
		if isRoadLayoutCell(layout[15][row]) {
			hasEnd = true
			break
		}
	}
	if !hasEnd {
		return fmt.Errorf("col 15 must have at least one road cell")
	}

	// BFS connectivity from any col-0 road cell to any col-15 road cell
	visited := make(map[[2]int]bool)
	queue := make([][2]int, 0, 16*9)

	for row := 0; row < 9; row++ {
		if isRoadLayoutCell(layout[0][row]) {
			key := [2]int{0, row}
			visited[key] = true
			queue = append(queue, key)
		}
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, d := range dirs {
			nc, nr := cur[0]+d[0], cur[1]+d[1]
			if nc < 0 || nc >= 16 || nr < 0 || nr >= 9 {
				continue
			}
			if !isRoadLayoutCell(layout[nc][nr]) {
				continue
			}
			key := [2]int{nc, nr}
			if visited[key] {
				continue
			}
			visited[key] = true
			queue = append(queue, key)
		}
	}

	for row := 0; row < 9; row++ {
		if isRoadLayoutCell(layout[15][row]) && visited[[2]int{15, row}] {
			return nil
		}
	}

	return fmt.Errorf("no 4-directional path from col 0 to col 15 in road layout")
}

// LayoutToGridCells extracts road cells in path order.
// Uses BFS for properly 4-connected layouts.
// Falls back to column-order sequential extraction for disconnected layouts
// (e.g. old broken levels with diagonal-only transitions).
func LayoutToGridCells(layout [16][9]int) [][2]int {
	// BFS from col 0 to col 15
	type bfsNode struct {
		col, row int
		prev     *bfsNode
	}

	visited := make(map[[2]int]bool)
	queue := make([]*bfsNode, 0, 16*9)
	var found *bfsNode

	for row := 0; row < 9; row++ {
		if isRoadLayoutCell(layout[0][row]) {
			key := [2]int{0, row}
			visited[key] = true
			queue = append(queue, &bfsNode{col: 0, row: row})
		}
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.col == 15 {
			found = cur
			break
		}

		for _, d := range dirs {
			nc, nr := cur.col+d[0], cur.row+d[1]
			if nc < 0 || nc >= 16 || nr < 0 || nr >= 9 {
				continue
			}
			if !isRoadLayoutCell(layout[nc][nr]) {
				continue
			}
			key := [2]int{nc, nr}
			if visited[key] {
				continue
			}
			visited[key] = true
			queue = append(queue, &bfsNode{col: nc, row: nr, prev: cur})
		}
	}

	if found != nil {
		// BFS found a path — reconstruct in order
		pathLen := 0
		for n := found; n != nil; n = n.prev {
			pathLen++
		}
		path := make([][2]int, pathLen)
		for n := found; n != nil; n = n.prev {
			pathLen--
			path[pathLen] = [2]int{n.col, n.row}
		}
		return path
	}

	// Fallback: column-order sequential extraction.
	// Picks the first road cell in each column (top to bottom).
	cells := make([][2]int, 0, 16)
	for col := 0; col < 16; col++ {
		for row := 0; row < 9; row++ {
			if isRoadLayoutCell(layout[col][row]) {
				cells = append(cells, [2]int{col, row})
				break
			}
		}
	}
	return cells
}

// row creates a column terrain mask with the given rows set to TerrainRoad.
// Helper for compact level definitions in presets.go
func row(rows ...int) [9]int {
	var c [9]int
	for _, r := range rows {
		c[r] = TerrainRoad
	}
	return c
}

// TotalPossibleCouples returns the maximum possible couples for a level
func TotalPossibleCouples(level *LevelDef) int {
	totalM, totalF := 0, 0
	for _, wave := range level.Waves {
		for _, batch := range wave.Batches {
			totalM += batch.MenCount
			totalF += batch.WomenCount
		}
	}
	if totalM < totalF {
		return totalM
	}
	return totalF
}

// StarRating calculates stars (1-3) based on hearts and max possible couples
func StarRating(hearts int, maxCouples int) int {
	if maxCouples == 0 {
		return 3
	}
	percent := float64(hearts) / float64(maxCouples) * 100
	switch {
	case percent <= 20:
		return 3
	case percent <= 50:
		return 2
	case percent <= 80:
		return 1
	default:
		return 0
	}
}
