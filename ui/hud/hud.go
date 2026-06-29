package hud

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"anticupid/camera"
	"anticupid/entities"
	"anticupid/grid"
	"anticupid/player"
	"anticupid/wave"
)

func isPointInRect(x, y int, r image.Rectangle) bool {
	return x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y
}

const (
	baseWidth    = 800.0
	baseHeight   = 600.0

	topPadding      = 30.0

	menuButtonSize    = 32.0
	speedButtonSize   = 28.0
	towerButtonSize   = 36.0
	towerButtonGap    = 6.0

	bottomPanelMargin = 14.0
	infoPanelWidth    = 230.0
)

type HUD struct {
	player       *player.Player
	wave         *wave.Wave
	camera       *camera.Camera

	PlacementMode    bool
	SelectedTowerType entities.TowerType

	ExitButtonBounds        image.Rectangle
	SpeedButtonBounds       [3]image.Rectangle
	TowerButtonBounds       []image.Rectangle

	exitButtonHovered        bool
	speedButtonHovered       [3]bool
	towerButtonHovered       []bool

	// Tower info side panel (right-click)
	TowerInfoOpen   bool
	TowerInfoTarget entities.TowerType
	TowerInfoClose  image.Rectangle

	// Tooltip on hover / placement mode
	showTooltip  bool
	tooltipTower entities.TowerType

	// Road tooltip
	grid             *grid.Grid
	showRoadTooltip  bool
	roadTooltipCell  grid.CellType
	roadTooltipName  string
	roadTooltipDesc  string

	// Enemy tooltip
	enemies          []*entities.Enemy
	showEnemyTooltip bool
	enemyTooltipType entities.EnemyType

	SpeedMultiplier float64

	screenWidth  int
	screenHeight int

	contentScale  float64
	contentOffset float64

	currentLevel int
	levelName    string

	availableTowerList []entities.TowerType

	maxCouples int
}

func NewHUD(p *player.Player, w *wave.Wave, c *camera.Camera, screenWidth, screenHeight int) *HUD {
	h := &HUD{
		player:            p,
		wave:              w,
		camera:            c,
		screenWidth:       screenWidth,
		screenHeight:      screenHeight,
		currentLevel:      1,
		SelectedTowerType: entities.TypeCouch,
		SpeedMultiplier:   1.0,
	}

	h.computeLayout()
	h.initButtonBounds()
	sc := h.contentScale
	btnSize := int(menuButtonSize * sc)
	btnX := int((baseWidth - menuButtonSize - 20) * sc)
	btnY := int(topPadding * sc)
	h.ExitButtonBounds = image.Rect(btnX, btnY-20, btnX+btnSize, btnY+20)

	return h
}

func (h *HUD) computeLayout() {
	sw := float64(h.screenWidth)
	sh := float64(h.screenHeight)

	h.contentScale = sw / baseWidth
	h.contentOffset = sh - baseHeight*h.contentScale
}

func (h *HUD) initButtonBounds() {
	sc := h.contentScale
	count := len(h.availableTowerList)
	if count <= 0 {
		count = 1
	}
	btnSize := int(towerButtonSize * sc)
	gap := int(towerButtonGap * sc)
	bottomY := int(float64(h.screenHeight) - bottomPanelMargin*sc)
	topY := bottomY - btnSize

	h.TowerButtonBounds = make([]image.Rectangle, count)
	h.towerButtonHovered = make([]bool, count)

	startX := int(16 * sc)
	for i := 0; i < count; i++ {
		x0 := startX + i*(btnSize+gap)
		h.TowerButtonBounds[i] = image.Rect(x0, topY, x0+btnSize, bottomY)
	}
}

func (h *HUD) UpdateSizes(screenWidth, screenHeight int) {
	h.screenWidth = screenWidth
	h.screenHeight = screenHeight
	h.computeLayout()
	h.initButtonBounds()
}

func (h *HUD) availableTowerTypes() []entities.TowerType {
	return h.availableTowerList
}

func (h *HUD) SetAvailableTowers(towers []entities.TowerType) {
	h.availableTowerList = towers
	h.initButtonBounds()
}

func (h *HUD) Update() (exitClicked bool) {
	cx, cy := ebiten.CursorPosition()

	h.exitButtonHovered = isPointInRect(cx, cy, h.ExitButtonBounds)
	h.speedButtonHovered[0] = isPointInRect(cx, cy, h.SpeedButtonBounds[0])
	h.speedButtonHovered[1] = isPointInRect(cx, cy, h.SpeedButtonBounds[1])
	h.speedButtonHovered[2] = isPointInRect(cx, cy, h.SpeedButtonBounds[2])

	if h.exitButtonHovered && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return true
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if h.speedButtonHovered[0] {
			h.SpeedMultiplier = 0
		}
		if h.speedButtonHovered[1] {
			h.SpeedMultiplier = 1.0
		}
		if h.speedButtonHovered[2] {
			h.SpeedMultiplier = 4.0
		}
	}

	// Tower info panel is open — check close button or click outside
	if h.TowerInfoOpen {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			if isPointInRect(cx, cy, h.TowerInfoClose) {
				h.TowerInfoOpen = false
				return false
			}
			// Click outside panel closes it
			panelX := int(float64(h.screenWidth) - 260*h.contentScale)
			if cx < panelX {
				h.TowerInfoOpen = false
				return false
			}
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			h.TowerInfoOpen = false
		}
		return false
	}

	// Hover detection on tower buttons + tooltip tracking
	towers := h.availableTowerTypes()
	h.showTooltip = false
	for i := range towers {
		hovered := isPointInRect(cx, cy, h.TowerButtonBounds[i])
		h.towerButtonHovered[i] = hovered
		if hovered {
			h.showTooltip = true
			h.tooltipTower = towers[i]
		}
	}

	// In placement mode, show tooltip for selected tower even if not hovered
	if h.PlacementMode && !h.showTooltip {
		h.showTooltip = true
		h.tooltipTower = h.SelectedTowerType
	}

	// Enemy hover detection — only when no other tooltip is active and cursor is on game field
	h.showEnemyTooltip = false
	if !h.showTooltip && h.camera != nil && !h.isPointOnAnyHUD(cx, cy) && len(h.enemies) > 0 {
		wx, wy := h.camera.ScreenToWorld(float64(cx), float64(cy))
		bestDist := 20.0 * h.contentScale
		for _, e := range h.enemies {
			if !e.IsActive() {
				continue
			}
			ep := e.Position()
			dx := wx - ep.X
			dy := wy - ep.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			hitRadius := e.Stats().Radius
			if dist < hitRadius && dist < bestDist {
				bestDist = dist
				h.showEnemyTooltip = true
				h.enemyTooltipType = e.EnemyType()
			}
		}
	}

	// Road hover detection — only when no other tooltip is active
	h.showRoadTooltip = false
	if !h.showTooltip && !h.showEnemyTooltip && h.grid != nil && h.camera != nil && !h.isPointOnAnyHUD(cx, cy) {
		wx, wy := h.camera.ScreenToWorld(float64(cx), float64(cy))
		col, row := h.grid.CellFromWorld(wx, wy)
		ct := h.grid.CellAt(col, row)
		if ct.IsRoadCell() {
			if info, ok := grid.TerrainInfoMap[ct]; ok {
				h.showRoadTooltip = true
				h.roadTooltipCell = ct
				h.roadTooltipName = info.Name
				h.roadTooltipDesc = info.Description
			}
		}
	}

	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	rightPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)

	for i, tt := range towers {
		if justPressed && h.towerButtonHovered[i] && h.player.CanAfford(entities.GetTowerCost(tt)) {
			h.SelectedTowerType = tt
			h.PlacementMode = true
			return false
		}
		if rightPressed && h.towerButtonHovered[i] {
			h.TowerInfoOpen = true
			h.TowerInfoTarget = tt
			return false
		}
	}

	if h.PlacementMode {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			h.PlacementMode = false
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			h.PlacementMode = false
		}
	}

	return false
}

func (h *HUD) CanAffordTower() bool {
	return h.player.CanAfford(entities.GetTowerCost(h.SelectedTowerType))
}

// isPointOnAnyHUD checks only permanent HUD elements (buttons), not tooltip overlays.
func (h *HUD) isPointOnAnyHUD(x, y int) bool {
	if isPointInRect(x, y, h.ExitButtonBounds) {
		return true
	}
	for i := 0; i < 3; i++ {
		if isPointInRect(x, y, h.SpeedButtonBounds[i]) {
			return true
		}
	}
	for i := range h.TowerButtonBounds {
		if isPointInRect(x, y, h.TowerButtonBounds[i]) {
			return true
		}
	}
	if h.TowerInfoOpen {
		panelX := int(float64(h.screenWidth) - 260*h.contentScale)
		if x >= panelX {
			return true
		}
	}
	return false
}

func (h *HUD) IsPointOnHUD(x, y int) bool {
	if h.isPointOnAnyHUD(x, y) {
		return true
	}
	// Bottom-right info panel area (tower tooltip)
	if h.showTooltip {
		sc := h.contentScale
		panelL := int(float64(h.screenWidth) - (bottomPanelMargin+infoPanelWidth)*sc)
		panelR := int(float64(h.screenWidth) - bottomPanelMargin*sc)
		panelB := int(float64(h.screenHeight) - bottomPanelMargin*sc)
		panelH := int(120 * sc)
		panelT := panelB - panelH
		if x >= panelL && x < panelR && y >= panelT && y < panelB {
			return true
		}
	}
	// Bottom-right info panel area (road tooltip)
	if h.showRoadTooltip {
		sc := h.contentScale
		panelL := int(float64(h.screenWidth) - (bottomPanelMargin+infoPanelWidth)*sc)
		panelR := int(float64(h.screenWidth) - bottomPanelMargin*sc)
		panelB := int(float64(h.screenHeight) - bottomPanelMargin*sc)
		panelH := int(100 * sc)
		panelT := panelB - panelH
		if x >= panelL && x < panelR && y >= panelT && y < panelB {
			return true
		}
	}
	// Bottom-right info panel area (enemy tooltip)
	if h.showEnemyTooltip {
		sc := h.contentScale
		panelL := int(float64(h.screenWidth) - (bottomPanelMargin+infoPanelWidth)*sc)
		panelR := int(float64(h.screenWidth) - bottomPanelMargin*sc)
		panelB := int(float64(h.screenHeight) - bottomPanelMargin*sc)
		panelH := int(110 * sc)
		panelT := panelB - panelH
		if x >= panelL && x < panelR && y >= panelT && y < panelB {
			return true
		}
	}
	return false
}

func (h *HUD) SetPlacementMode(mode bool) {
	h.PlacementMode = mode
}

func (h *HUD) SetGrid(g *grid.Grid) {
	h.grid = g
}

func (h *HUD) SetEnemies(enemies []*entities.Enemy) {
	h.enemies = enemies
}

func (h *HUD) SetWave(w *wave.Wave) {
	h.wave = w
}

func (h *HUD) SetLevel(level int, name string) {
	h.currentLevel = level
	h.levelName = name
}

func (h *HUD) SetMaxCouples(max int) {
	h.maxCouples = max
}

func UpgradeCost(tt entities.TowerType, level int) int {
	baseCost := entities.GetTowerCost(tt)
	switch level {
	case 1:
		return int(float64(baseCost) * 0.6)
	case 2:
		return int(float64(baseCost) * 1.2)
	case 3:
		return int(float64(baseCost) * 2.0)
	}
	return 0
}
