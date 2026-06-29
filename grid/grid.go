package grid

import (
	"math/rand"
	"time"
)

// CellType represents the type of a grid cell
type CellType int

const (
	CellGrass      CellType = iota // 0 — default buildable terrain
	CellNormalRoad                  // 1 — standard grey road
	CellPinkRoad                    // 2 — invulnerability road
	CellClubRoad                    // 3 — immune to Strife, RGB cycling
	CellRageRoad                    // 4 — immune to Fear, red pulsing
	CellSadRoad                     // 5 — immune to Sloth, blue/dark
	CellHill                        // 6 — tower range +20%
	CellSwamp                       // 7 — tower range -30%
	CellQuicksand                   // 8 — cannot build
	CellObstacle                    // 9 — blocks placement + tower LOS
	CellWater                       // 10 — cannot build anything
)

// IsRoadCell returns true if the cell type is passable by enemies.
func (ct CellType) IsRoadCell() bool {
	return ct >= CellNormalRoad && ct <= CellSadRoad
}

// IsBuildable returns true if towers can be placed on this cell.
func (ct CellType) IsBuildable() bool {
	return ct == CellGrass || ct == CellHill || ct == CellSwamp
}

// BlocksLOS returns true if this cell type blocks tower line-of-sight.
func (ct CellType) BlocksLOS() bool {
	return ct == CellObstacle
}

// RangeMultiplier returns the tower range multiplier for this cell.
func (ct CellType) RangeMultiplier() float64 {
	switch ct {
	case CellHill:
		return 1.20
	case CellSwamp:
		return 0.70
	default:
		return 1.0
	}
}

// Grid represents a tile-based game world
type Grid struct {
	cols, rows int           // Number of columns and rows
	cellSize   int           // Size of each cell in pixels
	cells      [][]CellType  // 2D array of cell types
	rnd        *rand.Rand    // Random number generator
}

// NewGrid creates a new grid with the specified dimensions
func NewGrid(cols, rows, cellSize int) *Grid {
	cells := make([][]CellType, rows)
	for r := range cells {
		cells[r] = make([]CellType, cols)
	}

	return &Grid{
		cols:     cols,
		rows:     rows,
		cellSize: cellSize,
		cells:    cells,
		rnd:      rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Cols returns the number of columns
func (g *Grid) Cols() int {
	return g.cols
}

// Rows returns the number of rows
func (g *Grid) Rows() int {
	return g.rows
}

// CellSize returns the size of each cell
func (g *Grid) CellSize() int {
	return g.cellSize
}

// CellAt returns the cell type at the given grid coordinates
func (g *Grid) CellAt(col, row int) CellType {
	if col < 0 || col >= g.cols || row < 0 || row >= g.rows {
		return CellGrass
	}
	return g.cells[row][col]
}

// SetCell sets the cell type at the given grid coordinates
func (g *Grid) SetCell(col, row int, ct CellType) {
	if col >= 0 && col < g.cols && row >= 0 && row < g.rows {
		g.cells[row][col] = ct
	}
}

// Bounds returns the world-space bounds of the grid
func (g *Grid) Bounds() (x, y, w, h float64) {
	w = float64(g.cols * g.cellSize)
	h = float64(g.rows * g.cellSize)
	return 0, 0, w, h
}

// RandomEdgeCell returns a random cell on the specified edge
// side can be: "left", "right", "top", "bottom"
func (g *Grid) RandomEdgeCell(side string) (col, row int) {
	switch side {
	case "left":
		return 0, g.rnd.Intn(g.rows)
	case "right":
		return g.cols - 1, g.rnd.Intn(g.rows)
	case "top":
		return g.rnd.Intn(g.cols), 0
	case "bottom":
		return g.rnd.Intn(g.cols), g.rows - 1
	default:
		return g.rnd.Intn(g.cols), g.rnd.Intn(g.rows)
	}
}

// CenterOfCell returns the world-space center of the cell at grid coordinates
func (g *Grid) CenterOfCell(col, row int) (x, y float64) {
	x = float64(col*g.cellSize + g.cellSize/2)
	y = float64(row*g.cellSize + g.cellSize/2)
	return
}

// CellFromWorld converts world coordinates to grid cell coordinates
func (g *Grid) CellFromWorld(wx, wy float64) (col, row int) {
	col = int(wx) / g.cellSize
	row = int(wy) / g.cellSize
	return
}

// IsValidCell checks if the given grid coordinates are valid
func (g *Grid) IsValidCell(col, row int) bool {
	return col >= 0 && col < g.cols && row >= 0 && row < g.rows
}

// CellBounds returns the world-space bounds of a cell
func (g *Grid) CellBounds(col, row int) (x, y, w, h float64) {
	x = float64(col * g.cellSize)
	y = float64(row * g.cellSize)
	w = float64(g.cellSize)
	h = float64(g.cellSize)
	return
}

// ClearRoads clears all road cells in the grid, resetting them to grass.
func (g *Grid) ClearRoads() {
	for r := range g.cells {
		for c := range g.cells[r] {
			if g.cells[r][c].IsRoadCell() {
				g.cells[r][c] = CellGrass
			}
		}
	}
}
