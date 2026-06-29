package road

import (
	"anticupid/camera"
	"anticupid/grid"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	RoadNormalColor = color.RGBA{R: 80, G: 80, B: 100, A: 255}
	RoadPinkColor   = color.RGBA{R: 255, G: 150, B: 200, A: 255}
	RoadSadColor    = color.RGBA{R: 45, G: 45, B: 50, A: 255}
)

func edgeMarkColor(terrain grid.CellType) color.RGBA {
	switch terrain {
	case grid.CellRageRoad:
		return color.RGBA{R: 220, G: 200, B: 80, A: 180}
	default:
		return color.RGBA{R: 255, G: 255, B: 255, A: 180}
	}
}

func centerDashColor(terrain grid.CellType) color.RGBA {
	switch terrain {
	case grid.CellRageRoad:
		return color.RGBA{R: 200, G: 180, B: 60, A: 100}
	default:
		return color.RGBA{R: 255, G: 255, B: 255, A: 100}
	}
}

func roadColorForCell(cell RoadCell, frameCount int) color.RGBA {
	switch cell.Terrain {
	case grid.CellPinkRoad:
		return RoadPinkColor
	case grid.CellClubRoad:
		return color.RGBA{R: 60, G: 55, B: 75, A: 255}
	case grid.CellRageRoad:
		return color.RGBA{R: 155, G: 95, B: 55, A: 255}
	case grid.CellSadRoad:
		return RoadSadColor
	default:
		return RoadNormalColor
	}
}

func DrawRoad(screen *ebiten.Image, cam *camera.Camera, cells []RoadCell, cellSize int, frameCount int) {
	for _, cell := range cells {
		worldX := float64(cell.Col * cellSize)
		worldY := float64(cell.Row * cellSize)
		screenX, screenY := cam.WorldToScreen(worldX, worldY)

		fillColor := roadColorForCell(cell, frameCount)

		scaledSize := float32(float64(cellSize) * cam.Zoom())
		vector.DrawFilledRect(
			screen,
			float32(screenX), float32(screenY),
			scaledSize, scaledSize,
			fillColor,
			false,
		)
	}
	drawLaneMarkings(screen, cam, cells, cellSize)
	drawCenterDashes(screen, cam, cells, cellSize)
	drawRainEffect(screen, cam, cells, cellSize, frameCount)
	drawDiscoEffect(screen, cam, cells, cellSize, frameCount)
}

func drawLaneMarkings(screen *ebiten.Image, cam *camera.Camera, cells []RoadCell, cellSize int) {
	const inset = 6.0
	cs := float64(cellSize)

	// Build road lookup and compute skipEdge per cell.
	type cellKey struct{ c, r int }
	type cellInfo struct {
		cell     RoadCell
		skipEdge int // -1 if not an endpoint
	}
	roadMap := make(map[cellKey]cellInfo)
	for idx, c := range cells {
		se := -1
		if idx == 0 || idx == len(cells)-1 {
			for d := 0; d < 4; d++ {
				if c.Connects[d] {
					se = (d + 2) % 4
					break
				}
			}
		}
		roadMap[cellKey{c.Col, c.Row}] = cellInfo{cell: c, skipEdge: se}
	}

	// Draw straight marking segments with corner trimming.
	for _, info := range roadMap {
		cell := info.cell
		wx := float64(cell.Col) * cs
		wy := float64(cell.Row) * cs

		marked := [4]bool{}
		for e := 0; e < 4; e++ {
			marked[e] = !cell.Connects[e] && e != info.skipEdge
		}

		ec := edgeMarkColor(cell.Terrain)
		for edge := 0; edge < 4; edge++ {
			if !marked[edge] {
				continue
			}
			var x1, y1, x2, y2 float64
			switch edge {
			case 0: // North, goes East
				x1, y1 = 0, inset
				x2, y2 = cs, inset
				if marked[3] {
					x1 = inset
				}
				if marked[1] {
					x2 = cs - inset
				}
			case 1: // East, goes South
				x1, y1 = cs-inset, 0
				x2, y2 = cs-inset, cs
				if marked[0] {
					y1 = inset
				}
				if marked[2] {
					y2 = cs - inset
				}
			case 2: // South, goes West
				x1, y1 = cs, cs-inset
				x2, y2 = 0, cs-inset
				if marked[1] {
					x1 = cs - inset
				}
				if marked[3] {
					x2 = inset
				}
			case 3: // West, goes North
				x1, y1 = inset, cs
				x2, y2 = inset, 0
				if marked[2] {
					y1 = cs - inset
				}
				if marked[0] {
					y2 = inset
				}
			}
			sx1, sy1 := cam.WorldToScreen(wx+x1, wy+y1)
			sx2, sy2 := cam.WorldToScreen(wx+x2, wy+y2)
			vector.StrokeLine(screen,
				float32(sx1), float32(sy1),
				float32(sx2), float32(sy2),
				float32(3), ec, false,
			)
		}
	}

	// Find grid bounds to iterate over corners.
	minC, minR := math.MaxInt32, math.MaxInt32
	maxC, maxR := math.MinInt32, math.MinInt32
	for k := range roadMap {
		if k.c < minC {
			minC = k.c
		}
		if k.r < minR {
			minR = k.r
		}
		if k.c > maxC {
			maxC = k.c
		}
		if k.r > maxR {
			maxR = k.r
		}
	}

	// Connect corners: diagonal connectors only at INNER (concave) corners.
	for gc := minC; gc <= maxC+1; gc++ {
		for gr := minR; gr <= maxR+1; gr++ {
			cx := float64(gc) * cs
			cy := float64(gr) * cs

			type ep struct {
				x, y    float64
				terrain grid.CellType
			}
			var horz []ep
			var vert []ep
			outerCorner := false

			if info, ok := roadMap[cellKey{gc - 1, gr - 1}]; ok {
				se := info.skipEdge
				t := info.cell.Terrain
				hasS := !info.cell.Connects[2] && se != 2
				hasE := !info.cell.Connects[1] && se != 1
				if hasS && hasE {
					outerCorner = true
				} else {
					if hasS {
						horz = append(horz, ep{cx, cy - inset, t})
					}
					if hasE {
						vert = append(vert, ep{cx - inset, cy, t})
					}
				}
			}
			if info, ok := roadMap[cellKey{gc, gr - 1}]; ok {
				se := info.skipEdge
				t := info.cell.Terrain
				hasS := !info.cell.Connects[2] && se != 2
				hasW := !info.cell.Connects[3] && se != 3
				if hasS && hasW {
					outerCorner = true
				} else {
					if hasS {
						horz = append(horz, ep{cx, cy - inset, t})
					}
					if hasW {
						vert = append(vert, ep{cx + inset, cy, t})
					}
				}
			}
			if info, ok := roadMap[cellKey{gc - 1, gr}]; ok {
				se := info.skipEdge
				t := info.cell.Terrain
				hasN := !info.cell.Connects[0] && se != 0
				hasE := !info.cell.Connects[1] && se != 1
				if hasN && hasE {
					outerCorner = true
				} else {
					if hasN {
						horz = append(horz, ep{cx, cy + inset, t})
					}
					if hasE {
						vert = append(vert, ep{cx - inset, cy, t})
					}
				}
			}
			if info, ok := roadMap[cellKey{gc, gr}]; ok {
				se := info.skipEdge
				t := info.cell.Terrain
				hasN := !info.cell.Connects[0] && se != 0
				hasW := !info.cell.Connects[3] && se != 3
				if hasN && hasW {
					outerCorner = true
				} else {
					if hasN {
						horz = append(horz, ep{cx, cy + inset, t})
					}
					if hasW {
						vert = append(vert, ep{cx + inset, cy, t})
					}
				}
			}

			if !outerCorner && len(horz) == 1 && len(vert) == 1 {
				sx1, sy1 := cam.WorldToScreen(horz[0].x, horz[0].y)
				sx2, sy2 := cam.WorldToScreen(vert[0].x, vert[0].y)
				cc := edgeMarkColor(horz[0].terrain)
				vector.StrokeLine(screen,
					float32(sx1), float32(sy1),
					float32(sx2), float32(sy2),
					float32(3), cc, false,
				)
			}
		}
	}
}

func drawCenterDashes(screen *ebiten.Image, cam *camera.Camera, cells []RoadCell, cellSize int) {
	cs := float64(cellSize)
	dashLen := cs / 4

	for _, cell := range cells {
		cc := centerDashColor(cell.Terrain)
		cx := float64(cell.Col)*cs + cs/2
		cy := float64(cell.Row)*cs + cs/2

		if cell.Connects[1] || cell.Connects[3] {
			x1 := cx - dashLen
			x2 := cx + dashLen
			sx1, sy1 := cam.WorldToScreen(x1, cy)
			sx2, sy2 := cam.WorldToScreen(x2, cy)
			vector.StrokeLine(screen,
				float32(sx1), float32(sy1),
				float32(sx2), float32(sy2),
				float32(2), cc, false,
			)
		}
		if cell.Connects[0] || cell.Connects[2] {
			y1 := cy - dashLen
			y2 := cy + dashLen
			sx1, sy1 := cam.WorldToScreen(cx, y1)
			sx2, sy2 := cam.WorldToScreen(cx, y2)
			vector.StrokeLine(screen,
				float32(sx1), float32(sy1),
				float32(sx2), float32(sy2),
				float32(2), cc, false,
			)
		}
	}
}

func drawRainEffect(screen *ebiten.Image, cam *camera.Camera, cells []RoadCell, cellSize int, frameCount int) {
	cs := float64(cellSize)
	fc := float64(frameCount)

	for _, cell := range cells {
		if cell.Terrain != grid.CellSadRoad {
			continue
		}

		wx := float64(cell.Col) * cs
		wy := float64(cell.Row) * cs

		for i := 0; i < 3; i++ {
			seed := float64(cell.Col*17 + cell.Row*31 + i*7)

			px := wx + (0.15+0.70*math.Abs(math.Sin(seed+1.0)))*cs
			py := wy + (0.15+0.70*math.Abs(math.Sin(seed+2.0)))*cs

			phase := math.Abs(math.Sin(seed + 3.0))
			cycleLen := 90.0
			age := math.Mod(fc+phase*cycleLen, cycleLen)
			progress := age / cycleLen

			radius := 1.5 + progress*10.0
			alpha := uint8((1.0 - progress) * 180)
			if alpha < 8 {
				continue
			}
			rx := radius * 1.8
			ry := radius * 0.5
			if rx < 1.5 || ry < 1.0 {
				continue
			}
			col := color.RGBA{R: 180, G: 210, B: 255, A: alpha}

			steps := 12
			for j := 0; j < steps; j++ {
				a1 := float64(j) / float64(steps) * 2 * math.Pi
				a2 := float64(j+1) / float64(steps) * 2 * math.Pi
				x1, y1 := cam.WorldToScreen(px+rx*math.Cos(a1), py+ry*math.Sin(a1))
				x2, y2 := cam.WorldToScreen(px+rx*math.Cos(a2), py+ry*math.Sin(a2))
				vector.StrokeLine(screen,
					float32(x1), float32(y1),
					float32(x2), float32(y2),
					float32(1.5), col, false,
				)
			}
		}
	}
}

func drawDiscoEffect(screen *ebiten.Image, cam *camera.Camera, cells []RoadCell, cellSize int, frameCount int) {
	cs := float64(cellSize)
	fc := float64(frameCount)

	margin := 12.0
	gap := 12.0
	sq := (cs - margin*2 - gap) / 2

	positions := [4][2]float64{
		{margin, margin},
		{margin + sq + gap, margin},
		{margin, margin + sq + gap},
		{margin + sq + gap, margin + sq + gap},
	}

	for _, cell := range cells {
		if cell.Terrain != grid.CellClubRoad {
			continue
		}
		wx := float64(cell.Col) * cs
		wy := float64(cell.Row) * cs

		for i := 0; i < 4; i++ {
			phase := float64(i) * 0.25
			t := math.Mod(fc/90.0+phase, 1.0)
			cr := uint8(128 + 127*math.Sin(t*2*math.Pi))
			cg := uint8(128 + 127*math.Sin((t+1.0/3)*2*math.Pi))
			cb := uint8(128 + 127*math.Sin((t+2.0/3)*2*math.Pi))

			sx, sy := cam.WorldToScreen(wx+positions[i][0], wy+positions[i][1])
			sz := float32(sq * cam.Zoom())
			vector.DrawFilledRect(screen,
				float32(sx), float32(sy),
				sz, sz,
				color.RGBA{R: cr, G: cg, B: cb, A: 255}, false,
			)
		}
	}
}
