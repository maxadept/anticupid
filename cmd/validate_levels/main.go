package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const (
	GridCols = 16
	GridRows = 9
)

const (
	CellGrass     = 0
	CellNormalRoad = 1
	CellPinkRoad  = 2
	CellClubRoad  = 3
	CellRageRoad  = 4
	CellSadRoad   = 5
	CellHill      = 6
	CellSwamp     = 7
	CellQuicksand = 8
	CellObstacle  = 9
	CellWater     = 10
)

type LevelData struct {
	Number          int      `json:"number"`
	Name            string   `json:"name"`
	StartMoney      int      `json:"startMoney"`
	AvailableTowers []string `json:"availableTowers"`
	Terrain         [][]int  `json:"terrain"`
	Waves           []WaveData `json:"waves"`
}

type WaveData struct {
	Batches []BatchData `json:"batches"`
}

type BatchData struct {
	Men        int     `json:"men"`
	Women      int     `json:"women"`
	PauseAfter float64 `json:"pauseAfter"`
	EnemyType  string  `json:"enemyType"`
}

func isRoadCell(v int) bool {
	return v >= CellNormalRoad && v <= CellSadRoad
}

func main() {
	files := []string{
		"data/levels/level_01_first_date.json",
		"data/levels/level_02_opposites_attract.json",
		"data/levels/level_03_speed_dating.json",
	}

	allOK := true
	for _, f := range files {
		fmt.Printf("\n========================================\n")
		fmt.Printf("  Validating: %s\n", f)
		fmt.Printf("========================================\n")
		if !validate(f) {
			allOK = false
		}
	}

	if allOK {
		fmt.Printf("\n✓ ALL LEVELS VALID\n")
		os.Exit(0)
	} else {
		fmt.Printf("\n✗ SOME LEVELS HAVE ISSUES\n")
		os.Exit(1)
	}
}

func validate(filePath string) bool {
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("ERROR reading file: %v\n", err)
		return false
	}

	var level LevelData
	if err := json.Unmarshal(data, &level); err != nil {
		fmt.Printf("ERROR parsing JSON: %v\n", err)
		return false
	}

	if len(level.Terrain) != GridCols {
		fmt.Printf("ERROR: terrain has %d columns, expected %d\n", len(level.Terrain), GridCols)
		return false
	}
	for i, col := range level.Terrain {
		if len(col) != GridRows {
			fmt.Printf("ERROR: terrain col %d has %d rows, expected %d\n", i, len(col), GridRows)
			return false
		}
	}

	var layout [GridCols][GridRows]int
	for col := 0; col < GridCols; col++ {
		for row := 0; row < GridRows; row++ {
			layout[col][row] = level.Terrain[col][row]
		}
	}

	fmt.Printf("\nLevel %d: %s\n", level.Number, level.Name)
	fmt.Printf("Start money: $%d\n", level.StartMoney)
	fmt.Printf("Towers: %s\n", strings.Join(level.AvailableTowers, ", "))

	oks := 0
	fails := 0

	if checkCol0Col15(layout) {
		oks++
	} else {
		fails++
	}

	path := bfsPath(layout)
	if path == nil {
		fmt.Println("FAIL: BFS - no path from col 0 to col 15")
		fails++
	} else {
		fmt.Printf("PASS: BFS - path found (%d cells)\n", len(path))
		oks++

		if check2N(layout, path) {
			oks++
		} else {
			fails++
		}

		if checkSpecialTerrain(layout, path) {
			oks++
		} else {
			fails++
		}

		printPath(path)
		printBalance(level, len(path))
	}

	checkWaves(level)

	fmt.Printf("\nResult: %d passed, %d failed\n", oks, fails)
	return fails == 0
}

func checkCol0Col15(layout [GridCols][GridRows]int) bool {
	hasStart := false
	for row := 0; row < GridRows; row++ {
		if isRoadCell(layout[0][row]) {
			hasStart = true
			break
		}
	}
	if !hasStart {
		fmt.Println("FAIL: col 0 has no road cells")
		return false
	}

	hasEnd := false
	for row := 0; row < GridRows; row++ {
		if isRoadCell(layout[GridCols-1][row]) {
			hasEnd = true
			break
		}
	}
	if !hasEnd {
		fmt.Println("FAIL: col 15 has no road cells")
		return false
	}
	fmt.Println("PASS: col 0 and col 15 have road cells")
	return true
}

func bfsPath(layout [GridCols][GridRows]int) [][2]int {
	type node struct {
		col, row int
		prev     *node
	}

	visited := make(map[[2]int]bool)
	queue := make([]*node, 0)

	for row := 0; row < GridRows; row++ {
		if isRoadCell(layout[0][row]) {
			n := &node{col: 0, row: row}
			visited[[2]int{0, row}] = true
			queue = append(queue, n)
		}
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	var found *node

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.col == GridCols-1 {
			found = cur
			break
		}

		for _, d := range dirs {
			nc, nr := cur.col+d[0], cur.row+d[1]
			if nc < 0 || nc >= GridCols || nr < 0 || nr >= GridRows {
				continue
			}
			if !isRoadCell(layout[nc][nr]) {
				continue
			}
			key := [2]int{nc, nr}
			if visited[key] {
				continue
			}
			visited[key] = true
			queue = append(queue, &node{col: nc, row: nr, prev: cur})
		}
	}

	if found == nil {
		return nil
	}

	var path [][2]int
	for n := found; n != nil; n = n.prev {
		path = append([][2]int{{n.col, n.row}}, path...)
	}
	return path
}

func check2N(layout [GridCols][GridRows]int, path [][2]int) bool {
	roadSet := make(map[[2]int]bool)
	for _, p := range path {
		roadSet[p] = true
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	violations := 0

	for _, coord := range path {
		col, row := coord[0], coord[1]
		count := 0
		for _, d := range dirs {
			nc, nr := col+d[0], row+d[1]
			if nc < 0 || nc >= GridCols || nr < 0 || nr >= GridRows {
				continue
			}
			if roadSet[[2]int{nc, nr}] {
				count++
			}
		}

		isStart := col == 0 && (len(path) == 0 || (path[0][0] == 0 && coord == path[0]))
		isEnd := col == GridCols-1 && coord == path[len(path)-1]

		expected := 2
		if isStart || isEnd {
			expected = 1
		}

		if count != expected {
			fmt.Printf("  2N VIOLATION at (%d,%d): has %d road neighbors, expected %d\n", col, row, count, expected)
			violations++
		}
	}

	if violations == 0 {
		fmt.Println("PASS: 2N rule - all cells have exactly 2 road neighbors (1 for start/end)")
		return true
	} else {
		fmt.Printf("FAIL: 2N rule - %d violations\n", violations)
		return false
	}
}

func checkSpecialTerrain(layout [GridCols][GridRows]int, path [][2]int) bool {
	roadSet := make(map[[2]int]bool)
	for _, p := range path {
		roadSet[p] = true
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	violations := 0

	for col := 0; col < GridCols; col++ {
		for row := 0; row < GridRows; row++ {
			v := layout[col][row]
			if v < CellHill || v > CellWater {
				continue
			}

			if roadSet[[2]int{col, row}] {
				fmt.Printf("  SPECIAL ON ROAD at (%d,%d): value %d\n", col, row, v)
				violations++
				continue
			}

			// Check adjacency: at least one road neighbor
			hasRoadNeighbor := false
			for _, d := range dirs {
				nc, nr := col+d[0], row+d[1]
				if nc < 0 || nc >= GridCols || nr < 0 || nr >= GridRows {
					continue
				}
				if roadSet[[2]int{nc, nr}] {
					hasRoadNeighbor = true
					break
				}
			}
			if !hasRoadNeighbor {
				fmt.Printf("  ISOLATED SPECIAL at (%d,%d): value %d - no road neighbors\n", col, row, v)
				violations++
			}
		}
	}

	if violations == 0 {
		fmt.Println("PASS: Special terrain - all non-road special cells are adjacent to road")
		return true
	} else {
		fmt.Printf("FAIL: Special terrain - %d violations\n", violations)
		return false
	}
}

func printPath(path [][2]int) {
	fmt.Print("  BFS path: ")
	for i, p := range path {
		if i > 0 {
			fmt.Print(" → ")
		}
		fmt.Printf("(%d,%d)", p[0], p[1])
	}
	fmt.Println()
}

func printBalance(level LevelData, pathLen int) {
	totalM, totalF := 0, 0
	for _, w := range level.Waves {
		for _, b := range w.Batches {
			totalM += b.Men
			totalF += b.Women
		}
	}
	maxCouples := totalM
	if totalF < totalM {
		maxCouples = totalF
	}
	totalEnemies := totalM + totalF
	killIncome := totalEnemies * 5
	totalMoney := level.StartMoney + killIncome

	fmt.Printf("\n  Balance:\n")
	fmt.Printf("    Path cells: %d (%d px, %.1f sec at 50 px/s)\n", pathLen, pathLen*128, float64(pathLen*128)/50.0)
	fmt.Printf("    Total enemies: %d (%dM + %dF)\n", totalEnemies, totalM, totalF)
	fmt.Printf("    Max couples: %d\n", maxCouples)
	fmt.Printf("    Kill income: $%d\n", killIncome)
	fmt.Printf("    Total money: $%d (start $%d + kills $%d)\n", totalMoney, level.StartMoney, killIncome)

	stars3Hearts := int(float64(maxCouples) * 0.2)
	stars2Hearts := int(float64(maxCouples) * 0.5)
	stars1Hearts := int(float64(maxCouples) * 0.8)
	stars3Couples := stars3Hearts / 3
	stars2Couples := stars2Hearts / 3
	stars1Couples := stars1Hearts / 3
	fmt.Printf("    ⭐⭐⭐: ≤ %d couples / ≤ %d hearts\n", stars3Couples, stars3Hearts)
	fmt.Printf("    ⭐⭐: ≤ %d couples / ≤ %d hearts\n", stars2Couples, stars2Hearts)
	fmt.Printf("    ⭐: ≤ %d couples / ≤ %d hearts\n", stars1Couples, stars1Hearts)
	fmt.Printf("    💀 death at: 20 couples (60 hearts)\n")
}

func checkWaves(level LevelData) {
	for wi, w := range level.Waves {
		for bi, b := range w.Batches {
			if b.Men <= 0 {
				fmt.Printf("  WARN: Wave %d batch %d has 0 men\n", wi+1, bi+1)
			}
			if b.Women <= 0 {
				fmt.Printf("  WARN: Wave %d batch %d has 0 women\n", wi+1, bi+1)
			}
			if b.Men != b.Women {
				fmt.Printf("  NOTE: Wave %d batch %d asymmetric: %dM/%dW\n", wi+1, bi+1, b.Men, b.Women)
			}
		}
	}
}
