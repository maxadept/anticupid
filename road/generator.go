package road

import (
	"anticupid/grid"
	"fmt"
	"math/rand/v2"
)

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

type RoadCell struct {
	Col, Row  int
	Connects  [4]bool
	Terrain   grid.CellType
}

type Generator struct {
	grid          *grid.Grid
	windiness     float64
	minPathLength int
	rng           *rand.Rand
}

func NewGenerator(g *grid.Grid, windiness float64, minPathLength int) *Generator {
	if windiness < 0 {
		windiness = 0
	} else if windiness > 1 {
		windiness = 1
	}
	return &Generator{
		grid:          g,
		windiness:     windiness,
		minPathLength: minPathLength,
		rng:           rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
}

func (gen *Generator) Generate() ([]RoadCell, error) {
	const maxAttempts = 100

	for attempt := 0; attempt < maxAttempts; attempt++ {
		cells, err := gen.generatePath()
		if err == nil && len(cells) >= gen.minPathLength {
			return cells, nil
		}
	}
	return nil, fmt.Errorf("failed to generate road after %d attempts", maxAttempts)
}

func (gen *Generator) generatePath() ([]RoadCell, error) {
	cols, rows := gen.grid.Cols(), gen.grid.Rows()

	startCol, startRow, endCol, endRow := pickEndpoints(gen.rng, cols, rows)

	path := bfsShortestPath(gen.grid, startCol, startRow, endCol, endRow)
	if path == nil {
		return nil, fmt.Errorf("BFS failed to find path from (%d,%d) to (%d,%d)", startCol, startRow, endCol, endRow)
	}

	path = complicate(gen.rng, gen.grid, path, gen.windiness)

	gen.grid.ClearRoads()

	roadSet := make(map[[2]int]bool)
	for _, p := range path {
		roadSet[p] = true
	}

	roadCells := make([]RoadCell, len(path))
	for i, p := range path {
		col, row := p[0], p[1]
		terrain := gen.grid.CellAt(col, row)
		if !terrain.IsRoadCell() {
			terrain = grid.CellNormalRoad
		}
		gen.grid.SetCell(col, row, terrain)
		roadCells[i] = RoadCell{
			Col:     col,
			Row:     row,
			Terrain: terrain,
		}
	}

	for i := range roadCells {
		determineConnections(&roadCells[i], roadSet)
	}

	return roadCells, nil
}

func pickEndpoints(rng *rand.Rand, cols, rows int) (int, int, int, int) {
	type edgeFunc func() (int, int)

	edges := []struct {
		fn edgeFunc
	}{
		{fn: func() (int, int) { return 0, rng.IntN(rows) }},
		{fn: func() (int, int) { return cols - 1, rng.IntN(rows) }},
		{fn: func() (int, int) { return rng.IntN(cols), 0 }},
		{fn: func() (int, int) { return rng.IntN(cols), rows - 1 }},
	}

	startIdx := rng.IntN(4)
	startCol, startRow := edges[startIdx].fn()

	var endIdx int
	for {
		endIdx = rng.IntN(4)
		if endIdx != startIdx {
			break
		}
	}
	endCol, endRow := edges[endIdx].fn()

	for isCorner(endCol, endRow, cols, rows) {
		endCol, endRow = edges[endIdx].fn()
	}

	return startCol, startRow, endCol, endRow
}

func isCorner(col, row, cols, rows int) bool {
	return (col == 0 && row == 0) ||
		(col == cols-1 && row == 0) ||
		(col == 0 && row == rows-1) ||
		(col == cols-1 && row == rows-1)
}

func isEdgeCell(col, row, cols, rows int) bool {
	return col == 0 || col == cols-1 || row == 0 || row == rows-1
}

func bfsShortestPath(g *grid.Grid, startCol, startRow, endCol, endRow int) [][2]int {
	type bfsNode struct {
		col, row int
		prev     *bfsNode
	}

	cols, rows := g.Cols(), g.Rows()
	visited := make(map[[2]int]bool)

	startKey := [2]int{startCol, startRow}
	visited[startKey] = true

	queue := []*bfsNode{{col: startCol, row: startRow}}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.col == endCol && cur.row == endRow {
			var path [][2]int
			for n := cur; n != nil; n = n.prev {
				path = append([][2]int{{n.col, n.row}}, path...)
			}
			return path
		}

		for _, d := range dirs {
			nc, nr := cur.col+d[0], cur.row+d[1]
			key := [2]int{nc, nr}

			if nc < 0 || nc >= cols || nr < 0 || nr >= rows {
				continue
			}
			if visited[key] {
				continue
			}
			ct := g.CellAt(nc, nr)
			if ct.IsRoadCell() {
				continue
			}
			if ct == grid.CellObstacle || ct == grid.CellQuicksand {
				continue
			}

			if !(nc == endCol && nr == endRow) && !(nc == startCol && nr == startRow) {
				if isEdgeCell(nc, nr, cols, rows) {
					continue
				}
			}

			visited[key] = true
			queue = append(queue, &bfsNode{col: nc, row: nr, prev: cur})
		}
	}

	return nil
}

func complicate(rng *rand.Rand, g *grid.Grid, path [][2]int, windiness float64) [][2]int {
	if windiness <= 0 || len(path) < 4 {
		return path
	}

	cols, rows := g.Cols(), g.Rows()

	pathSet := make(map[[2]int]bool)
	for _, p := range path {
		pathSet[p] = true
	}

	type segment struct {
		start int
		end   int
		dir   int // 0=horizontal(same row), 1=vertical(same col)
	}

	var segments []segment
	i := 0
	for i < len(path)-1 {
		dir := segDir(path[i], path[i+1])
		j := i + 1
		for j < len(path)-1 && segDir(path[j], path[j+1]) == dir {
			j++
		}
		if j-i+1 >= 3 {
			segments = append(segments, segment{i, j, dir})
		}
		i = j
	}

	rng.Shuffle(len(segments), func(i, j int) {
		segments[i], segments[j] = segments[j], segments[i]
	})

	for _, seg := range segments {
		if rng.Float64() >= windiness {
			continue
		}

		detour := buildDetour(g, path, seg, pathSet, cols, rows)
		if detour != nil {
			for k := seg.start; k <= seg.end; k++ {
				delete(pathSet, path[k])
			}
			for _, d := range detour {
				pathSet[d] = true
			}

			newPath := make([][2]int, 0, len(path)+len(detour)-(seg.end-seg.start+1))
			newPath = append(newPath, path[:seg.start]...)
			newPath = append(newPath, detour...)
			newPath = append(newPath, path[seg.end+1:]...)

			// Don't process more segments after modifying the path
			return newPath
		}
	}

	return path
}

func segDir(a, b [2]int) int {
	if a[0] == b[0] {
		return 1 // vertical
	}
	return 0 // horizontal
}

func buildDetour(g *grid.Grid, path [][2]int, seg struct{ start, end, dir int }, pathSet map[[2]int]bool, cols, rows int) [][2]int {
	start := path[seg.start]
	end := path[seg.end]

	if seg.dir == 0 { // horizontal
		if r := start[1] - 1; r > 0 {
			if d := tryHorizontalDetour(start[0], end[0], r, start, end, pathSet, g, cols, rows); d != nil {
				return d
			}
		}
		if r := start[1] + 1; r < rows-1 {
			if d := tryHorizontalDetour(start[0], end[0], r, start, end, pathSet, g, cols, rows); d != nil {
				return d
			}
		}
	} else { // vertical
		if c := start[0] - 1; c > 0 {
			if d := tryVerticalDetour(start[1], end[1], c, start, end, pathSet, g, cols, rows); d != nil {
				return d
			}
		}
		if c := start[0] + 1; c < cols-1 {
			if d := tryVerticalDetour(start[1], end[1], c, start, end, pathSet, g, cols, rows); d != nil {
				return d
			}
		}
	}

	return nil
}

func tryHorizontalDetour(fromCol, toCol, row int, start, end [2]int, pathSet map[[2]int]bool, g *grid.Grid, cols, rows int) [][2]int {
	length := toCol - fromCol
	if length < 0 {
		length = -length
	}
	detour := make([][2]int, 0, (length+1)*2)
	detour = append(detour, start)
	step := 1
	if fromCol > toCol {
		step = -1
	}
	for c := fromCol + step; c != toCol; c += step {
		cell := [2]int{c, row}
		ct := g.CellAt(c, row)
		if pathSet[cell] || isEdgeCell(c, row, cols, rows) || ct.IsRoadCell() || ct == grid.CellObstacle || ct == grid.CellQuicksand {
			return nil
		}
		detour = append(detour, cell)
	}
	detour = append(detour, end)
	return detour
}

func tryVerticalDetour(fromRow, toRow, col int, start, end [2]int, pathSet map[[2]int]bool, g *grid.Grid, cols, rows int) [][2]int {
	length := toRow - fromRow
	if length < 0 {
		length = -length
	}
	detour := make([][2]int, 0, (length+1)*2)
	detour = append(detour, start)
	step := 1
	if fromRow > toRow {
		step = -1
	}
	for r := fromRow + step; r != toRow; r += step {
		cell := [2]int{col, r}
		ct := g.CellAt(col, r)
		if pathSet[cell] || isEdgeCell(col, r, cols, rows) || ct.IsRoadCell() || ct == grid.CellObstacle || ct == grid.CellQuicksand {
			return nil
		}
		detour = append(detour, cell)
	}
	detour = append(detour, end)
	return detour
}

func determineConnections(cell *RoadCell, roadSet map[[2]int]bool) {
	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	for i, d := range dirs {
		nc, nr := cell.Col+d[0], cell.Row+d[1]
		if roadSet[[2]int{nc, nr}] {
			cell.Connects[i] = true
		}
	}
}
