package path

import (
	"anticupid/road"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Path represents a series of waypoints that enemies follow
type Path struct {
	waypoints []Vector2D
}

// Vector2D represents a 2D position
type Vector2D struct {
	X, Y float64
}

// NewPath creates a new path with waypoints
func NewPath() *Path {
	// Create a simple curved path across the screen
	// Assuming 800x600 window
	return &Path{
		waypoints: []Vector2D{
			{X: 0, Y: 100},      // Start
			{X: 200, Y: 100},
			{X: 200, Y: 400},
			{X: 600, Y: 400},
			{X: 600, Y: 200},
			{X: 800, Y: 200},    // End
		},
	}
}

// GetStart returns the starting position
func (p *Path) GetStart() Vector2D {
	if len(p.waypoints) == 0 {
		return Vector2D{X: 0, Y: 0}
	}
	return p.waypoints[0]
}

// GetEnd returns the ending position
func (p *Path) GetEnd() Vector2D {
	if len(p.waypoints) == 0 {
		return Vector2D{X: 0, Y: 0}
	}
	return p.waypoints[len(p.waypoints)-1]
}

// GetWaypoint returns a specific waypoint
func (p *Path) GetWaypoint(index int) Vector2D {
	if index < 0 || index >= len(p.waypoints) {
		return Vector2D{X: 0, Y: 0}
	}
	return p.waypoints[index]
}

// WaypointCount returns the number of waypoints
func (p *Path) WaypointCount() int {
	return len(p.waypoints)
}

// Draw renders the path as a line
func (p *Path) Draw(screen *ebiten.Image) {
	if len(p.waypoints) < 2 {
		return
	}

	// Draw lines between waypoints
	for i := 0; i < len(p.waypoints)-1; i++ {
		start := p.waypoints[i]
		end := p.waypoints[i+1]

		// Draw a thick gray line for the path
		vector.StrokeLine(
			screen,
			float32(start.X), float32(start.Y),
			float32(end.X), float32(end.Y),
			20, // Thickness
			color.RGBA{R: 100, G: 100, B: 100, A: 255},
			false,
		)
	}
}

// DistanceToPath returns the minimum distance from a point to the path
// Used for checking if a tower can be placed (not too close to path)
func (p *Path) DistanceToPath(pos Vector2D) float64 {
	if len(p.waypoints) < 2 {
		return math.MaxFloat64
	}

	minDist := math.MaxFloat64

	for i := 0; i < len(p.waypoints)-1; i++ {
		start := p.waypoints[i]
		end := p.waypoints[i+1]

		dist := pointToSegmentDistance(pos, start, end)
		if dist < minDist {
			minDist = dist
		}
	}

	return minDist
}

// pointToSegmentDistance returns the minimum distance from point p to segment ab
func pointToSegmentDistance(p, a, b Vector2D) float64 {
	ab := Vector2D{X: b.X - a.X, Y: b.Y - a.Y}
	ap := Vector2D{X: p.X - a.X, Y: p.Y - a.Y}

	// Project ap onto ab
	abLenSq := ab.X*ab.X + ab.Y*ab.Y
	if abLenSq == 0 {
		// a and b are the same point
		return math.Sqrt(ap.X*ap.X + ap.Y*ap.Y)
	}

	t := (ap.X*ab.X + ap.Y*ab.Y) / abLenSq
	t = math.Max(0, math.Min(1, t))

	// Closest point on segment
	closest := Vector2D{
		X: a.X + t*ab.X,
		Y: a.Y + t*ab.Y,
	}

	dx := p.X - closest.X
	dy := p.Y - closest.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// ClosestPointOnPath returns the nearest point on the path segments to pos
func (p *Path) ClosestPointOnPath(pos Vector2D) Vector2D {
	if len(p.waypoints) < 2 {
		if len(p.waypoints) == 1 {
			return p.waypoints[0]
		}
		return pos
	}

	bestDist := math.MaxFloat64
	bestPoint := pos

	for i := 0; i < len(p.waypoints)-1; i++ {
		a := p.waypoints[i]
		b := p.waypoints[i+1]
		closest := closestPointOnSegment(pos, a, b)
		dx := pos.X - closest.X
		dy := pos.Y - closest.Y
		d := dx*dx + dy*dy
		if d < bestDist {
			bestDist = d
			bestPoint = closest
		}
	}
	return bestPoint
}

// closestPointOnSegment returns the closest point on segment ab to p
func closestPointOnSegment(p, a, b Vector2D) Vector2D {
	ab := Vector2D{X: b.X - a.X, Y: b.Y - a.Y}
	ap := Vector2D{X: p.X - a.X, Y: p.Y - a.Y}
	abLenSq := ab.X*ab.X + ab.Y*ab.Y
	if abLenSq == 0 {
		return a
	}
	t := (ap.X*ab.X + ap.Y*ab.Y) / abLenSq
	t = math.Max(0, math.Min(1, t))
	return Vector2D{
		X: a.X + t*ab.X,
		Y: a.Y + t*ab.Y,
	}
}

// IsOnPath checks if a position is too close to the path
// Returns true if the position is on the path (for tower placement validation)
func (p *Path) IsOnPath(pos Vector2D) bool {
	const minDistance = 30.0 // Minimum distance from path center
	return p.DistanceToPath(pos) < minDistance
}

// Reversed returns a new Path with waypoints in reverse order
func (p *Path) Reversed() *Path {
	rev := make([]Vector2D, len(p.waypoints))
	for i, wp := range p.waypoints {
		rev[len(p.waypoints)-1-i] = wp
	}
	return &Path{waypoints: rev}
}

// Midpoint returns the waypoint closest to the middle of the path
func (p *Path) Midpoint() Vector2D {
	if len(p.waypoints) == 0 {
		return Vector2D{}
	}
	return p.waypoints[len(p.waypoints)/2]
}

// IsEdgeAligned checks if the first waypoint is at the left edge (col 0)
// and the last waypoint is at the right edge (col 15) of the grid
func (p *Path) IsEdgeAligned(cellSize int) bool {
	if len(p.waypoints) < 2 {
		return false
	}
	first := p.waypoints[0]
	last := p.waypoints[len(p.waypoints)-1]
	firstCol := int(first.X) / cellSize
	lastCol := int(last.X) / cellSize
	return firstCol == 0 && lastCol == 15
}

// PathFromRoadCells creates a Path from road cells by using their centers as waypoints.
// Entry and exit cells should already be included in the slice.
func PathFromRoadCells(cells []road.RoadCell, cellSize int) *Path {
	if len(cells) == 0 {
		return &Path{waypoints: []Vector2D{}}
	}
	waypoints := make([]Vector2D, len(cells))
	for i, cell := range cells {
		waypoints[i] = Vector2D{
			X: float64(cell.Col*cellSize + cellSize/2),
			Y: float64(cell.Row*cellSize + cellSize/2),
		}
	}
	return &Path{waypoints: waypoints}
}
