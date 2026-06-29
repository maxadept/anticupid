package towerslots

import (
	"anticupid/grid"
	"anticupid/road"
	"sort"
)

type SlotState int

const (
	SlotAvailable SlotState = iota
	SlotOccupied
	SlotBlocked
)

type TowerSlot struct {
	Col, Row int
	SubCol   int
	SubRow   int
	CenterX  float64
	CenterY  float64
	State    SlotState
}

type SlotManager struct {
	Slots []*TowerSlot
	grid  *grid.Grid
}

const SubCellsPerSide = 3

func NewSlotManager(g *grid.Grid, roadCells []road.RoadCell) *SlotManager {
	sm := &SlotManager{grid: g}
	sm.computeSlots(roadCells)
	return sm
}

func (sm *SlotManager) computeSlots(roadCells []road.RoadCell) {
	cellSize := sm.grid.CellSize()
	subSize := float64(cellSize) / float64(SubCellsPerSide)

	roadSet := make(map[[2]int]bool)
	for _, rc := range roadCells {
		roadSet[[2]int{rc.Col, rc.Row}] = true
	}

	dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	type slotKey struct {
		col, row, sx, sy int
	}
	seen := make(map[slotKey]bool)
	var raw []*TowerSlot

	for _, rc := range roadCells {
		for _, d := range dirs {
			nc := rc.Col + d[0]
			nr := rc.Row + d[1]
			if !sm.grid.IsValidCell(nc, nr) {
				continue
			}
			if roadSet[[2]int{nc, nr}] {
				continue
			}
			ct := sm.grid.CellAt(nc, nr)
			if !ct.IsBuildable() {
				continue
			}

			startSX, endSX := 0, SubCellsPerSide-1
			startSY, endSY := 0, SubCellsPerSide-1
			if d[0] == 1 {
				startSX, endSX = 0, 0
			} else if d[0] == -1 {
				startSX, endSX = SubCellsPerSide-1, SubCellsPerSide-1
			}
			if d[1] == 1 {
				startSY, endSY = 0, 0
			} else if d[1] == -1 {
				startSY, endSY = SubCellsPerSide-1, SubCellsPerSide-1
			}

			for sy := startSY; sy <= endSY; sy++ {
				for sx := startSX; sx <= endSX; sx++ {
					sk := slotKey{nc, nr, sx, sy}
					if seen[sk] {
						continue
					}
					seen[sk] = true
					cx := float64(nc*cellSize) + (float64(sx)+0.5)*subSize
					cy := float64(nr*cellSize) + (float64(sy)+0.5)*subSize
					raw = append(raw, &TowerSlot{
						Col:     nc,
						Row:     nr,
						SubCol:  sx,
						SubRow:  sy,
						CenterX: cx,
						CenterY: cy,
						State:   SlotAvailable,
					})
				}
			}
		}
	}

	sort.Slice(raw, func(i, j int) bool {
		if raw[i].Col != raw[j].Col {
			return raw[i].Col < raw[j].Col
		}
		if raw[i].Row != raw[j].Row {
			return raw[i].Row < raw[j].Row
		}
		ai := raw[i].SubRow*SubCellsPerSide + raw[i].SubCol
		aj := raw[j].SubRow*SubCellsPerSide + raw[j].SubCol
		return ai < aj
	})

	sm.Slots = raw
}

func (sm *SlotManager) FindSlotAt(worldX, worldY float64) *TowerSlot {
	cellSize := sm.grid.CellSize()
	subSize := float64(cellSize) / float64(SubCellsPerSide)
	col, row := sm.grid.CellFromWorld(worldX, worldY)
	if !sm.grid.IsValidCell(col, row) {
		return nil
	}
	localX := worldX - float64(col*cellSize)
	localY := worldY - float64(row*cellSize)
	sx := int(localX / subSize)
	sy := int(localY / subSize)
	if sx < 0 {
		sx = 0
	} else if sx >= SubCellsPerSide {
		sx = SubCellsPerSide - 1
	}
	if sy < 0 {
		sy = 0
	} else if sy >= SubCellsPerSide {
		sy = SubCellsPerSide - 1
	}
	for _, s := range sm.Slots {
		if s.Col == col && s.Row == row && s.SubCol == sx && s.SubRow == sy {
			return s
		}
	}
	return nil
}

func (sm *SlotManager) NearestAvailableSlot(worldX, worldY float64) *TowerSlot {
	var best *TowerSlot
	bestDist := 1e18
	for _, s := range sm.Slots {
		if s.State != SlotAvailable {
			continue
		}
		dx := s.CenterX - worldX
		dy := s.CenterY - worldY
		d := dx*dx + dy*dy
		if d < bestDist {
			bestDist = d
			best = s
		}
	}
	return best
}

func (sm *SlotManager) PlaceTowerAt(worldX, worldY float64) *TowerSlot {
	s := sm.FindSlotAt(worldX, worldY)
	if s == nil || s.State != SlotAvailable {
		return nil
	}
	s.State = SlotOccupied

	for _, ns := range sm.neighbors(s) {
		if ns.State == SlotAvailable {
			ns.State = SlotBlocked
		}
	}
	return s
}

func (sm *SlotManager) Neighbors(s *TowerSlot) []*TowerSlot {
	return sm.neighbors(s)
}

// IndexOf returns the index of the slot in the Slots slice, or -1 if not found.
func (sm *SlotManager) IndexOf(s *TowerSlot) int {
	for i, sl := range sm.Slots {
		if sl == s {
			return i
		}
	}
	return -1
}

func (sm *SlotManager) neighbors(s *TowerSlot) []*TowerSlot {
	type dir struct{ dc, dr, dsx, dsy int }
	dirs := []dir{
		{0, 0, 0, -1}, // N
		{0, 0, 0, 1},  // S
		{0, 0, -1, 0}, // W
		{0, 0, 1, 0},  // E
	}
	var out []*TowerSlot
	for _, d := range dirs {
		nsx := s.SubCol + d.dsx
		nsy := s.SubRow + d.dsy
		ncol := s.Col + d.dc
		nrow := s.Row + d.dr

		if nsx < 0 {
			ncol--
			nsx = SubCellsPerSide - 1
		} else if nsx >= SubCellsPerSide {
			ncol++
			nsx = 0
		}
		if nsy < 0 {
			nrow--
			nsy = SubCellsPerSide - 1
		} else if nsy >= SubCellsPerSide {
			nrow++
			nsy = 0
		}

		for _, slot := range sm.Slots {
			if slot.Col == ncol && slot.Row == nrow && slot.SubCol == nsx && slot.SubRow == nsy {
				out = append(out, slot)
				break
			}
		}
	}
	return out
}
