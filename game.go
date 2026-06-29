package main

import (
	"anticupid/camera"
	"anticupid/data"
	"anticupid/entities"
	"anticupid/grid"
	"anticupid/levels"
	"anticupid/logger"
	"anticupid/path"
	"anticupid/player"
	"anticupid/road"
	"anticupid/towerslots"
	"anticupid/ui/hud"
	"anticupid/wave"
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"math"
	mathrand "math/rand"
	"math/rand/v2"
	"sort"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	opentype "golang.org/x/image/font/opentype"
	truetype "golang.org/x/image/font/opentype"
)

const (
	DefaultScreenWidth  = 800
	DefaultScreenHeight = 600
	GridCols     = 16
	GridRows     = 9
	CellSize     = 128

	// Base resolution for UI screen design (16:9)
	UIBaseWidth  = 1280.0
	UIBaseHeight = 720.0
)

//go:embed sprites
var spritesFS embed.FS

//go:embed ends.png
var endsPNGData []byte

type spriteSet struct {
	leg        *ebiten.Image
	arm        *ebiten.Image
	torso      *ebiten.Image
	headMale   *ebiten.Image
	headFemale *ebiten.Image
}

var spriteCache map[string]*spriteSet

func loadSpritePart(typeName, part string) *ebiten.Image {
	data, err := spritesFS.ReadFile("sprites/" + typeName + "_" + part + ".png")
	if err != nil {
		data, err = spritesFS.ReadFile("sprites/normis_" + part + ".png")
		if err != nil {
			log.Fatal("missing sprite " + typeName + "_" + part + ".png and normis fallback:", err)
		}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		log.Fatal("decoding sprite:", err)
	}
	return ebiten.NewImageFromImage(img)
}

func getSprites(typeName string) *spriteSet {
	if spriteCache == nil {
		spriteCache = make(map[string]*spriteSet)
	}
	if s, ok := spriteCache[typeName]; ok {
		return s
	}
	s := &spriteSet{
		leg:        loadSpritePart(typeName, "leg"),
		arm:        loadSpritePart(typeName, "arm"),
		torso:      loadSpritePart(typeName, "torso"),
		headMale:   loadSpritePart(typeName, "hed_male"),
		headFemale: loadSpritePart(typeName, "hed_female"),
	}
	spriteCache[typeName] = s
	return s
}

func enemyTypeName(et entities.EnemyType) string {
	names := []string{"normis", "business", "extrovert", "stalker", "rich", "celebrity", "lovemonster"}
	i := int(et)
	if i < 0 || i >= len(names) {
		return "normis"
	}
	return names[i]
}

const charScale = 0.1 // 1 sprite-pixel = 0.1 world-pixels at zoom=1

// drawCharacterPart renders one body-part sprite with pivot and offset in sprite-pixel space.
// sizeMult scales the entire part (1.0 = normal).
func drawCharacterPart(screen *ebiten.Image, img *ebiten.Image, cx, cy, zoom float64, mirror bool, pivotX, pivotY, offsetX, offsetY, angle, alpha, sizeMult float64) {
	s := charScale * zoom * sizeMult
	wx := cx + offsetX*charScale*zoom
	wy := cy + offsetY*charScale*zoom
	if mirror {
		wx = cx - offsetX*charScale*zoom
	}
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(alpha))
	op.GeoM.Translate(-pivotX, -pivotY)
	op.GeoM.Scale(s, s)
	if angle != 0 {
		op.GeoM.Rotate(angle)
	}
	if mirror {
		op.GeoM.Scale(-1, 1)
	}
	op.GeoM.Translate(wx, wy)
	screen.DrawImage(img, op)
}

// drawEnemyShape renders an articulated figure from sprites.
func (g *Game) drawEnemyShape(screen *ebiten.Image, cx, cy, zoom float64, enemy *entities.Enemy, alpha float64) {
	s := getSprites(enemyTypeName(enemy.EnemyType()))
	phase := enemy.WalkPhase()
	mirror := !enemy.FacingRight()
	rf := float64(enemy.Stats().Radius * zoom)

	// Wobble
	cx += math.Sin(phase*2) * rf * 0.12

	isBoss := enemy.EnemyType() == entities.TypeLoveMonster
	sm := 1.0
	if isBoss {
		sm = 1.8
	}

	headImg := s.headMale
	if enemy.Gender() == entities.Female {
		headImg = s.headFemale
	}

	legPivotX := float64(s.leg.Bounds().Dx()) / 2
	legAngle := math.Sin(phase) * 0.35

	if isBoss {
		// LoveMonster: tentacles first (behind everything)
		numTentacles := 8
		armPivotX := float64(s.arm.Bounds().Dx()) / 2
		for i := 0; i < numTentacles; i++ {
			fi := float64(i)
			angleOff := fi * 1.137
			freq := 0.7 + fi*0.3
			tentAngle := math.Sin(phase*freq+angleOff)*0.5 + math.Sin(phase*0.5+angleOff*2.7)*0.3
			tentX := math.Sin(angleOff*2.1) * 50 * sm
			tentY := math.Cos(angleOff*1.7) * 40 * sm
			tentMirror := mirror
			if i%2 == 1 {
				tentMirror = !mirror
			}
			drawCharacterPart(screen, s.arm, cx, cy, zoom, tentMirror, armPivotX, 0, tentX, tentY, tentAngle, alpha, sm)
		}
	}

	legOff := 25 * sm
	hipY := 75 * sm
	drawCharacterPart(screen, s.leg, cx, cy, zoom, mirror, legPivotX, 0, -legOff, hipY, legAngle, alpha, sm)
	drawCharacterPart(screen, s.leg, cx, cy, zoom, mirror, legPivotX, 0, legOff, hipY, -legAngle, alpha, sm)
	drawCharacterPart(screen, s.torso, cx, cy, zoom, mirror,
		float64(s.torso.Bounds().Dx())/2, float64(s.torso.Bounds().Dy())/2,
		0, 0, 0, alpha, sm)

	armY := -75 * sm
	drawCharacterPart(screen, s.arm, cx, cy, zoom, mirror,
		float64(s.arm.Bounds().Dx())/2, 0, 0, armY, math.Sin(phase+math.Pi)*0.2, alpha, sm)

	if isBoss {
		armPivotX := float64(s.arm.Bounds().Dx()) / 2
		for i := 0; i < 4; i++ {
			fi := float64(i) + 0.5
			angleOff := fi * 1.137
			freq := 0.7 + fi*0.3
			tentAngle := math.Sin(phase*freq+angleOff)*0.5 + math.Sin(phase*0.5+angleOff*2.7)*0.3
			tentX := math.Sin(angleOff*2.1) * 55 * sm
			tentY := math.Cos(angleOff*1.7) * 45 * sm
			tentMirror := mirror
			if i%2 == 0 {
				tentMirror = !mirror
			}
			drawCharacterPart(screen, s.arm, cx, cy, zoom, tentMirror, armPivotX, 0, tentX, tentY, tentAngle, alpha, sm)
		}
	}

	headY := -80 * sm
	drawCharacterPart(screen, headImg, cx, cy, zoom, mirror,
		float64(headImg.Bounds().Dx())/2, float64(headImg.Bounds().Dy()),
		0, headY, 0, alpha, sm)
}

// Game represents the main game state
type Game struct {
	camera         *camera.Camera
	grid           *grid.Grid
	roadCells      []road.RoadCell
	pathLeft       *path.Path
	pathRight      *path.Path
	midpoint       path.Vector2D
	player         *player.Player
	men            []*entities.Enemy
	women          []*entities.Enemy
	towers         []*entities.Tower
	bullets        []*entities.Bullet
	coupleEffects  []*entities.CoupleEffect
	currentWave    *wave.Wave
	waveNumber     int
	frameCount     int
	gameTime       float64
	state          GameState
	screenWidth    float64
	screenHeight   float64
	gameOver       bool
	exitRequested  bool
	mainMenu       *Menu
	settingsMenu   *SettingsMenu
	clickCooldown  int // Prevents accidental clicks after state change
	placedThisFrame bool // Prevents multi-tick placement at speed > 1
	lastState      GameState // Track state changes
	menuParticles     []*HeartParticle
	menuParticleTime  float64
	emojiFont           font.Face
	fontFace            font.Face
	titleFont           font.Face
	hud                 *hud.HUD // UI overlay layer
	slotManager         *towerslots.SlotManager
	gameLog             *logger.GameLog

	// HUD font scale tracking
	hudFontScale float64

	// Razmer base design for game over
	gameOverScale   float64
	gameOverOffsetY float64
	gameOverTitleFont font.Face
	gameOverFontFace  font.Face

	victoryScale   float64
	victoryOffsetY float64
	victoryTitleFont font.Face
	victoryFontFace  font.Face

	lvlSelContentScale   float64
	lvlSelOffsetX        float64
	lvlSelOffsetY        float64
	lvlSelTitleFont      font.Face
	lvlSelFontFace       font.Face
	lvlSelScrollY        float64

	// Level system
	currentLevel  *levels.LevelDef
	levelWaveIdx  int
	allLevels     []*levels.LevelDef
	levelStars    map[int]int
	maxCouples    int

	speedMultiplier     float64
	lastSpeedMultiplier float64
	explosions          []ExplosionVFX
	lightningArcs       []LightningArc

	// Intro sequence
	introTimer        float64
	introLoaded       bool
	introSkip         bool
	endsImage         *ebiten.Image
	introRevealFont   font.Face
}

// ExplosionVFX is a visual explosion effect.
type ExplosionVFX struct {
	pos        path.Vector2D
	timer      float64
	duration   float64
	sourceType entities.TowerType
	offsetX    float64
	offsetY    float64
	smoke      bool
	spawnDelay float64
}

// LightningArc is a visual zigzag between two points.
type LightningArc struct {
	from       path.Vector2D
	to         path.Vector2D
	timer      float64
	duration   float64
}

// NewGame creates a new game
func NewGame() *Game {
	g := grid.NewGrid(GridCols, GridRows, CellSize)

	_, _, worldW, worldH := g.Bounds()
	cam := camera.NewCamera(worldW, worldH, DefaultScreenWidth, DefaultScreenHeight)

	if err := data.LoadEnemies("data/enemies.json"); err != nil {
		log.Fatal("loading enemies.json: ", err)
	}
	if err := data.LoadTowers("data/towers.json"); err != nil {
		log.Fatal("loading towers.json: ", err)
	}
	if err := data.LoadTerrains("data/terrains.json"); err != nil {
		log.Fatal("loading terrains.json: ", err)
	}
	allLevels, err := data.LoadLevels("data/levels")
	if err != nil {
		log.Fatal("loading levels: ", err)
	}
	levelStars := LoadProgress()

	game := &Game{
		camera:        cam,
		grid:          g,
		roadCells:     make([]road.RoadCell, 0),
		pathLeft:      path.NewPath(),
		pathRight:     path.NewPath(),
		player:        player.NewPlayer(),
		men:           make([]*entities.Enemy, 0),
		women:         make([]*entities.Enemy, 0),
		towers:        make([]*entities.Tower, 0),
		bullets:       make([]*entities.Bullet, 0),
		coupleEffects: make([]*entities.CoupleEffect, 0),
		currentWave:   nil,
		waveNumber:    0,
		levelWaveIdx:  0,
		frameCount:    0,
		state:         StateIntro,
		screenWidth:   DefaultScreenWidth,
		screenHeight:  DefaultScreenHeight,
		gameOver:      false,
		clickCooldown: 0,
		lastState:     -1,
		allLevels:       allLevels,
		levelStars:      levelStars,
		speedMultiplier:     1.0,
		lastSpeedMultiplier: 1.0,
	}

	// Load ends.png for intro sequence
	if img, _, err := image.Decode(bytes.NewReader(endsPNGData)); err == nil {
		game.endsImage = ebiten.NewImageFromImage(img)
	}
	game.mainMenu = NewMenu(game)
	game.settingsMenu = NewSettingsMenu(game)
	game.createMenuParticles(15)

	// Load emoji font
	if fontData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
		if opentypeFont, err := opentype.Parse(fontData); err == nil {
			game.emojiFont, _ = opentype.NewFace(opentypeFont, &opentype.FaceOptions{
				Size: 20,
				DPI:  72,
			})
			verifyEmojiGlyphs(game.emojiFont, []rune{'❤', '⚡', '💔', '🔒', '📊', '▶', '⏸', '💰', '🌊', '❎', '⏩', '📺', '🐈', '📱', '🏷', '👅', '😟', '💣', '💥'})
		}
	}

	// Load UI font
	if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
		if ttFont, err := truetype.Parse(fontData); err == nil {
			game.fontFace, _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size: 20,
				DPI:  72,
			})
			game.titleFont, _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size: 42,
				DPI:  72,
			})
			game.introRevealFont, _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size: 64,
				DPI:  72,
			})
		}
	}
	if game.fontFace == nil {
		log.Println("NotoSansJP-Regular.ttf not loaded — UI text may not render correctly")
	}

	// Initialize HUD after fonts are loaded
	game.hud = hud.NewHUD(game.player, game.currentWave, game.camera,
		int(DefaultScreenWidth), int(DefaultScreenHeight))
	if game.fontFace != nil {
		hud.SetFont(game.fontFace)
	}
	if game.emojiFont != nil {
		hud.SetEmojiFont(game.emojiFont)
	}

	return game
}

// Update handles game logic
func (g *Game) Update() error {
	if g.exitRequested {
		return ebiten.Termination
	}

	// Track state changes for click cooldown
	if g.lastState != g.state {
		g.clickCooldown = 30
		g.lastState = g.state
	}

	if g.clickCooldown > 0 {
		g.clickCooldown--
	}

	switch g.state {
	case StateIntro:
		return g.updateIntro()
	case StateMenu:
		g.updateMenuParticles()
		return g.mainMenu.Update()
	case StateSettings:
		g.updateMenuParticles()
		return g.settingsMenu.Update()
	case StatePlaying:
		return g.updateGame()
	case StateGameOver:
		return g.updateGameOver()
	case StateLevelSelect:
		g.updateMenuParticles()
		return g.updateLevelSelect()
	case StateLevelComplete:
		return g.updateLevelComplete()
	case StateVictory:
		return g.updateVictory()
	}
	return nil
}

// startLevel initializes a level for play
func (g *Game) startLevel(level *levels.LevelDef) {
	if err := levels.ValidateRoadLayout(level.RoadLayout); err != nil {
		log.Fatalf("level %d (%s) road layout invalid: %v", level.Number, level.Name, err)
	}

	g.currentLevel = level
	g.levelWaveIdx = 0

	if g.gameLog != nil {
		g.gameLog.Close()
	}
	var err error
	g.gameLog, err = logger.New(level)
	if err != nil {
		log.Printf("logger: %v", err)
		g.gameLog = nil
	}

	// Set up road and terrain from level layout
	g.grid.ClearRoads()
	for row := 0; row < GridRows; row++ {
		for col := 0; col < GridCols; col++ {
			g.grid.SetCell(col, row, grid.CellGrass)
		}
	}
	for col := 0; col < GridCols; col++ {
		for row := 0; row < GridRows; row++ {
			ct := grid.CellType(level.RoadLayout[col][row])
			if ct != grid.CellGrass && !ct.IsRoadCell() {
				g.grid.SetCell(col, row, ct)
			}
		}
	}
	cellCoords := levels.LayoutToGridCells(level.RoadLayout)
	g.roadCells = make([]road.RoadCell, len(cellCoords))
	for i, c := range cellCoords {
		terrain := grid.CellType(level.RoadLayout[c[0]][c[1]])
		if !terrain.IsRoadCell() {
			terrain = grid.CellNormalRoad
		}
		g.grid.SetCell(c[0], c[1], terrain)
		g.roadCells[i] = road.RoadCell{
			Col:     c[0],
			Row:     c[1],
			Terrain: terrain,
		}
	}
	// Set connections for road cells
	roadSet := make(map[[2]int]bool)
	for _, rc := range g.roadCells {
		roadSet[[2]int{rc.Col, rc.Row}] = true
	}
	for i := range g.roadCells {
		dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
		for j, d := range dirs {
			if roadSet[[2]int{g.roadCells[i].Col + d[0], g.roadCells[i].Row + d[1]}] {
				g.roadCells[i].Connects[j] = true
			}
		}
	}

	// Add entry and exit cells as real road cells offscreen
	cellsWithExtras := g.roadCells
	if len(g.roadCells) >= 2 {
		entryCol := g.roadCells[0].Col - (g.roadCells[1].Col - g.roadCells[0].Col)
		entryRow := g.roadCells[0].Row - (g.roadCells[1].Row - g.roadCells[0].Row)
		entryCell := road.RoadCell{Col: entryCol, Row: entryRow, Terrain: grid.CellNormalRoad}

		last := g.roadCells[len(g.roadCells)-1]
		prev := g.roadCells[len(g.roadCells)-2]
		exitCol := last.Col + (last.Col - prev.Col)
		exitRow := last.Row + (last.Row - prev.Row)
		exitCell := road.RoadCell{Col: exitCol, Row: exitRow, Terrain: grid.CellNormalRoad}

		cellsWithExtras = make([]road.RoadCell, 0, len(g.roadCells)+2)
		cellsWithExtras = append(cellsWithExtras, entryCell)
		cellsWithExtras = append(cellsWithExtras, g.roadCells...)
		cellsWithExtras = append(cellsWithExtras, exitCell)
	}

	// Create paths
	leftPath := path.PathFromRoadCells(cellsWithExtras, CellSize)
	g.pathLeft = leftPath
	g.pathRight = leftPath.Reversed()

	g.midpoint = g.pathLeft.Midpoint()

	g.slotManager = towerslots.NewSlotManager(g.grid, g.roadCells)

	// Calculate max possible couples
	totalM, totalF := 0, 0
	for _, wDef := range level.Waves {
		for _, batch := range wDef.Batches {
			totalM += batch.MenCount
			totalF += batch.WomenCount
		}
	}
	if totalM < totalF {
		g.maxCouples = totalM
	} else {
		g.maxCouples = totalF
	}

	// Reset game state
	g.player = player.NewPlayerWithMoney(level.StartMoney)
	g.men = make([]*entities.Enemy, 0)
	g.women = make([]*entities.Enemy, 0)
	g.towers = make([]*entities.Tower, 0)
	g.bullets = make([]*entities.Bullet, 0)
	g.coupleEffects = make([]*entities.CoupleEffect, 0)

	for _, pt := range level.PreplacedTowers {
		g.placePreplaced(pt)
	}
	g.waveNumber = 1
	g.frameCount = 0
	g.gameTime = 0
	g.gameOver = false
	g.placedThisFrame = false
	g.levelWaveIdx = 0

	// Deterministic RNG for enemy positions
	entities.RNG = mathrand.New(mathrand.NewSource(int64(level.Number)))
	if g.gameLog != nil {
		g.gameLog.SetSeed(int64(level.Number))
	}

	// Load first wave
	g.loadCurrentWave()

	// Camera
	g.camera.SetMaxField()
	g.camera.Clamp()

	// Recreate HUD
	g.initHUD()
	if g.hud != nil {
		g.hud.SetGrid(g.grid)
		g.hud.SetLevel(level.Number, level.Name)
		g.hud.SetMaxCouples(g.maxCouples)
		g.hud.SetAvailableTowers(level.AvailableTowers)
	}

	if g.gameLog != nil {
		g.gameLog.StateLine(0, g.waveNumber, 0, level.StartMoney, 0)
	}
	g.state = StatePlaying
}

func (g *Game) loadCurrentWave() {
	if g.currentLevel == nil || g.levelWaveIdx >= len(g.currentLevel.Waves) {
		return
	}
	wDef := g.currentLevel.Waves[g.levelWaveIdx]
	batches := make([]wave.SpawnBatch, len(wDef.Batches))
	for i, b := range wDef.Batches {
		batches[i] = wave.SpawnBatch{
			MenCount:   b.MenCount,
			WomenCount: b.WomenCount,
			PauseAfter: b.PauseAfter,
			EnemyType:  b.EnemyType,
		}
	}
	g.currentWave = wave.NewWave(g.levelWaveIdx+1, g.pathLeft, g.pathRight, batches)
	if g.hud != nil {
		g.hud.SetWave(g.currentWave)
	}
	if g.gameLog != nil {
		total := 0
		for _, b := range batches {
			total += b.MenCount + b.WomenCount
		}
		g.gameLog.WaveStart(g.waveNumber, len(batches), total)
	}
}

// updateGame handles the playing state
func (g *Game) updateGame() error {
	if g.gameOver {
		g.state = StateGameOver
		return nil
	}

	// Pass current enemies to HUD for hover detection
	if g.hud != nil {
		all := make([]*entities.Enemy, 0, len(g.men)+len(g.women))
		all = append(all, g.men...)
		all = append(all, g.women...)
		g.hud.SetEnemies(all)
	}

	// Handle HUD input first
	if g.hud != nil {
		hud.SetFrameCount(float64(g.frameCount))
		exitClicked := g.hud.Update()

		// If placement mode was just entered, cancel any in-progress camera drag
		if g.hud.PlacementMode {
			g.camera.CancelDrag()
		}

		g.speedMultiplier = g.hud.SpeedMultiplier
		if g.speedMultiplier != g.lastSpeedMultiplier && g.gameLog != nil {
			g.gameLog.SpeedChanged(g.speedMultiplier)
			g.lastSpeedMultiplier = g.speedMultiplier
		}
		if exitClicked {
			g.returnToMenu()
			return nil
		}
	}

	// Update camera only when NOT in placement mode
	if g.hud == nil || !g.hud.PlacementMode {
		if err := g.camera.Update(); err != nil {
			return err
		}
	}

	g.frameCount++
	g.placedThisFrame = false

	// Handle tower placement even during pause
	if g.hud != nil && g.hud.PlacementMode {
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && g.clickCooldown == 0 && !g.placedThisFrame {
			mx, my := ebiten.CursorPosition()
			if !g.hud.IsPointOnHUD(mx, my) {
				g.handleTowerPlacement()
			}
		}
	}

	steps := int(g.speedMultiplier)
	if steps < 1 {
		return nil
	}
	dt := 1.0 / 60.0

	for i := 0; i < steps; i++ {
		g.gameTime += 1.0 / 60.0
		if g.tickGame(dt) {
			return nil
		}
	}
	return nil
}

// tickGame runs a single physics step. Returns true if game is over or level complete.
func (g *Game) tickGame(dt float64) bool {

	// Spawn enemies from current wave
	if g.currentWave != nil {
		spawned := g.currentWave.Update(dt)
		for _, e := range spawned {
			if e == nil {
				continue
			}
			if e.Gender() == entities.Male {
				g.men = append(g.men, e)
			} else {
				g.women = append(g.women, e)
			}
		}
	}

	// Compute midpoint once per frame for tower targeting
	g.midpoint = g.pathLeft.Midpoint()

	// Update men (L->R) with wobble
	for _, enemy := range g.men {
		if !enemy.IsActive() && !enemy.IsAnimating() {
			continue
		}
		enemy.Update(dt)
	}

	// Update women (R->L) with wobble
	for _, enemy := range g.women {
		if !enemy.IsActive() && !enemy.IsAnimating() {
			continue
		}
		enemy.Update(dt)
	}

	// Gender attraction: nudge opposite-gender enemies toward each other
	// Also attracts deathCharged ghosts so they visually close in before exploding
	for _, man := range g.men {
		if !man.IsActive() && !man.IsDeathCharged() {
			continue
		}
		mStats := man.Stats()
		mPos := man.Position()
		mCenter := man.Center()
		for _, woman := range g.women {
			if !woman.IsActive() && !woman.IsDeathCharged() {
				continue
			}
			wStats := woman.Stats()
			wPos := woman.Position()
			wCenter := woman.Center()

			// Use center-to-center (path) distance so enemies on opposite
			// sides of the road still attract when at the same path position.
			cDx := wCenter.X - mCenter.X
			cDy := wCenter.Y - mCenter.Y
			centerD := math.Sqrt(cDx*cDx + cDy*cDy)

			detectR := mStats.AttractRadius
			if wStats.AttractRadius > detectR {
				detectR = wStats.AttractRadius
			}
			if centerD >= detectR {
				continue
			}

			baseStrength := (detectR - centerD) / detectR * 400
			manSpeed := entities.EffectiveSpeedModifier(man.GetEffects())
			womanSpeed := entities.EffectiveSpeedModifier(woman.GetEffects())
			man.NudgeToward(wPos, baseStrength*mStats.AttractMult*manSpeed, dt)
			woman.NudgeToward(mPos, baseStrength*wStats.AttractMult*womanSpeed, dt)

			// Mutual slowdown: gives attraction force time to close the gap
			man.SetMutualSlow(0.2)
			woman.SetMutualSlow(0.2)
		}
	}

	// Clamp all enemies to road bounds
	for _, enemy := range g.men {
		if !enemy.IsActive() {
			continue
		}
		enemy.ClampToRoad()
	}
	for _, enemy := range g.women {
		if !enemy.IsActive() {
			continue
		}
		enemy.ClampToRoad()
	}

	// Hard boundary: enemies MUST stay within road cells
	g.clampEnemiesToRoadCells(g.men)
	g.clampEnemiesToRoadCells(g.women)

	// Apply terrain effects (immunity, retreat clearing)
	allEnemies := append(g.men, g.women...)
	for _, enemy := range allEnemies {
		if !enemy.IsActive() {
			continue
		}
		g.applyTerrainEffects(enemy)
	}

	// Death rumored explosions: Strife-killed Rumored enemies explode immediately
	for _, enemy := range allEnemies {
		if enemy.ShouldExplodeNow() {
			enemy.MarkExploded()
			pos := enemy.Position()
			for _, e2 := range allEnemies {
				if !e2.IsActive() || e2 == enemy {
					continue
				}
				dx := e2.Position().X - pos.X
				dy := e2.Position().Y - pos.Y
				if math.Sqrt(dx*dx+dy*dy) <= 80 {
					e2.TakeDamage(300, entities.CatStrife, pos.X, pos.Y)
				}
			}
		}
	}

	// Charged ghost explosion: Jealous Jolt-killed enemies (ghosts) explode on contact with opposite gender
	{
		for _, ghost := range allEnemies {
			if !ghost.IsDeathCharged() {
				continue
			}
			ghostGender := ghost.Gender()
			ghostCenter := ghost.Center()
			for _, e2 := range allEnemies {
				if !e2.IsActive() || e2 == ghost || e2.Gender() == ghostGender {
					continue
				}
				cDx := e2.Center().X - ghostCenter.X
				cDy := e2.Center().Y - ghostCenter.Y
				if math.Sqrt(cDx*cDx+cDy*cDy) <= entities.CoupleRadius {
					gPos := ghost.Position()
					e2Pos := e2.Position()
					midX := (gPos.X + e2Pos.X) / 2
					midY := (gPos.Y + e2Pos.Y) / 2

					// Instant kill the trigger enemy (one target)
					if e2.EnemyType() != entities.TypeLoveMonster {
						e2.SetActive(false)
					} else {
						e2.TakeDamage(500, entities.CatStrife, midX, midY)
					}

					// Other enemies in radius take damage
					for _, e3 := range allEnemies {
						if !e3.IsActive() || e3 == ghost || e3 == e2 {
							continue
						}
						dax := e3.Position().X - midX
						day := e3.Position().Y - midY
						if math.Sqrt(dax*dax+day*day) <= 80 {
							e3.TakeDamage(300, entities.CatStrife, midX, midY)
						}
					}

					ghost.SetActive(false)
					ghost.MarkExploded()

					// Bomb-style animation, scaled 3x
					g.explosions = append(g.explosions, ExplosionVFX{
						pos:        path.Vector2D{X: midX, Y: midY},
						timer:      0.2,
						duration:   0.2,
						sourceType: entities.TypeJealousJolt,
					})
					for i := 0; i < 3; i++ {
						delay := 0.15 + float64(i)*0.12
						angle := float64(i)*2.0*math.Pi/3 + math.Pi/6
						ox := math.Cos(angle) * 3.0
						oy := math.Sin(angle) * 3.0
						g.explosions = append(g.explosions, ExplosionVFX{
							pos:        path.Vector2D{X: midX, Y: midY},
							timer:      0.6,
							duration:   0.6,
							spawnDelay: delay,
							sourceType: entities.TypeJealousJolt,
							offsetX:    ox,
							offsetY:    oy,
							smoke:      true,
						})
					}
					break
				}
			}
		}
	}

	// Couple collision detection — heart added per couple
	pairs := entities.FindPairs(g.men, g.women)
	for _, pair := range pairs {
		manLM := pair.Man.EnemyType() == entities.TypeLoveMonster
		womanLM := pair.Woman.EnemyType() == entities.TypeLoveMonster

		if pair.Man.IsRumored() || pair.Woman.IsRumored() {
			midX := (pair.Man.Position().X + pair.Woman.Position().X) / 2
			midY := (pair.Man.Position().Y + pair.Woman.Position().Y) / 2
			allEnemies := append(g.men, g.women...)
			for _, e := range allEnemies {
				if !e.IsActive() || e == pair.Man || e == pair.Woman {
					continue
				}
				dx := e.Position().X - midX
				dy := e.Position().Y - midY
				if math.Sqrt(dx*dx+dy*dy) <= 80 {
					e.TakeDamage(3, entities.CatStrife, midX, midY)
				}
			}
			pair.Man.SetActive(false)
			pair.Woman.SetActive(false)
			continue
		}

		if manLM && womanLM {
			g.gameOver = true
			return true
		}

		if manLM && !womanLM {
			g.player.AddHeart()
			pair.Woman.SetActive(false)
			continue
		}
		if !manLM && womanLM {
			g.player.AddHeart()
			pair.Man.SetActive(false)
			continue
		}

		hearts := pair.Man.CoupleHearts()
		if pair.Woman.CoupleHearts() > hearts {
			hearts = pair.Woman.CoupleHearts()
		}
		g.player.AddHearts(hearts)
		ce := entities.NewCoupleEffect(pair.Man, pair.Woman, hearts)
		g.coupleEffects = append(g.coupleEffects, ce)
		pair.Man.SetActive(false)
		pair.Woman.SetActive(false)

		extraPair := false
		if g.currentWave != nil {
			extraMan, extraWoman := g.currentWave.NewExtraPair(pair.Man.EnemyType())
			g.men = append(g.men, extraMan)
			g.women = append(g.women, extraWoman)
			extraPair = true
		}
		if g.gameLog != nil {
			g.gameLog.CoupleFormed(hearts, extraPair)
		}
	}

	// Update towers with midpoint priority
	for _, tower := range g.towers {
		allEnemies := append(g.men, g.women...)
		bullets := tower.Update(allEnemies, g.frameCount, g.midpoint, 1.0)
		for _, bullet := range bullets {
			if bullet != nil {
				g.bullets = append(g.bullets, bullet)
			}
		}
		if tower.PendingRewards > 0 {
			g.player.AddMoney(tower.PendingRewards)
			tower.PendingRewards = 0
		}
	}

	// Update bullets
	for _, bullet := range g.bullets {
		if !bullet.IsActive() {
			continue
		}
		wasActive := bullet.IsActive()
		hit := bullet.Update(dt)

		if bullet.GetBulletType() == entities.BulletDrone {
			if wasActive && !bullet.IsActive() {
				if bullet.SourceTower != nil {
					bullet.SourceTower.DroneDeployed = false
				}
			}
			if hit {
				target := bullet.GetTarget()
				if target != nil && target.IsActive() {
					child := entities.NewBullet(bullet.Position(), target, bullet.GetDamage(), entities.BulletHoming, bullet.GetSourceType())
					child.SetSpeed(500)
					g.bullets = append(g.bullets, child)
				}
				if bullet.GetTarget() == nil || !bullet.GetTarget().IsActive() {
					g.retargetDrone(bullet)
				}
				continue
			}
			if bullet.IsActive() {
				if bullet.GetTarget() == nil || !bullet.GetTarget().IsActive() {
					if bullet.DroneRetryCooldown <= 0 {
						g.retargetDrone(bullet)
						bullet.DroneRetryCooldown = 30
					}
					bullet.DroneRetryCooldown--
					if bullet.DroneRetryCooldown < -120 {
						bullet.SetActive(false)
					}
				} else {
					bullet.DroneRetryCooldown = 0
				}
			}
			continue
		}

		if bullet.GetBulletType() == entities.BulletExplosion && hit {
			g.handleExplosion(bullet)
			continue
		}

		if bullet.GetBulletType() == entities.BulletAoECloud && hit {
			g.handleCloudHit(bullet)
			continue
		}

		if bullet.GetSourceType() == entities.TypePrematureBomb && hit {
			g.handleBombExplosion(bullet)
			continue
		}

		if bullet.GetBulletType() == entities.BulletChain && hit {
			target := bullet.GetTarget()
			if target != nil && target.IsActive() {
				g.applyBulletEffect(target, bullet.GetSourceType())
				dmg := g.modifyDamageForGender(bullet.GetDamageRounded(), bullet.GetSourceType(), target.Gender())
			if target.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				g.player.AddMoney(target.Reward())
				if bullet.GetSourceType() == entities.TypeJealousJolt {
					target.SetDeathCharged()
				}
			}
			if bullet.ChainRemaining > 0 {
				g.spawnChainJump(bullet, target)
			}
		}
		continue
	}

	if hit {
		target := bullet.GetTarget()
		if target != nil && target.IsActive() {
			g.applyBulletEffect(target, bullet.GetSourceType())
			dmg := g.modifyDamageForGender(bullet.GetDamageRounded(), bullet.GetSourceType(), target.Gender())
		if target.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				g.player.AddMoney(target.Reward())
				if bullet.GetSourceType() == entities.TypeJealousJolt {
					target.SetDeathCharged()
				}
			}
			}
		}
	}

	// Update couple effects
	for _, ce := range g.coupleEffects {
		ce.Update(dt)
	}

	g.updateExplosions(dt)

	// Leak penalty: enemies reaching the end of the path
	leaked := 0
	for _, e := range g.men {
		if e.ReachedEnd() {
			g.player.AddHeart()
			leaked++
		}
	}
	for _, e := range g.women {
		if e.ReachedEnd() {
			g.player.AddHeart()
			leaked++
		}
	}
	if leaked > 0 && g.gameLog != nil {
		g.gameLog.EnemyLeaked(leaked)
	}

	// Clean up inactive entities
	g.men = g.filterActive(g.men)
	g.women = g.filterActive(g.women)
	g.bullets = g.filterActiveBullets()
	g.coupleEffects = g.filterActiveCoupleEffects()

	// Periodic state logging (every ~5 seconds)
	if g.gameLog != nil && g.frameCount%300 == 0 {
		t := g.gameTime
		g.gameLog.StateLine(t, g.waveNumber, g.player.Hearts(), g.player.Money(), len(g.activeAll()))
		g.gameLog.EnemyDump(g.men, g.women)
		g.gameLog.TowerDump(g.towers)
	}

	// Wave completion check
	if g.currentWave != nil && g.currentWave.IsComplete() && len(g.activeAll()) == 0 {
		if g.gameLog != nil {
			t := g.gameTime
			g.gameLog.StateLine(t, g.waveNumber, g.player.Hearts(), g.player.Money(), 0)
		}
		g.levelWaveIdx++
		if g.levelWaveIdx >= len(g.currentLevel.Waves) {
			// Level complete!
			if g.gameLog != nil {
				t := g.gameTime
				g.gameLog.LevelComplete(t, g.player.Hearts())
			}
			g.saveLevelProgress()
			isLastLevel := g.currentLevel.Number >= len(g.allLevels)
			if isLastLevel {
				g.state = StateVictory
			} else {
				g.state = StateLevelComplete
			}
			return true
		}
		g.waveNumber++
		if g.gameLog != nil {
			t := g.gameTime
			g.gameLog.StateLine(t, g.waveNumber, g.player.Hearts(), g.player.Money(), len(g.activeAll()))
		}
		g.loadCurrentWave()
	}

	// Escape to menu
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.returnToMenu()
		return true
	}

	// Check game over
	if !g.player.IsAlive() {
		g.gameOver = true
		if g.gameLog != nil {
			t := g.gameTime
		g.gameLog.GameOver(t)
		}
	}

	return false
}

func (g *Game) activeAll() []*entities.Enemy {
	var all []*entities.Enemy
	for _, e := range g.men {
		if e.IsActive() {
			all = append(all, e)
		}
	}
	for _, e := range g.women {
		if e.IsActive() {
			all = append(all, e)
		}
	}
	return all
}

// saveLevelProgress persists star rating for completed level
func (g *Game) saveLevelProgress() {
	if g.currentLevel == nil {
		return
	}
	stars := levels.StarRating(g.player.Hearts(), g.maxCouples)
	if existing, ok := g.levelStars[g.currentLevel.Number]; !ok || stars > existing {
		g.levelStars[g.currentLevel.Number] = stars
	}
	SaveProgress(g.levelStars)
}

func (g *Game) updateIntro() error {
	g.introTimer += 1.0 / 60.0

	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsKeyJustPressed(ebiten.KeySpace) || inpututil.IsKeyJustPressed(ebiten.KeyEnter)

	if clicked {
		switch {
		case g.introTimer < 4.0:
			g.introTimer = 4.0
		case g.introTimer < 5.5:
			g.introTimer = 5.5
		case g.introTimer < 7.0:
			g.introTimer = 7.0
		default:
			g.state = StateMenu
			return nil
		}
	}

	if g.introTimer > 10.5 {
		g.state = StateMenu
	}

	return nil
}

func (g *Game) returnToMenu() {
	if g.gameLog != nil {
		g.gameLog.Close()
		g.gameLog = nil
	}
	g.state = StateMenu
	g.currentLevel = nil
	g.currentWave = nil
	g.men = nil
	g.women = nil
}

// repositionGameOver recalculates scale for the Game Over screen
func (g *Game) repositionGameOver() {
	newScale := g.screenWidth / 800.0
	if newScale < 0.01 {
		newScale = 0.01
	}

	g.gameOverOffsetY = g.screenHeight - 600.0*newScale

	if newScale != g.gameOverScale {
		g.gameOverScale = newScale
		if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
			if ttFont, err := truetype.Parse(fontData); err == nil {
				g.gameOverTitleFont , _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    42 * newScale,
					DPI:     72,
				})
				g.gameOverFontFace , _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    20 * newScale,
					DPI:     72,
				})
			}
		}
	}
}

// repositionVictory recalculates scale for the Victory screen
func (g *Game) repositionVictory() {
	newScale := g.screenWidth / 800.0
	if newScale < 0.01 {
		newScale = 0.01
	}

	g.victoryOffsetY = g.screenHeight - 600.0*newScale

	if newScale != g.victoryScale {
		g.victoryScale = newScale
		if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
			if ttFont, err := truetype.Parse(fontData); err == nil {
				g.victoryTitleFont, _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    48 * newScale,
					DPI:     72,
				})
				g.victoryFontFace, _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    20 * newScale,
					DPI:     72,
				})
			}
		}
	}
}

func (g *Game) repositionLevelSelect() {
	newScale := calcContentScale(g.screenWidth, g.screenHeight)
	if newScale < 0.01 {
		newScale = 0.01
	}

	containerW := menuBaseWidth * newScale
	containerH := menuBaseHeight * newScale
	g.lvlSelOffsetX = (g.screenWidth - containerW) / 2
	g.lvlSelOffsetY = (g.screenHeight - containerH) / 2

	if newScale != g.lvlSelContentScale {
		g.lvlSelContentScale = newScale
		if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
			if ttFont, err := truetype.Parse(fontData); err == nil {
				g.lvlSelTitleFont , _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    48 * newScale,
					DPI:     72,
				})
				g.lvlSelFontFace , _ = truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    20 * newScale,
					DPI:     72,
				})
			}
		}
	}
}

func (g *Game) resetLevelSelect() {
	g.lvlSelScrollY = 0
}

// updateGameOver handles the game over state
func (g *Game) updateGameOver() error {
	g.repositionGameOver()

	sc := g.screenWidth / 800.0
	centerX := int(g.screenWidth / 2)
	mx, my := ebiten.CursorPosition()
	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	btnW := int(200 * sc)
	btnH := int(40 * sc)
	btnX := centerX - btnW/2
	btnY := int(g.gameOverOffsetY + 330*sc)

	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH && justPressed {
		if g.currentLevel != nil {
			g.startLevel(g.currentLevel)
		} else {
			g.returnToMenu()
		}
		return nil
	}

	btn2Y := btnY + int(50*sc)
	if mx >= btnX && mx <= btnX+btnW && my >= btn2Y && my <= btn2Y+btnH && justPressed {
		g.returnToMenu()
		return nil
	}

	return nil
}

// updateLevelComplete handles the level complete state
func (g *Game) updateLevelComplete() error {
	g.repositionGameOver()

	sc := g.screenWidth / 800.0
	centerX := int(g.screenWidth / 2)
	isLastLevel := g.currentLevel.Number >= len(g.allLevels)

	mx, my := ebiten.CursorPosition()
	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	// Button: Next Level / Main Menu
	btnW := int(200 * sc)
	btnH := int(40 * sc)
	btnX := centerX - btnW/2
	btnY := int(g.gameOverOffsetY + 430*sc)

	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH && justPressed {
		if !isLastLevel {
			g.startLevel(g.allLevels[g.currentLevel.Number])
		} else {
			if g.gameLog != nil {
				g.gameLog.Close()
				g.gameLog = nil
			}
			g.state = StateMenu
		}
		return nil
	}

	// Button: Level Select
	btn2Y := btnY + int(50*sc)
	if mx >= btnX && mx <= btnX+btnW && my >= btn2Y && my <= btn2Y+btnH && justPressed {
		if g.gameLog != nil {
			g.gameLog.Close()
			g.gameLog = nil
		}
		g.resetLevelSelect()
		g.state = StateLevelSelect
		return nil
	}

	return nil
}

// updateVictory handles the victory state
func (g *Game) updateVictory() error {
	g.repositionVictory()

	sc := g.screenWidth / 800.0
	centerX := int(g.screenWidth / 2)
	mx, my := ebiten.CursorPosition()
	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	btnW := int(200 * sc)
	btnH := int(40 * sc)
	btnX := centerX - btnW/2
	btnY := int(g.victoryOffsetY + 430*sc)

	if mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH && justPressed {
		if g.gameLog != nil {
			g.gameLog.Close()
			g.gameLog = nil
		}
		g.state = StateMenu
		return nil
	}

	return nil
}

// placePreplaced places a tower from the level's pre-placed list (free, before wave start).
func (g *Game) placePreplaced(pt levels.PreplacedTower) {
	if g.slotManager == nil || pt.SlotIndex < 0 || pt.SlotIndex >= len(g.slotManager.Slots) {
		return
	}
	slot := g.slotManager.Slots[pt.SlotIndex]
	if slot.State != towerslots.SlotAvailable {
		return
	}
	ct := g.grid.CellAt(slot.Col, slot.Row)
	if ct == grid.CellQuicksand {
		return
	}
	placed := g.slotManager.PlaceTowerAt(slot.CenterX, slot.CenterY)
	if placed == nil {
		return
	}
	rangeMult := ct.RangeMultiplier()
	tower := entities.NewTowerOfType(slot.CenterX, slot.CenterY, pt.TowerType)
	tower.ApplyRangeMultiplier(rangeMult)
	tower.SetGridCell(slot.Col, slot.Row)
	g.towers = append(g.towers, tower)
}
func (g *Game) resetGame() {
	if len(g.allLevels) > 0 {
		g.startLevel(g.allLevels[0])
	}
}

// initHUD creates/recreates the HUD with current fonts
func (g *Game) initHUD() {
	g.hud = hud.NewHUD(g.player, g.currentWave, g.camera,
		int(g.screenWidth), int(g.screenHeight))

	scale := g.screenWidth / 800.0
	if scale < 0.01 {
		scale = 0.01
	}

	if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
		if ttFont, err := truetype.Parse(fontData); err == nil {
			if f, err := truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size:    20 * scale,
				DPI:     72,
			}); err == nil {
				hud.SetFont(f)
			}
			if cf, err := truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size:    13 * scale,
				DPI:     72,
			}); err == nil {
				hud.SetCardFont(cf)
			}
			if revealf, err := truetype.NewFace(ttFont, &truetype.FaceOptions{
				Size:    64 * scale,
				DPI:     72,
			}); err == nil {
				g.introRevealFont = revealf
			}
		}
	}
	if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
		if opentypeFont, err := opentype.Parse(emojiData); err == nil {
			if emojiFace, err := opentype.NewFace(opentypeFont, &opentype.FaceOptions{
				Size: 20 * scale,
				DPI:  72,
			}); err == nil {
				hud.SetEmojiFont(emojiFace)
			}
			if cardEmojiFace, err := opentype.NewFace(opentypeFont, &opentype.FaceOptions{
				Size: 13 * scale,
				DPI:  72,
			}); err == nil {
				hud.SetCardEmojiFont(cardEmojiFace)
			}
		}
	}
}

// Draw renders the game
func (g *Game) Draw(screen *ebiten.Image) {
	switch g.state {
	case StateIntro:
		g.drawIntro(screen)
	case StateMenu:
		g.mainMenu.Draw(screen)
	case StateSettings:
		g.settingsMenu.Draw(screen)
	case StatePlaying:
		g.drawGame(screen)
	case StateGameOver:
		g.drawGame(screen)
		g.drawGameOver(screen)
	case StateLevelSelect:
		g.drawLevelSelect(screen)
	case StateLevelComplete:
		g.drawGame(screen)
		g.drawLevelComplete(screen)
	case StateVictory:
		g.drawGame(screen)
		g.drawVictory(screen)
	}
}

// drawGame renders the playing state
func (g *Game) drawGame(screen *ebiten.Image) {
	screen.Fill(color.RGBA{R: 20, G: 20, B: 30, A: 255})

	g.drawWorldBorder(screen)
	g.drawTerrainBase(screen)

	road.DrawRoad(screen, g.camera, g.roadCells, CellSize, g.frameCount)

	// Draw towers
	for _, tower := range g.towers {
		g.drawTowerWithCamera(screen, tower)
	}

	// Draw all enemies sorted by Y (perspective: lower Y = further, drawn first)
	{
		all := make([]*entities.Enemy, 0, len(g.men)+len(g.women))
		all = append(all, g.men...)
		all = append(all, g.women...)
		sort.SliceStable(all, func(i, j int) bool {
			return all[i].Position().Y < all[j].Position().Y
		})
		for _, enemy := range all {
			g.drawEnemyWithCamera(screen, enemy)
		}
	}

	// Draw couple effects
	for _, ce := range g.coupleEffects {
		g.drawCoupleEffectWithCamera(screen, ce)
	}

	// Draw bullets
	for _, bullet := range g.bullets {
		g.drawBulletWithCamera(screen, bullet)
	}

	// Draw explosion VFX
	g.drawExplosions(screen)

	// Draw tower placement ghost
	if g.hud != nil && g.hud.PlacementMode {
		g.drawGhostTower(screen)
	}

	// Draw HUD on top
	if g.hud != nil {
		g.hud.Draw(screen)
	}
}

// drawMiniHeart draws a small heart icon
func (g *Game) drawMiniHeart(screen *ebiten.Image, x, y, size float64, col color.RGBA) {
	steps := 20
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps) * math.Pi * 2
		hx := 16 * math.Pow(math.Sin(t), 3)
		hy := -(13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t))

		scaled := size / 32.0
		screenX := x + hx*scaled
		screenY := y + hy*scaled

		vector.DrawFilledRect(
			screen,
			float32(screenX), float32(screenY),
			1, 1,
			col, false,
		)
	}
}

// drawGameOver renders the game over screen
func (g *Game) drawGameOver(screen *ebiten.Image) {
	sc := g.gameOverScale
	offsetY := g.gameOverOffsetY

	// Background gradient
	for y := 0; y < int(g.screenHeight); y += 2 {
		t := float64(y) / g.screenHeight
		r := uint8(40 + t*20)
		gv := uint8(10)
		b := uint8(20 + t*10)
		a := uint8(200 - t*50)
		vector.DrawFilledRect(
			screen, 0, float32(y),
			float32(g.screenWidth), 2,
			color.RGBA{R: r, G: gv, B: b, A: a},
			false,
		)
	}

	// Orbiting hearts
	time := float64(g.frameCount) / 60.0
	for i := 0; i < 8; i++ {
		angle := float64(i) * math.Pi / 4
		radius := (250.0 + math.Sin(time*2+float64(i))*30) * sc
		x := g.screenWidth/2 + math.Cos(angle+time*0.5)*radius
		y := g.screenHeight/2 + math.Sin(angle+time*0.5)*radius
		g.drawMiniHeart(screen, x, y, 15*sc, color.RGBA{R: 255, G: 50, B: 100, A: 180})
	}

	// Title
	centerX := int(400 * sc)
	titleBaseline := int(offsetY + 210*sc)

	titleText := "LOVE IS IN THE AIR"
	titleFont := g.gameOverTitleFont
	if titleFont == nil {
		titleFont = g.titleFont
	}
	if titleFont != nil {
		bounds := text.BoundString(titleFont, titleText)
		textX := centerX - bounds.Dx()/2

		so := int(2 * sc)
		text.Draw(screen, titleText, titleFont, textX+so, titleBaseline+so, color.RGBA{R: 100, G: 20, B: 40, A: 200})
		text.Draw(screen, titleText, titleFont, textX, titleBaseline, color.White)

		if emojiFont := g.emojiFont; emojiFont != nil {
			heartBounds := text.BoundString(emojiFont, "💔")
			heartW := heartBounds.Dx()
			heartSpacing := int(10 * sc)
			heartCol := color.RGBA{R: 255, G: 100, B: 150, A: 255}
			text.Draw(screen, "💔", emojiFont, textX-heartW-heartSpacing, titleBaseline, heartCol)
			text.Draw(screen, "💔", emojiFont, textX+bounds.Dx()+heartSpacing, titleBaseline, heartCol)
		}
	}

	// Buttons
	btnW := int(200 * sc)
	btnH := int(40 * sc)
	btnX := centerX - btnW/2
	btnY := int(offsetY + 330*sc)

	mx, my := ebiten.CursorPosition()

	fontToUse := g.gameOverFontFace
	if fontToUse == nil {
		fontToUse = g.fontFace
	}

	btnHover := mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH
	g.drawButton(screen, btnX, btnY, btnW, btnH, "RESTART", btnHover, fontToUse)

	btn2Y := btnY + int(50*sc)
	btn2Hover := mx >= btnX && mx <= btnX+btnW && my >= btn2Y && my <= btn2Y+btnH
	g.drawButton(screen, btnX, btn2Y, btnW, btnH, "MENU", btn2Hover, fontToUse)

	// Decorative border
	borderMargin := 50.0 * sc
	borderThickness := float32(3.0 * sc)
	borderColor := color.RGBA{R: 255, G: 100, B: 150, A: 150}
	vector.StrokeRect(screen,
		float32(borderMargin), float32(offsetY+borderMargin),
		float32(800.0*sc-borderMargin*2), float32(600.0*sc-borderMargin*2),
		borderThickness, borderColor, false,
	)
}

// drawIntro renders the intro sequence
func (g *Game) drawIntro(screen *ebiten.Image) {
	t := g.introTimer

	// Background gradient (always drawn)
	screen.Fill(color.RGBA{R: 10, G: 8, B: 15, A: 255})
	for y := 0; y < int(g.screenHeight); y += 2 {
		frac := float64(y) / g.screenHeight
		r := uint8(15 + frac*10)
		gv := uint8(10 + frac*5)
		b := uint8(20 + frac*10)
		vector.DrawFilledRect(screen, 0, float32(y), float32(g.screenWidth), 2,
			color.RGBA{R: r, G: gv, B: b, A: 255}, false)
	}

	sc := g.screenWidth / 800.0
	centerX := int(g.screenWidth / 2)

	// Phase 0: paragraph text (0s - 4s)
	if t >= 0 && t < 4.0 {
		alpha := 1.0
		if t < 0.5 {
			alpha = t / 0.5
		} else if t > 3.5 {
			alpha = (4.0 - t) / 0.5
		}
		if alpha > 0 && g.fontFace != nil {
			a := uint8(alpha * 255)
			lines := []string{
				"The warmth has returned, and love-struck couples",
				"lurk around every corner again.",
				"Everything is fragrant and breathes love...",
			}
			lineHeight := int(30 * sc)
			totalH := len(lines) * lineHeight
			startY := int(g.screenHeight/2) - totalH/2
			for i, line := range lines {
				bounds := text.BoundString(g.fontFace, line)
				x := centerX - bounds.Dx()/2
				y := startY + i*lineHeight + bounds.Min.Y + lineHeight/2
				col := color.RGBA{R: 220, G: 210, B: 230, A: a}
				text.Draw(screen, line, g.fontFace, x, y, col)
			}
		}
	}

	// Phase 1-3: word reveal
	wordsAlpha := uint8(255)
	if t >= 4.0 && t < 10.5 {
		// Determine which words are visible
		showTHIS := t >= 4.0
		showENDS := t >= 5.5
		showNOW := t >= 7.0

		// Show ends.png background when NOW appears
		if showNOW && g.endsImage != nil {
			op := &ebiten.DrawImageOptions{}
			iw, ih := float64(g.endsImage.Bounds().Dx()), float64(g.endsImage.Bounds().Dy())
			sx := g.screenWidth / iw
			sy := g.screenHeight / ih
			// Cover the screen
			useScale := sx
			if sy > useScale {
				useScale = sy
			}
			op.GeoM.Scale(useScale, useScale)
			// Center
			op.GeoM.Translate((g.screenWidth-iw*useScale)/2, (g.screenHeight-ih*useScale)/2)

			// Fade in over 0.5s
			fadeAlpha := 1.0
			if t < 7.5 {
				fadeAlpha = (t - 7.0) / 0.5
			}
			op.ColorScale.ScaleAlpha(float32(fadeAlpha))

			screen.DrawImage(g.endsImage, op)
		}

		revealFont := g.introRevealFont
		if revealFont == nil {
			revealFont = g.titleFont
		}
		if revealFont == nil {
			revealFont = g.fontFace
		}
		if revealFont != nil {

			// Build the reveal text
			var revealText string
			if showTHIS {
				revealText = "THIS"
			}
			if showENDS {
				revealText += " ENDS"
			}
			if showNOW {
				revealText += " NOW"
			}

			if len(revealText) > 0 {
				bounds := text.BoundString(revealFont, revealText)
				textX := centerX - bounds.Dx()/2
				textY := int(g.screenHeight*0.28) - bounds.Min.Y + int(bounds.Dy()/2)

				// Shadow
				so := int(4 * sc)
				shadowCol := color.RGBA{R: 0, G: 0, B: 0, A: wordsAlpha / 2}
				text.Draw(screen, revealText, revealFont, textX+so, textY+so, shadowCol)

				// Main text
				textCol := color.RGBA{R: 255, G: 255, B: 255, A: wordsAlpha}
				if showNOW {
					textCol = color.RGBA{R: 255, G: 50, B: 80, A: wordsAlpha}
				}
				text.Draw(screen, revealText, revealFont, textX, textY, textCol)
			}
		}
	}

	// "Click to skip" hint
	if t < 10.5 && g.fontFace != nil {
		bounds := text.BoundString(g.fontFace, "CLICK TO START")
		text.Draw(screen, "CLICK TO START", g.fontFace,
			centerX-bounds.Dx()/2, int(g.screenHeight-30*sc),
			color.RGBA{R: 150, G: 140, B: 160, A: 100})
	}
}

// drawLevelComplete renders the level complete screen
func (g *Game) drawLevelComplete(screen *ebiten.Image) {
	sc := g.gameOverScale
	offsetY := g.gameOverOffsetY

	// Background gradient
	for y := 0; y < int(g.screenHeight); y += 2 {
		t := float64(y) / g.screenHeight
		r := uint8(30 + t*15)
		gv := uint8(40 + t*10)
		b := uint8(20 + t*5)
		a := uint8(200 - t*50)
		vector.DrawFilledRect(
			screen, 0, float32(y),
			float32(g.screenWidth), 2,
			color.RGBA{R: r, G: gv, B: b, A: a},
			false,
		)
	}

	centerX := int(400 * sc)
	titleBaseline := int(offsetY + 210*sc)

	isLastLevel := g.currentLevel.Number >= len(g.allLevels)

	titleText := "LEVEL COMPLETE"
	if isLastLevel {
		titleText = "YOU WIN!"
	}
	titleFont := g.gameOverTitleFont
	if titleFont == nil {
		titleFont = g.titleFont
	}
	if titleFont != nil {
		stars := levels.StarRating(g.player.Hearts(), g.maxCouples)
		bounds := text.BoundString(titleFont, titleText)
		textX := centerX - bounds.Dx()/2

		so := int(2 * sc)
		text.Draw(screen, titleText, titleFont, textX+so, titleBaseline+so, color.RGBA{R: 100, G: 20, B: 40, A: 200})
		text.Draw(screen, titleText, titleFont, textX, titleBaseline, color.White)

		// Stars
		starY := titleBaseline + int(40*sc)
		if g.emojiFont != nil {
			starStr := ""
			for i := 0; i < 3; i++ {
				if i < stars {
					starStr += "💔"
				} else {
					starStr += "  "
				}
			}
			starBounds := text.BoundString(g.emojiFont, starStr)
			text.Draw(screen, starStr, g.emojiFont, centerX-starBounds.Dx()/2, starY, color.RGBA{R: 255, G: 60, B: 80, A: 255})
		}

		// Buttons
		btnW := int(200 * sc)
		btnH := int(40 * sc)
		btnX := centerX - btnW/2
		btnY := int(offsetY + 430*sc)

		mx, my := ebiten.CursorPosition()

		fontToUse := g.gameOverFontFace
		if fontToUse == nil {
			fontToUse = g.fontFace
		}

		// Primary button
		var btnText string
		if isLastLevel {
			btnText = "MAIN MENU"
		} else {
			btnText = "NEXT LEVEL"
		}
		btnHover := mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH
		g.drawButton(screen, btnX, btnY, btnW, btnH, btnText, btnHover, fontToUse)

		// Secondary button
		btn2Y := btnY + int(50*sc)
		btn2Hover := mx >= btnX && mx <= btnX+btnW && my >= btn2Y && my <= btn2Y+btnH
		g.drawButton(screen, btnX, btn2Y, btnW, btnH, "LEVEL SELECT", btn2Hover, fontToUse)
	}
}

// drawVictory renders the victory screen
func (g *Game) drawVictory(screen *ebiten.Image) {
	sc := g.victoryScale
	offsetY := g.victoryOffsetY

	// Background gradient — warm celebratory tones
	for y := 0; y < int(g.screenHeight); y += 2 {
		t := float64(y) / g.screenHeight
		r := uint8(30 + t*30)
		gv := uint8(15 + t*10)
		b := uint8(50 + t*40)
		a := uint8(220 - t*60)
		vector.DrawFilledRect(
			screen, 0, float32(y),
			float32(g.screenWidth), 2,
			color.RGBA{R: r, G: gv, B: b, A: a},
			false,
		)
	}

	centerX := int(400 * sc)
	titleBaseline := int(offsetY + 180*sc)

	titleText := "No Love in my town"
	titleFont := g.victoryTitleFont
	if titleFont == nil {
		titleFont = g.titleFont
	}
	if titleFont != nil {
		bounds := text.BoundString(titleFont, titleText)
		textX := centerX - bounds.Dx()/2

		so := int(3 * sc)
		text.Draw(screen, titleText, titleFont, textX+so, titleBaseline+so, color.RGBA{R: 180, G: 50, B: 120, A: 180})
		text.Draw(screen, titleText, titleFont, textX, titleBaseline, color.RGBA{R: 255, G: 210, B: 230, A: 255})
	}

	// Congratulations subtitle
	subText := "Congratulations! You completed the game!"
	subFont := g.victoryFontFace
	if subFont == nil {
		subFont = g.fontFace
	}
	if subFont != nil {
		subBounds := text.BoundString(subFont, subText)
		subX := centerX - subBounds.Dx()/2
		subY := titleBaseline + int(45*sc)
		text.Draw(screen, subText, subFont, subX, subY, color.RGBA{R: 220, G: 180, B: 240, A: 230})

		// Stats line
		statsStr := fmt.Sprintf("Broken hearts collected: %d", g.player.Hearts())
		statsBounds := text.BoundString(subFont, statsStr)
		statsX := centerX - statsBounds.Dx()/2
		statsY := subY + int(35*sc)
		text.Draw(screen, statsStr, subFont, statsX, statsY, color.RGBA{R: 255, G: 100, B: 150, A: 220})
	}

	// Orbiting broken hearts (more celebratory than game over)
	time := float64(g.frameCount) / 60.0
	for i := 0; i < 12; i++ {
		angle := float64(i) * math.Pi / 6
		radius := (220.0 + math.Sin(time*1.5+float64(i)*1.2)*40) * sc
		x := g.screenWidth/2 + math.Cos(angle+time*0.4)*radius
		y := g.screenHeight/2 + math.Sin(angle+time*0.4)*radius
		g.drawMiniHeart(screen, x, y, 12*sc, color.RGBA{R: 255, G: 80, B: 120, A: 180})
	}

	// Center celebration glow
	glowR := float32(60 + 20*math.Sin(time*2)) * float32(sc)
	glowAlpha := uint8(30 + 20*math.Sin(time*1.5+1))
	vector.DrawFilledCircle(screen,
		float32(g.screenWidth/2), float32(g.screenHeight/2),
		glowR,
		color.RGBA{R: 200, G: 80, B: 150, A: glowAlpha}, false)

	// Button: MAIN MENU
	btnW := int(200 * sc)
	btnH := int(40 * sc)
	btnX := centerX - btnW/2
	btnY := int(offsetY + 430*sc)

	mx, my := ebiten.CursorPosition()

	fontToUse := g.victoryFontFace
	if fontToUse == nil {
		fontToUse = g.fontFace
	}

	btnHover := mx >= btnX && mx <= btnX+btnW && my >= btnY && my <= btnY+btnH
	g.drawButton(screen, btnX, btnY, btnW, btnH, "MAIN MENU", btnHover, fontToUse)

	// Decorative border
	borderMargin := 50.0 * sc
	borderThickness := float32(3.0 * sc)
	borderColor := color.RGBA{R: 200, G: 80, B: 150, A: 150}
	vector.StrokeRect(screen,
		float32(borderMargin), float32(offsetY+borderMargin),
		float32(800.0*sc-borderMargin*2), float32(600.0*sc-borderMargin*2),
		borderThickness, borderColor, false)
}

func (g *Game) drawButton(screen *ebiten.Image, x, y, w, h int, textStr string, hovered bool, f font.Face) {
	bgColor := color.RGBA{R: 40, G: 35, B: 55, A: 200}
	borderColor := color.RGBA{R: 140, G: 65, B: 95, A: 200}
	if hovered {
		bgColor = color.RGBA{R: 60, G: 50, B: 75, A: 220}
		borderColor = color.RGBA{R: 255, G: 110, B: 160, A: 255}
	}
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), bgColor, false)
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 2, borderColor, false)

	if f != nil {
		bounds := text.BoundString(f, textStr)
		tx := x + (w-bounds.Dx())/2
		ty := y + (h-bounds.Dy())/2 - bounds.Min.Y
		text.Draw(screen, textStr, f, tx, ty, color.RGBA{R: 240, G: 235, B: 245, A: 255})
	}
}

func (g *Game) createMenuParticles(count int) {
	for i := 0; i < count; i++ {
		g.menuParticles = append(g.menuParticles, &HeartParticle{
			x:        rand.Float64() * menuBaseWidth,
			y:        rand.Float64() * menuBaseHeight,
			vx:       (rand.Float64() - 0.5) * 0.3,
			vy:       0.4 + rand.Float64()*0.6,
			size:     10 + rand.Float64()*20,
			alpha:    0.15 + rand.Float64()*0.3,
			rotation: rand.Float64() * math.Pi * 2,
			scale:    1,
		})
	}
}

func (g *Game) updateMenuParticles() {
	g.menuParticleTime += 1.0 / 60.0
	for _, p := range g.menuParticles {
		p.x += p.vx
		p.y += p.vy
		p.rotation += 0.01

		if p.splitTimer > 0 {
			p.splitTimer -= 1.0 / 60.0
			p.splitVX += 0.002
		} else {
			p.scale = 1 + math.Sin(g.menuParticleTime*2.5+p.x)*0.12

			midpointY := menuBaseHeight * 0.5
			if p.y > midpointY && p.y-p.vy <= midpointY {
				p.splitTimer = 999
				p.splitVX = 0
			}
		}

		if p.y > menuBaseHeight+80 {
			p.splitTimer = 0
			p.splitVX = 0
			p.y = -20 - rand.Float64()*100
			p.x = rand.Float64() * menuBaseWidth
			p.vx = (rand.Float64() - 0.5) * 0.3
			p.vy = 0.4 + rand.Float64()*0.6
			p.size = 10 + rand.Float64()*20
			p.alpha = 0.15 + rand.Float64()*0.3
		}
	}
}

func (g *Game) drawMenuGradient(screen *ebiten.Image) {
	screenH := g.screenHeight
	screenW := g.screenWidth
	for y := 0; y < int(screenH); y++ {
		t := float64(y) / screenH
		r := uint8(25 + t*20)
		gv := uint8(8 + t*5)
		b := uint8(20 + t*15)
		vector.DrawFilledRect(
			screen, 0, float32(y),
			float32(screenW), 1,
			color.RGBA{R: r, G: gv, B: b, A: 255},
			false,
		)
	}
	for y := 0; y < int(screenH); y += 4 {
		for x := 0; x < int(screenW); x += 4 {
			dx := (float64(x) - screenW/2) / (screenW / 2)
			dy := (float64(y) - screenH/2) / (screenH / 2)
			dist := math.Sqrt(dx*dx + dy*dy)
			alpha := uint8(dist * dist * 0.3 * 255)
			if alpha > 40 {
				alpha = 40
			}
			if alpha > 0 {
				vector.DrawFilledRect(
					screen, float32(x), float32(y), 4, 4,
					color.RGBA{R: 0, G: 0, B: 0, A: alpha},
					false,
				)
			}
		}
	}
}

func (g *Game) drawMenuHearts(screen *ebiten.Image) {
	contentScale := calcContentScale(g.screenWidth, g.screenHeight)
	backgroundScale := calcBackgroundScale(g.screenWidth, g.screenHeight)
	offsetX := (g.screenWidth - menuBaseWidth*backgroundScale) / 2
	offsetY := (g.screenHeight - menuBaseHeight*backgroundScale) / 2

	for _, p := range g.menuParticles {
		alpha := p.alpha + math.Sin(g.menuParticleTime*2.5+p.x)*0.05
		if alpha < 0 {
			alpha = 0
		} else if alpha > 0.5 {
			alpha = 0.5
		}

		heartColor := color.RGBA{
			R: 255,
			G: uint8(150 + math.Sin(g.menuParticleTime+1)*20),
			B: uint8(180 + math.Cos(g.menuParticleTime+1)*20),
			A: uint8(alpha * 200),
		}

		screenX := offsetX + p.x*backgroundScale
		screenY := offsetY + p.y*backgroundScale
		scaledSize := p.size * backgroundScale * p.scale

		if p.splitTimer > 0 {
			splitOff := p.splitVX * scaledSize
			drawHalfHeartStatic(screen, screenX-splitOff, screenY, scaledSize, p.rotation, -1, heartColor)
			drawHalfHeartStatic(screen, screenX+splitOff, screenY, scaledSize, p.rotation, 1, heartColor)
		} else {
			drawHeartStatic(screen, screenX, screenY, scaledSize, p.rotation, heartColor)
		}
	}
	_ = contentScale
}

func drawHeartStatic(screen *ebiten.Image, x, y, size, rotation float64, col color.RGBA) {
	steps := 70
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps) * math.Pi * 2
		hx := 16 * math.Pow(math.Sin(t), 3)
		hy := -(13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t))
		scaled := size / 32.0
		rx := hx*math.Cos(rotation) - hy*math.Sin(rotation)
		ry := hx*math.Sin(rotation) + hy*math.Cos(rotation)
		screenX := x + rx*scaled
		screenY := y + ry*scaled
		pointSize := float32(2.0)
		vector.DrawFilledRect(screen, float32(screenX)-pointSize/2, float32(screenY)-pointSize/2, pointSize, pointSize, col, false)
	}
}

func drawHalfHeartStatic(screen *ebiten.Image, x, y, size, rotation float64, side float64, col color.RGBA) {
	steps := 70
	for i := 0; i < steps; i++ {
		t := float64(i) / float64(steps) * math.Pi * 2
		hx := 16 * math.Pow(math.Sin(t), 3)
		if side*hx < 0 {
			continue
		}
		hy := -(13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t))
		scaled := size / 32.0
		rx := hx*math.Cos(rotation) - hy*math.Sin(rotation)
		ry := hx*math.Sin(rotation) + hy*math.Cos(rotation)
		screenX := x + rx*scaled
		screenY := y + ry*scaled
		pointSize := float32(2.0)
		vector.DrawFilledRect(screen, float32(screenX)-pointSize/2, float32(screenY)-pointSize/2, pointSize, pointSize, col, false)
	}
}

func drawRoundedRectStatic(screen *ebiten.Image, x, y, w, h, radius float32, col color.RGBA) {
	vector.DrawFilledRect(screen, x+radius, y, w-radius*2, h, col, false)
	vector.DrawFilledRect(screen, x, y+radius, w, h-radius*2, col, false)

	cornerSize := int(radius)
	for corner := 0; corner < 4; corner++ {
		cx, cy := int(x), int(y)
		if corner == 1 || corner == 2 {
			cx = int(x + w)
		}
		if corner == 2 || corner == 3 {
			cy = int(y + h)
		}

		for dy := -cornerSize; dy <= cornerSize; dy++ {
			for dx := -cornerSize; dx <= cornerSize; dx++ {
				if dx*dx+dy*dy <= cornerSize*cornerSize {
					px, py := cx+dx, cy+dy
					inQuadrant := false
					if corner == 0 && px <= cx && py <= cy {
						inQuadrant = true
					} else if corner == 1 && px >= cx && py <= cy {
						inQuadrant = true
					} else if corner == 2 && px >= cx && py >= cy {
						inQuadrant = true
					} else if corner == 3 && px <= cx && py >= cy {
						inQuadrant = true
					}
					if inQuadrant {
						vector.DrawFilledRect(screen, float32(px), float32(py), 1, 1, col, false)
					}
				}
			}
		}
	}
}

func drawRoundedRectStrokeStatic(screen *ebiten.Image, x, y, w, h, radius, thickness float32, col color.RGBA) {
	vector.StrokeLine(screen, x+radius, y, x+w-radius, y, thickness, col, false)
	vector.StrokeLine(screen, x+radius, y+h, x+w-radius, y+h, thickness, col, false)
	vector.StrokeLine(screen, x, y+radius, x, y+h-radius, thickness, col, false)
	vector.StrokeLine(screen, x+w, y+radius, x+w, y+h-radius, thickness, col, false)

	cornerSteps := 6
	for corner := 0; corner < 4; corner++ {
		cx, cy := x, y
		if corner == 1 || corner == 2 {
			cx = x + w
		}
		if corner == 2 || corner == 3 {
			cy = y + h
		}

		baseAngle := 0.0
		if corner == 1 {
			baseAngle = math.Pi / 2
		} else if corner == 2 {
			baseAngle = math.Pi
		} else if corner == 3 {
			baseAngle = math.Pi * 1.5
		}

		for i := 0; i < cornerSteps; i++ {
			angle := float64(i) / float64(cornerSteps) * math.Pi / 2
			nextAngle := float64(i+1) / float64(cornerSteps) * math.Pi / 2

			x1 := cx + float32(math.Cos(baseAngle+angle))*radius
			y1 := cy + float32(math.Sin(baseAngle+angle))*radius
			x2 := cx + float32(math.Cos(baseAngle+nextAngle))*radius
			y2 := cy + float32(math.Sin(baseAngle+nextAngle))*radius

			vector.StrokeLine(screen, x1, y1, x2, y2, thickness, col, false)
		}
	}
}

// drawLevelSelect renders the level select screen
func (g *Game) drawLevelSelect(screen *ebiten.Image) {
	g.drawMenuGradient(screen)
	g.drawMenuHearts(screen)

	sc := g.lvlSelContentScale
	if sc < 0.01 {
		sc = 0.01
	}
	offX := g.lvlSelOffsetX
	offY := g.lvlSelOffsetY

	// Title - same position as menu title
	if g.lvlSelTitleFont != nil {
		titleText := "SELECT LEVEL"
		bounds := text.BoundString(g.lvlSelTitleFont, titleText)
		titleX := int(offX + menuBaseWidth/2*sc) - bounds.Dx()/2
		titleY := int(offY + menuBaseHeight*0.2*sc)

		for _, off := range []int{3, 6} {
			so := int(float64(off) * sc)
			text.Draw(screen, titleText, g.lvlSelTitleFont, titleX-so, titleY+so, color.RGBA{R: 255, G: 100, B: 150, A: 60})
			text.Draw(screen, titleText, g.lvlSelTitleFont, titleX+so, titleY+so, color.RGBA{R: 255, G: 100, B: 150, A: 60})
		}
		text.Draw(screen, titleText, g.lvlSelTitleFont, titleX+int(2*sc), titleY+int(2*sc), color.RGBA{R: 100, G: 50, B: 80, A: 200})
		text.Draw(screen, titleText, g.lvlSelTitleFont, titleX, titleY, color.RGBA{R: 255, G: 200, B: 220, A: 255})
	}

	mx, my := ebiten.CursorPosition()

	baseRowW := 500.0
	baseRowH := 50.0
	baseRowGap := 12.0
	baseStartY := menuBaseHeight * 0.35

	rowW := int(baseRowW * sc)
	rowH := int(baseRowH * sc)
	rowGap := int(baseRowGap * sc)
	radius := float32(10.0 * sc)
	borderThick := float32(2.0 * sc)
	centerX := int(offX + menuBaseWidth/2*sc)

	startY := int(offY + baseStartY*sc + g.lvlSelScrollY)

	if g.lvlSelFontFace != nil && g.emojiFont != nil {
		rowIdx := 0
		for _, level := range g.allLevels {
			isUnlocked := level.Number == 1
			if level.Number > 1 {
				_, prevCompleted := g.levelStars[level.Number-1]
				isUnlocked = prevCompleted
			}
			if !isUnlocked {
				continue
			}

			y := startY + rowIdx*(rowH+rowGap)
			rowIdx++

			if y+rowH < 0 || y > int(g.screenHeight) {
				continue
			}

			btnX := float32(centerX - rowW/2)
			btnY := float32(y)

			hovered := mx >= int(btnX) && mx <= int(btnX)+rowW && my >= int(btnY) && my <= int(btnY)+rowH

			// Same colors as menu buttons
			var bgColor, borderColor, textColor color.RGBA
			if hovered {
				bgColor = color.RGBA{R: 40, G: 22, B: 48, A: 180}
				borderColor = color.RGBA{R: 255, G: 110, B: 160, A: 200}
				textColor = color.RGBA{R: 255, G: 245, B: 255, A: 255}
			} else {
				bgColor = color.RGBA{R: 24, G: 16, B: 34, A: 140}
				borderColor = color.RGBA{R: 100, G: 50, B: 80, A: 140}
				textColor = color.RGBA{R: 230, G: 220, B: 240, A: 230}
			}

			// Rounded rect button (same as menu)
			drawRoundedRectStatic(screen, btnX, btnY, float32(rowW), float32(rowH), radius, bgColor)
			drawRoundedRectStrokeStatic(screen, btnX, btnY, float32(rowW), float32(rowH), radius, borderThick, borderColor)

			// Level number + name
			titleStr := fmt.Sprintf("%d. %s", level.Number, level.Name)
			textX := centerX - rowW/2 + int(16*sc)
			textY := y + int(33*sc)
			text.Draw(screen, titleStr, g.lvlSelFontFace, textX, textY, textColor)

			// Stars on the right
			stars, exists := g.levelStars[level.Number]
			starCount := 0
			if exists {
				starCount = stars
			}
			starStr := ""
			for j := 0; j < 3; j++ {
				if j < starCount {
					starStr += "💔"
				} else {
					starStr += "  "
				}
			}
			starBounds := text.BoundString(g.emojiFont, starStr)
			text.Draw(screen, starStr, g.emojiFont,
				centerX+rowW/2-starBounds.Dx()-int(14*sc), textY,
				color.RGBA{R: 255, G: 60, B: 80, A: 255})
		}
	}

	// Back button — top-left corner, small and unobtrusive
	backBtnW := float32(50 * sc)
	backBtnH := float32(36 * sc)
	backBtnX := float32(offX + 20*sc)
	backBtnY := float32(offY + 15*sc)

	backHovered := mx >= int(backBtnX) && mx <= int(backBtnX)+int(backBtnW) && my >= int(backBtnY) && my <= int(backBtnY)+int(backBtnH)

	var bbBg, bbBorder, bbText color.RGBA
	if backHovered {
		bbBg = color.RGBA{R: 40, G: 22, B: 48, A: 180}
		bbBorder = color.RGBA{R: 255, G: 110, B: 160, A: 200}
		bbText = color.RGBA{R: 255, G: 245, B: 255, A: 255}
	} else {
		bbBg = color.RGBA{R: 24, G: 16, B: 34, A: 140}
		bbBorder = color.RGBA{R: 100, G: 50, B: 80, A: 140}
		bbText = color.RGBA{R: 230, G: 220, B: 240, A: 230}
	}

	drawRoundedRectStatic(screen, backBtnX, backBtnY, backBtnW, backBtnH, radius, bbBg)
	drawRoundedRectStrokeStatic(screen, backBtnX, backBtnY, backBtnW, backBtnH, radius, borderThick, bbBorder)

	if g.lvlSelFontFace != nil {
		backLabel := "←"
		bb := text.BoundString(g.lvlSelFontFace, backLabel)
		tx := int(backBtnX) + (int(backBtnW)-bb.Dx())/2
		ty := int(backBtnY) + (int(backBtnH)-bb.Dy())/2 - bb.Min.Y
		text.Draw(screen, backLabel, g.lvlSelFontFace, tx, ty, bbText)
	}
}

// updateLevelSelect handles the level select state
func (g *Game) updateLevelSelect() error {
	g.repositionLevelSelect()

	sc := g.lvlSelContentScale
	if sc < 0.01 {
		sc = 0.01
	}
	offY := g.lvlSelOffsetY

	mx, my := ebiten.CursorPosition()

	_, wheelY := ebiten.Wheel()
	if wheelY != 0 {
		baseRowH := 50.0
		baseRowGap := 12.0
		rowH := int(baseRowH * sc)
		rowGap := int(baseRowGap * sc)

		unlockedCount := 1
		for _, level := range g.allLevels {
			if level.Number == 1 {
				continue
			}
			if _, ok := g.levelStars[level.Number-1]; ok {
				unlockedCount++
			}
		}
		totalH := float64(unlockedCount*(rowH+rowGap))
		baseStartY := menuBaseHeight * 0.35
		gridStart := offY + baseStartY*sc

		g.lvlSelScrollY += wheelY * 30
		if g.lvlSelScrollY > 0 {
			g.lvlSelScrollY = 0
		}
		maxScrollUp := g.screenHeight - float64(100*sc) - (gridStart + totalH)
		if g.lvlSelScrollY < maxScrollUp {
			g.lvlSelScrollY = maxScrollUp
		}
	}

	justPressed := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && g.clickCooldown == 0
	if !justPressed {
		return nil
	}

	// Back button hit test (top-left corner)
	backBtnW := int(50 * sc)
	backBtnH := int(36 * sc)
	backBtnX := int(g.lvlSelOffsetX + 20*sc)
	backBtnY := int(g.lvlSelOffsetY + 15*sc)
	if mx >= backBtnX && mx <= backBtnX+backBtnW && my >= backBtnY && my <= backBtnY+backBtnH {
		g.state = StateMenu
		return nil
	}

	baseRowW := 500.0
	baseRowH := 50.0
	baseRowGap := 12.0
	baseStartY := menuBaseHeight * 0.35

	rowW := int(baseRowW * sc)
	rowH := int(baseRowH * sc)
	rowGap := int(baseRowGap * sc)
	centerX := int(g.lvlSelOffsetX + menuBaseWidth/2*sc)
	startY := int(g.lvlSelOffsetY + baseStartY*sc + g.lvlSelScrollY)

	rowIdx := 0
	for _, level := range g.allLevels {
		isUnlocked := level.Number == 1
		if level.Number > 1 {
			_, prevCompleted := g.levelStars[level.Number-1]
			isUnlocked = prevCompleted
		}
		if !isUnlocked {
			continue
		}

		y := startY + rowIdx*(rowH+rowGap)
		rowIdx++

		btnX := centerX - rowW/2
		if mx >= btnX && mx <= btnX+rowW && my >= y && my <= y+rowH {
			g.startLevel(level)
			return nil
		}
	}

	return nil
}

// drawTerrainBase fills non-road cells with base colors (grass, hill, swamp).
func (g *Game) drawTerrainBase(screen *ebiten.Image) {
	for col := 0; col < GridCols; col++ {
		for row := 0; row < GridRows; row++ {
			ct := g.grid.CellAt(col, row)
			if ct.IsRoadCell() {
				continue
			}
			var c color.RGBA
			switch ct {
			case grid.CellGrass:
				c = color.RGBA{R: 30, G: 80, B: 30, A: 255}
			case grid.CellHill:
				c = color.RGBA{R: 60, G: 100, B: 40, A: 255}
			case grid.CellSwamp:
				c = color.RGBA{R: 40, G: 60, B: 50, A: 255}
			case grid.CellQuicksand:
				c = color.RGBA{R: 180, G: 160, B: 120, A: 255}
			case grid.CellObstacle:
				c = color.RGBA{R: 100, G: 80, B: 60, A: 255}
			case grid.CellWater:
				c = color.RGBA{R: 40, G: 80, B: 180, A: 255}
			default:
				continue
			}
			wx := float64(col * CellSize)
			wy := float64(row * CellSize)
			sx, sy := g.camera.WorldToScreen(wx, wy)
			sz := float32(float64(CellSize) * g.camera.Zoom())
			vector.DrawFilledRect(screen, float32(sx), float32(sy), sz, sz, c, false)
		}
	}
}

// handleTowerPlacement handles mouse clicks for placing towers
func (g *Game) handleTowerPlacement() {
	mx, my := ebiten.CursorPosition()

	tt := g.hud.SelectedTowerType
	cost := entities.GetTowerCost(tt)

	if !g.player.CanAfford(cost) {
		return
	}

	worldX, worldY := g.camera.ScreenToWorld(float64(mx), float64(my))

	_, _, worldW, worldH := g.grid.Bounds()
	if worldX < 0 || worldX > worldW || worldY < 0 || worldY > worldH {
		return
	}

	if g.slotManager == nil {
		return
	}

	slot := g.slotManager.NearestAvailableSlot(worldX, worldY)
	if slot == nil {
		return
	}

	ct := g.grid.CellAt(slot.Col, slot.Row)
	if ct == grid.CellQuicksand {
		return
	}

	mult := ct.RangeMultiplier()
	cx, cy := slot.CenterX, slot.CenterY

	placed := g.slotManager.PlaceTowerAt(cx, cy)
	if placed == nil {
		return
	}

	g.player.SpendMoney(cost)
	t := entities.NewTowerOfType(cx, cy, tt)
	t.ApplyRangeMultiplier(mult)
	t.SetGridCell(slot.Col, slot.Row)
	g.towers = append(g.towers, t)

	if g.gameLog != nil {
		slotIdx := g.slotManager.IndexOf(slot)
		g.gameLog.PlaceTower(tt, slotIdx, slot.Col, slot.Row, cost, g.player.Money(), true, g.gameTime)
	}

	g.placedThisFrame = true

	if !g.player.CanAfford(cost) || inpututil.IsKeyJustPressed(ebiten.KeyShift) {
		g.hud.SetPlacementMode(false)
	}
}

// drawGhostTower draws a semi-transparent tower preview
func (g *Game) drawGhostTower(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()

	worldX, worldY := g.camera.ScreenToWorld(float64(mx), float64(my))

	_, _, worldW, worldH := g.grid.Bounds()
	if worldX < 0 || worldX > worldW || worldY < 0 || worldY > worldH {
		return
	}

	if g.slotManager == nil {
		return
	}

	slot := g.slotManager.NearestAvailableSlot(worldX, worldY)
	if slot == nil {
		return
	}

	ct := g.grid.CellAt(slot.Col, slot.Row)
	rangeMult := ct.RangeMultiplier()

	cx := slot.CenterX
	cy := slot.CenterY
	screenX, screenY := g.camera.WorldToScreen(cx, cy)

	tt := g.hud.SelectedTowerType
	stats := entities.TowerStatTable[tt]
	cost := entities.GetTowerCost(tt)

	zoom := g.camera.Zoom()
	sz := stats.Size * zoom
	hsz := sz / 2

	canPlace := g.player.CanAfford(cost)
	if canPlace && ct == grid.CellQuicksand {
		canPlace = false
	}

	var bodyColor, borderColor color.RGBA
	if canPlace {
		bodyColor = color.RGBA{R: stats.BodyColor.R, G: stats.BodyColor.G, B: stats.BodyColor.B, A: 120}
		borderColor = color.RGBA{R: stats.BorderColor.R, G: stats.BorderColor.G, B: stats.BorderColor.B, A: 180}
	} else {
		bodyColor = color.RGBA{R: 255, G: 80, B: 80, A: 80}
		borderColor = color.RGBA{R: 255, G: 80, B: 80, A: 180}
	}

	var rngColor color.RGBA
	if canPlace {
		switch {
		case rangeMult > 1.0:
			rngColor = color.RGBA{R: 120, G: 230, B: 90, A: 160}
		case rangeMult < 1.0:
			rngColor = color.RGBA{R: 240, G: 140, B: 50, A: 160}
		default:
			rngColor = bodyColor
		}
	} else {
		rngColor = bodyColor
	}

	modifiedRange := stats.RangeRadius * rangeMult
	vector.StrokeCircle(
		screen,
		float32(screenX), float32(screenY),
		float32(modifiedRange)*float32(zoom),
		float32(1.5*zoom),
		rngColor,
		false,
	)

	if canPlace && rangeMult != 1.0 && g.fontFace != nil {
		pct := int((rangeMult - 1.0) * 100)
		label := fmt.Sprintf("%+d%%", pct)
		labelBounds := text.BoundString(g.fontFace, label)
		lx := int(screenX) - labelBounds.Dx()/2
		ly := int(screenY) - int(modifiedRange*zoom) - 3
		text.Draw(screen, label, g.fontFace, lx, ly, rngColor)
	}

	fcx := float32(screenX)
	fcy := float32(screenY)
	fsz := float32(hsz)
	fz := float32(zoom)

	baseFill := color.RGBA{R: uint8(float64(bodyColor.R) * 0.65), G: uint8(float64(bodyColor.G) * 0.65), B: uint8(float64(bodyColor.B) * 0.65), A: bodyColor.A}
	drawTowerBase(screen, fcx, fcy, fsz, fz, baseFill, borderColor)
	drawTowerTurret(screen, fcx, fcy, fsz, fz, 0, tt, bodyColor, borderColor)
}

// drawWorldBorder draws a border around the game world
func (g *Game) drawWorldBorder(screen *ebiten.Image) {
	_, _, worldW, worldH := g.grid.Bounds()

	x1, y1 := g.camera.WorldToScreen(0, 0)
	x2, y2 := g.camera.WorldToScreen(worldW, worldH)

	borderColor := color.RGBA{R: 150, G: 100, B: 200, A: 255}
	borderWidth := float32(3 * g.camera.Zoom())

	vector.StrokeRect(
		screen,
		float32(x1), float32(y1),
		float32(x2-x1), float32(y2-y1),
		borderWidth,
		borderColor,
		false,
	)
}

// drawTowerWithCamera draws a tower with camera transform (pseudo-isometric: base + rotating turret)
func (g *Game) drawTowerWithCamera(screen *ebiten.Image, tower *entities.Tower) {
	pos := tower.Position()
	screenX, screenY := g.camera.WorldToScreen(pos.X, pos.Y)

	sw, sh := ebiten.WindowSize()
	if screenX < -50 || screenX > float64(sw)+50 || screenY < -50 || screenY > float64(sh)+50 {
		return
	}

	z := g.camera.Zoom()
	tt := tower.TowerType()
	stats := tower.Stats()
	sz := float64(stats.Size) * z
	hsz := sz / 2
	bodyColor := stats.BodyColor
	borderColor := stats.BorderColor
	rangeRadius := float64(tower.TowerRange()) * z

	cx := float32(screenX)
	cy := float32(screenY)
	fsz := float32(hsz)
	fz := float32(z)

	rngAlpha := uint8(40)
	if g.hud != nil && g.hud.PlacementMode {
		rngAlpha = 80
	}
	vector.StrokeCircle(screen, cx, cy, float32(rangeRadius), float32(1*z),
		color.RGBA{R: bodyColor.R, G: bodyColor.G, B: bodyColor.B, A: rngAlpha}, false)

	var angle float64
	effTarget := tower.EffectiveTarget()
	if effTarget != nil && effTarget.IsActive() {
		tp := effTarget.Position()
		angle = math.Atan2(tp.Y-pos.Y, tp.X-pos.X)
	}

	baseFill := color.RGBA{R: uint8(float64(bodyColor.R) * 0.65), G: uint8(float64(bodyColor.G) * 0.65), B: uint8(float64(bodyColor.B) * 0.65), A: 255}
	drawTowerBase(screen, cx, cy, fsz, fz, baseFill, borderColor)
	drawTowerTurret(screen, cx, cy, fsz, fz, angle, tt, bodyColor, borderColor)

	if tt == entities.TypePhone && !tower.DroneDeployed {
		dockY := cy - fsz*0.55
		dhw := float32(3.5 * fz)
		dhh := float32(2.5 * fz)
		dockFill := color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 220}
		dockBorder := color.RGBA{R: 0x1E, G: 0x80, B: 0xB0, A: 255}
		vector.DrawFilledRect(screen, cx-dhw, dockY-dhh, dhw*2, dhh*2, dockFill, false)
		vector.StrokeRect(screen, cx-dhw, dockY-dhh, dhw*2, dhh*2, float32(1*fz), dockBorder, false)
		dscreenW := float32(2.2 * fz)
		dscreenH := float32(1.3 * fz)
		screenFill := color.RGBA{R: 0xC0, G: 0xEE, B: 0xFF, A: 200}
		vector.DrawFilledRect(screen, cx-dscreenW, dockY-dscreenH, dscreenW*2, dscreenH*2, screenFill, false)
		dantY := dockY - dhh - float32(1*fz)
		vector.DrawFilledCircle(screen, cx, dantY, float32(0.8*fz), dockBorder, false)
		vector.StrokeLine(screen, cx, dockY-dhh, cx, dantY, float32(0.8*fz), dockBorder, false)
	}

	if tt == entities.TypeLoveBomb && tower.BeamTarget != nil && tower.BeamTarget.IsActive() {
		tp := tower.BeamTarget.Position()
		tx, ty := g.camera.WorldToScreen(tp.X, tp.Y)
		beamCore := color.RGBA{R: 255, G: 120, B: 200, A: 220}
		vector.StrokeLine(screen, cx, cy, float32(tx), float32(ty), float32(3*z), beamCore, false)
		beamGlow := color.RGBA{R: 255, G: 80, B: 160, A: 100}
		for i := -1; i <= 1; i += 2 {
			vector.StrokeLine(screen, cx+float32(float64(i)*3*z), cy+float32(float64(i)*3*z),
				float32(tx), float32(ty), float32(1.5*z), beamGlow, false)
		}
	}

	if tt == entities.TypeStereotype {
		ringPulse := float32(0.6 + 0.3*math.Sin(float64(g.frameCount)*0.05))
		auraR := float32(rangeRadius) * ringPulse
		ringAura := color.RGBA{R: 0xA0, G: 0x50, B: 0xF0, A: 45}
		vector.StrokeCircle(screen, cx, cy, auraR, float32(2*z), ringAura, false)
	}
}

// rotatePt rotates a point (px,py) around (cx,cy) by angle radians
func rotatePt(cx, cy, px, py float32, angle float64) (float32, float32) {
	cos := float32(math.Cos(angle))
	sin := float32(math.Sin(angle))
	dx := px - cx
	dy := py - cy
	return cx + dx*cos - dy*sin, cy + dx*sin + dy*cos
}

// rotatePts rotates all points in pts around (cx,cy) by angle
func rotatePts(pts [][2]float32, cx, cy float32, angle float64) [][2]float32 {
	result := make([][2]float32, len(pts))
	for i, p := range pts {
		result[i][0], result[i][1] = rotatePt(cx, cy, p[0], p[1], angle)
	}
	return result
}

// drawRotatedShape draws a filled rotated polygon
func drawRotatedShape(screen *ebiten.Image, pts [][2]float32, cx, cy float32, angle float64, fill color.RGBA) {
	rotated := rotatePts(pts, cx, cy, angle)
	drawFilledPolygon(screen, rotated, fill)
}

// drawRotatedOutline draws the outline of a rotated polygon
func drawRotatedOutline(screen *ebiten.Image, pts [][2]float32, cx, cy float32, angle float64, lw float32, col color.RGBA) {
	rotated := rotatePts(pts, cx, cy, angle)
	for i := range rotated {
		j := (i + 1) % len(rotated)
		vector.StrokeLine(screen, rotated[i][0], rotated[i][1], rotated[j][0], rotated[j][1], lw, col, false)
	}
}

// drawTowerBase draws a pseudo-isometric 3D block (top face + front face)
func drawTowerBase(screen *ebiten.Image, cx, cy, fsz, fz float32, fill, border color.RGBA) {
	topFW := fsz * 0.55
	topFH := fsz * 0.16
	topFTop := cy - fsz*0.95
	topFBot := topFTop + topFH
	topFWBot := topFW * 0.82

	botW := fsz * 0.85
	botY := cy + fsz*0.85

	topFaceFill := color.RGBA{R: uint8(float64(fill.R) * 1.35), G: uint8(float64(fill.G) * 1.35), B: uint8(float64(fill.B) * 1.35), A: 255}
	topPts := [][2]float32{
		{cx - topFW, topFTop},
		{cx + topFW, topFTop},
		{cx + topFWBot, topFBot},
		{cx - topFWBot, topFBot},
	}
	drawFilledPolygon(screen, topPts, topFaceFill)
	for i := range topPts {
		j := (i + 1) % len(topPts)
		vector.StrokeLine(screen, topPts[i][0], topPts[i][1], topPts[j][0], topPts[j][1], fz*1.5, border, false)
	}

	frontPts := [][2]float32{
		{cx - topFWBot, topFBot},
		{cx + topFWBot, topFBot},
		{cx + botW, botY},
		{cx - botW, botY},
	}
	drawFilledPolygon(screen, frontPts, fill)
	vector.StrokeLine(screen, frontPts[0][0], frontPts[0][1], frontPts[1][0], frontPts[1][1], fz*1.5, border, false)
	vector.StrokeLine(screen, frontPts[1][0], frontPts[1][1], frontPts[2][0], frontPts[2][1], fz*1.5, border, false)
	vector.StrokeLine(screen, frontPts[2][0], frontPts[2][1], frontPts[3][0], frontPts[3][1], fz*1.5, border, false)
	vector.StrokeLine(screen, frontPts[3][0], frontPts[3][1], frontPts[0][0], frontPts[0][1], fz*1.5, border, false)
}

// drawTowerTurret draws the rotating turret within a square above the base
func drawTowerTurret(screen *ebiten.Image, cx, cy, fsz, fz float32, angle float64, tt entities.TowerType, fill, border color.RGBA) {
	tcy := cy - fsz*0.65
	th := fsz * 0.5

	switch tt {
	case entities.TypeCouch:
		w := th * 0.95
		h := th * 0.36
		pts := [][2]float32{{cx - w, tcy - h}, {cx + w, tcy - h}, {cx + w, tcy + h}, {cx - w, tcy + h}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)

	case entities.TypePhone:
		w := th * 0.34
		h := th * 0.85
		pts := [][2]float32{{cx - w, tcy - h}, {cx + w, tcy - h}, {cx + w, tcy + h}, {cx - w, tcy + h}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)

	case entities.TypePet:
		r := th * 0.65
		earR := th * 0.24
		earOff := th * 0.42
		vector.DrawFilledCircle(screen, cx, tcy, r, fill, false)
		vector.StrokeCircle(screen, cx, tcy, r, fz*2, border, false)
		vector.DrawFilledCircle(screen, cx-earOff, tcy-r, earR, fill, false)
		vector.DrawFilledCircle(screen, cx+earOff, tcy-r, earR, fill, false)
		gunLen := r * 1.15
		endX, endY := rotatePt(cx, tcy, cx+gunLen, tcy, angle)
		vector.StrokeLine(screen, cx, tcy, endX, endY, fz*2, border, false)

	case entities.TypeStereotype:
		r := th * 0.7
		var pts [6][2]float32
		for i := 0; i < 6; i++ {
			a := float64(i)*math.Pi/3 - math.Pi/6
			pts[i][0] = cx + float32(math.Cos(a))*r
			pts[i][1] = tcy + float32(math.Sin(a))*r
		}
		drawRotatedShape(screen, pts[:], cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts[:], cx, tcy, angle, fz*2, border)

	case entities.TypeJealousJolt:
		r := th * 0.7
		pts := [][2]float32{{cx, tcy - r}, {cx + r, tcy}, {cx, tcy + r}, {cx - r, tcy}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)

	case entities.TypeEvilTongue:
		r := th * 0.7
		pts := [][2]float32{{cx, tcy - r}, {cx - r, tcy + r}, {cx + r, tcy + r}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)

	case entities.TypeSelfDoubt:
		r := th * 0.6
		pts := [][2]float32{{cx - r, tcy - r}, {cx + r, tcy - r}, {cx + r, tcy + r}, {cx - r, tcy + r}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)
		innerR := r * 0.45
		innerPts := [][2]float32{{cx - innerR, tcy - innerR}, {cx + innerR, tcy - innerR}, {cx + innerR, tcy + innerR}, {cx - innerR, tcy + innerR}}
		drawRotatedOutline(screen, innerPts, cx, tcy, angle, fz*1.5, border)

	case entities.TypeLoveBomb:
		hw := th * 0.4
		hh := th * 0.85
		pts := [][2]float32{{cx, tcy - hh}, {cx + hw, tcy}, {cx, tcy + hh}, {cx - hw, tcy}}
		drawRotatedShape(screen, pts, cx, tcy, angle, fill)
		drawRotatedOutline(screen, pts, cx, tcy, angle, fz*2, border)

	case entities.TypePrematureBomb:
		r := th * 0.65
		vector.DrawFilledCircle(screen, cx, tcy, r, fill, false)
		vector.StrokeCircle(screen, cx, tcy, r, fz*2, border, false)
		fuseLen := th * 0.65
		sparkOff := th * 0.24
		fuseBaseX, fuseBaseY := rotatePt(cx, tcy, cx, tcy-r, angle)
		fuseTipX, fuseTipY := rotatePt(cx, tcy, cx, tcy-r-fuseLen, angle)
		vector.StrokeLine(screen, fuseBaseX, fuseBaseY, fuseTipX, fuseTipY, fz*2, border, false)
		sl := fz * 1.2
		vector.StrokeLine(screen, fuseTipX-sparkOff, fuseTipY-sparkOff, fuseTipX+sparkOff, fuseTipY+sparkOff, sl, border, false)
	}
}

func drawFilledHexagon(screen *ebiten.Image, cx, cy, r float32, col color.RGBA) {
	var pts [6][2]float32
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 - math.Pi/6
		pts[i][0] = cx + float32(math.Cos(a))*r
		pts[i][1] = cy + float32(math.Sin(a))*r
	}
	drawFilledPolygon(screen, pts[:], col)
}

func drawHexagonOutline(screen *ebiten.Image, cx, cy, r, lw float32, col color.RGBA) {
	var pts [6][2]float32
	for i := 0; i < 6; i++ {
		a := float64(i)*math.Pi/3 - math.Pi/6
		pts[i][0] = cx + float32(math.Cos(a))*r
		pts[i][1] = cy + float32(math.Sin(a))*r
	}
	for i := 0; i < 6; i++ {
		j := (i + 1) % 6
		vector.StrokeLine(screen, pts[i][0], pts[i][1], pts[j][0], pts[j][1], lw, col, false)
	}
}

func drawFilledPolygon(screen *ebiten.Image, pts [][2]float32, col color.RGBA) {
	if len(pts) < 3 {
		return
	}
	tex := getWhiteTex()
	cr := float32(col.R) / 255
	cg := float32(col.G) / 255
	cb := float32(col.B) / 255
	ca := float32(col.A) / 255
	for i := 1; i < len(pts)-1; i++ {
		v := []ebiten.Vertex{
			{DstX: pts[0][0], DstY: pts[0][1], SrcX: 0, SrcY: 0, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca},
			{DstX: pts[i][0], DstY: pts[i][1], SrcX: 0, SrcY: 0, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca},
			{DstX: pts[i+1][0], DstY: pts[i+1][1], SrcX: 0, SrcY: 0, ColorR: cr, ColorG: cg, ColorB: cb, ColorA: ca},
		}
		screen.DrawTriangles(v, []uint16{0, 1, 2}, tex, nil)
	}
}

func drawFilledCircleShape(screen *ebiten.Image, cx, cy, r float32, col color.RGBA) {
	vector.DrawFilledCircle(screen, cx, cy, r, col, false)
}

// drawEnemyWithCamera draws an enemy with camera transform
func (g *Game) drawEnemyWithCamera(screen *ebiten.Image, enemy *entities.Enemy) {
	if !enemy.IsActive() && !enemy.IsAnimating() {
		return
	}

	pos := enemy.Position()
	screenX, screenY := g.camera.WorldToScreen(pos.X, pos.Y)

	sw, sh := ebiten.WindowSize()
	cullMargin := 20.0 * g.camera.Zoom()
	if screenX < -cullMargin || screenX > float64(sw)+cullMargin || screenY < -cullMargin || screenY > float64(sh)+cullMargin {
		return
	}

	alpha := 1.0
	if enemy.IsAnimating() {
		alpha = 0.35
	}

	zoom := g.camera.Zoom()
	g.drawEnemyShape(screen, screenX, screenY, zoom, enemy, alpha)

	if enemy.IsAnimating() {
		return
	}

	// HP bar only if damaged
	if enemy.HP() < enemy.MaxHP() {
		r := enemy.Stats().Radius * zoom
		barWidth := float32(r * 2)
		barHeight := float32(4.0 * zoom)
		barX := float32(screenX - r)
		barY := float32(screenY - r - 8*zoom)

		healthPercent := float32(enemy.HP()) / float32(enemy.MaxHP())

		vector.DrawFilledRect(
			screen,
			barX, barY,
			barWidth, barHeight,
			color.RGBA{R: 100, G: 0, B: 0, A: 255},
			false,
		)

		vector.DrawFilledRect(
			screen,
			barX, barY,
			barWidth*healthPercent, barHeight,
			color.RGBA{R: 0, G: 200, B: 0, A: 255},
			false,
		)
	}
}

var whiteTex *ebiten.Image

func getWhiteTex() *ebiten.Image {
	if whiteTex == nil {
		whiteTex = ebiten.NewImage(1, 1)
		whiteTex.WritePixels([]byte{255, 255, 255, 255})
	}
	return whiteTex
}

// drawFilledTriangle draws a solid triangle using DrawTriangles
func drawFilledTriangle(screen *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, col color.RGBA) {
	tex := getWhiteTex()
	vertices := []ebiten.Vertex{
		{DstX: x1, DstY: y1, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
		{DstX: x2, DstY: y2, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
		{DstX: x3, DstY: y3, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
	}
	screen.DrawTriangles(vertices, []uint16{0, 1, 2}, tex, nil)
}

// drawTrapezoid renders a filled trapezoid centered on cx with top/bottom widths.
func drawTrapezoid(screen *ebiten.Image, cx, topY, botY, topW, botW float32, col color.RGBA) {
	tex := getWhiteTex()
	r := float32(col.R) / 255
	g := float32(col.G) / 255
	b := float32(col.B) / 255
	a := float32(col.A) / 255
	tlX := cx - topW/2
	trX := cx + topW/2
	blX := cx - botW/2
	brX := cx + botW/2
	vertices := []ebiten.Vertex{
		{DstX: blX, DstY: botY, SrcX: 0, SrcY: 0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		{DstX: tlX, DstY: topY, SrcX: 0, SrcY: 0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		{DstX: trX, DstY: topY, SrcX: 0, SrcY: 0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		{DstX: brX, DstY: botY, SrcX: 0, SrcY: 0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
	}
	screen.DrawTriangles(vertices, []uint16{0, 1, 2, 0, 2, 3}, tex, nil)
}

// drawCoupleEffectWithCamera draws a couple effect with camera transform
func (g *Game) drawCoupleEffectWithCamera(screen *ebiten.Image, ce *entities.CoupleEffect) {
	if !ce.IsActive() {
		return
	}

	pos := ce.Position()
	screenX, screenY := g.camera.WorldToScreen(pos.X, pos.Y)
	zoom := g.camera.Zoom()
	phase := ce.Phase()
	t := ce.Timer()

	spritesMan := getSprites(enemyTypeName(ce.ManType()))
	spritesWoman := getSprites(enemyTypeName(ce.WomanType()))

	// Draw both figures using sprites
	switch phase {
	case 0: // approach
		prog := t / 0.3
		startOffset := entities.CoupleRadius * 0.4 * zoom
		offset := startOffset * (1 - prog)
		armReach := prog

		drawCoupleFigure(screen, spritesMan, ce.ManGender(), screenX-offset, screenY, zoom, armReach)
		drawCoupleFigure(screen, spritesWoman, ce.WomanGender(), screenX+offset, screenY, zoom, armReach)

	case 1: // hearts fly up
		// Both at center, arms reaching
		drawCoupleFigure(screen, spritesMan, ce.ManGender(), screenX, screenY, zoom, 1.0)
		drawCoupleFigure(screen, spritesWoman, ce.WomanGender(), screenX, screenY, zoom, 1.0)

		// Draw heart particles
		for _, p := range ce.Particles() {
			if p.Alpha == 0 {
				continue
			}
			vector.DrawFilledCircle(
				screen,
				float32(screenX+p.X), float32(screenY+p.Y),
				float32(3*zoom),
				color.RGBA{R: 255, G: 50, B: 100, A: p.Alpha},
				false,
			)
		}

	case 2: // fade out
		prog := t / 0.4
		r := float32(4+prog*20) * float32(zoom)
		alpha := uint8((1 - prog) * 255)
		vector.StrokeCircle(
			screen,
			float32(screenX), float32(screenY),
			r,
			float32(2*zoom),
			color.RGBA{R: 255, G: 100, B: 150, A: alpha},
			false,
		)
		vector.DrawFilledCircle(
			screen,
			float32(screenX), float32(screenY),
			r*0.3,
			color.RGBA{R: 255, G: 50, B: 100, A: uint8((1-prog)*150)},
			false,
		)
	}
}

// drawCoupleFigure draws one figure in the couple animation.
// armReach: 0 = arm at side, 1 = reaching toward partner (right for male, left for female).
func drawCoupleFigure(screen *ebiten.Image, s *spriteSet, gender entities.Gender, cx, cy, zoom, armReach float64) {
	headImg := s.headMale
	if gender == entities.Female {
		headImg = s.headFemale
	}

	legPivotX := float64(s.leg.Bounds().Dx()) / 2

	// Legs slightly apart, static
	drawCharacterPart(screen, s.leg, cx, cy, zoom, gender == entities.Female, legPivotX, 0, -8, 75, 0, 1, 1)
	drawCharacterPart(screen, s.leg, cx, cy, zoom, gender == entities.Female, legPivotX, 0, 8, 75, 0, 1, 1)
	drawCharacterPart(screen, s.torso, cx, cy, zoom, gender == entities.Female,
		float64(s.torso.Bounds().Dx())/2, float64(s.torso.Bounds().Dy())/2,
		0, 0, 0, 1, 1)

	// Arm — extends toward partner
	armAngle := armReach * 0.8
	if gender == entities.Female {
		armAngle = -armAngle
	}
	drawCharacterPart(screen, s.arm, cx, cy, zoom, gender == entities.Female,
		float64(s.arm.Bounds().Dx())/2, 0, 0, -75, armAngle, 1, 1)

	drawCharacterPart(screen, headImg, cx, cy, zoom, gender == entities.Female,
		float64(headImg.Bounds().Dx())/2, float64(headImg.Bounds().Dy()),
		0, -80, 0, 1, 1)
}

// drawRadioWaveArcs draws 3 concentric arc segments like a WiFi/radio-wave symbol
func drawRadioWaveArcs(screen *ebiten.Image, cx, cy float32, baseRadius float32, angle float64, thickness float32, col color.RGBA) {
	segments := 6
	for ring := 0; ring < 3; ring++ {
		r := baseRadius * (0.6 + float32(ring)*0.5)
		alpha := uint8(float64(col.A) * (1.0 - float64(ring)*0.25))
		segCol := color.RGBA{R: col.R, G: col.G, B: col.B, A: alpha}
		startA := angle - 60.0*math.Pi/180.0
		endA := angle + 60.0*math.Pi/180.0
		for i := 0; i < segments; i++ {
			t1 := float64(i) / float64(segments)
			t2 := float64(i+1) / float64(segments)
			a1 := startA + t1*(endA-startA)
			a2 := startA + t2*(endA-startA)
			x1 := cx + r*float32(math.Cos(a1))
			y1 := cy + r*float32(math.Sin(a1))
			x2 := cx + r*float32(math.Cos(a2))
			y2 := cy + r*float32(math.Sin(a2))
			vector.StrokeLine(screen, x1, y1, x2, y2, thickness, segCol, false)
		}
	}
}

// drawBulletWithCamera draws a bullet with camera transform
func (g *Game) drawBulletWithCamera(screen *ebiten.Image, bullet *entities.Bullet) {
	if !bullet.IsActive() {
		return
	}

	pos := bullet.Position()
	screenX, screenY := g.camera.WorldToScreen(pos.X, pos.Y)

	sw, sh := ebiten.WindowSize()
	cullMargin := 50.0 * g.camera.Zoom()
	if screenX < -cullMargin || screenX > float64(sw)+cullMargin || screenY < -cullMargin || screenY > float64(sh)+cullMargin {
		return
	}

	z := g.camera.Zoom()
	bt := bullet.GetBulletType()
	st := bullet.GetSourceType()

	cx := float32(screenX)
	cy := float32(screenY)

	switch bt {
	case entities.BulletChain:
		target := bullet.GetTarget()
		if target != nil && target.IsActive() {
			tp := target.Position()
			tx, ty := g.camera.WorldToScreen(tp.X, tp.Y)
			drawLightning(screen, cx, cy, float32(tx), float32(ty), float32(2*z),
				color.RGBA{R: 0xE0, G: 0xE0, B: 0x40, A: 220})
		}

	case entities.BulletAoECloud:
		if !bullet.GetCloudActive() {
			r := float32(3 * z)
			if st == entities.TypePet {
				vector.DrawFilledCircle(screen, cx, cy, r, color.RGBA{R: 0xB0, G: 0x8A, B: 0x5E, A: 255}, false)
			} else {
				vector.DrawFilledCircle(screen, cx, cy, r, color.RGBA{R: 0xFF, G: 0xDD, B: 0x60, A: 255}, false)
			}
		} else {
			cr := float32(bullet.GetCloudRadius() * z)
			timer := bullet.GetCloudTimer()
			pulse := float32(0.8 + 0.2*math.Sin(timer*5))
			alpha := uint8(60 + int(timer*60))
			if st == entities.TypePet {
				elapsed := float32(2.0 - timer)
				expandPhase := float32(0.25)
				var pawR float32
				if elapsed < expandPhase {
					t := elapsed / expandPhase
					pawR = cr * (0.1 + 0.9*t)
				} else {
					pawR = cr
				}
				var pawAlpha uint8
				if elapsed < expandPhase {
					pawAlpha = uint8(240 - 60*(elapsed/expandPhase))
				} else {
					fadeProgress := (elapsed - expandPhase) / (2.0 - expandPhase)
					pawAlpha = uint8(180 * (1.0 - fadeProgress))
				}
				if pawAlpha < 8 {
					pawAlpha = 8
				}
				drawCatPaw(screen, cx, cy, pawR, pawAlpha)
			} else {
				r := cr * pulse
				vector.StrokeCircle(screen, cx, cy, r, float32(2*z),
					color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: alpha}, false)
			}
		}

	case entities.BulletExplosion:
		return

	case entities.BulletTongue:
		origin := bullet.GetTongueOrigin()
		ox, oy := g.camera.WorldToScreen(origin.X, origin.Y)
		vector.StrokeLine(screen, float32(ox), float32(oy), cx, cy, float32(4*z),
			color.RGBA{R: 0xFF, G: 0x60, B: 0x90, A: 220}, false)
		vector.DrawFilledCircle(screen, cx, cy, float32(3*z),
			color.RGBA{R: 0xFF, G: 0x50, B: 0x80, A: 255}, false)

	case entities.BulletDrone:
		hw := float32(7 * z)
		hh := float32(5 * z)
		phoneFill := color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 255}
		phoneBorder := color.RGBA{R: 0x1E, G: 0x80, B: 0xB0, A: 255}
		screenFill := color.RGBA{R: 0xC0, G: 0xEE, B: 0xFF, A: 220}
		shadow := color.RGBA{R: 0x10, G: 0x40, B: 0x60, A: 100}

		vector.DrawFilledRect(screen, cx-hw+float32(1*z), cy-hh+float32(1*z), hw*2, hh*2, shadow, false)
		vector.DrawFilledRect(screen, cx-hw, cy-hh, hw*2, hh*2, phoneFill, false)
		vector.StrokeRect(screen, cx-hw, cy-hh, hw*2, hh*2, float32(1.5*z), phoneBorder, false)

		shw := float32(5 * z)
		shh := float32(3 * z)
		vector.DrawFilledRect(screen, cx-shw, cy-shh, shw*2, shh*2, screenFill, false)

		antY := cy - hh - float32(2*z)
		vector.DrawFilledCircle(screen, cx, antY, float32(1.2*z), phoneBorder, false)
		vector.StrokeLine(screen, cx, cy-hh, cx, antY, float32(1.2*z), phoneBorder, false)

	default:
		target := bullet.GetTarget()
		angle := -math.Pi / 2
		if target != nil && target.IsActive() {
			tp := target.Position()
			angle = math.Atan2(tp.Y-pos.Y, tp.X-pos.X)
		}
		r := float32(3.5 * z)
		switch st {
		case entities.TypeCouch:
			drawRadioWaveArcs(screen, cx, cy, float32(10*z), angle, float32(1.5*z),
				color.RGBA{R: 0xFF, G: 0xDA, B: 0x90, A: 255})
		case entities.TypePhone:
			drawRadioWaveArcs(screen, cx, cy, float32(10*z), angle, float32(1.5*z),
				color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 255})
		case entities.TypeSelfDoubt:
			vector.DrawFilledCircle(screen, cx, cy+float32(1*z), r,
				color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 255}, false)
			vector.DrawFilledCircle(screen, cx-float32(1*z), cy-float32(1*z), r*0.7,
				color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 200}, false)
			vector.DrawFilledCircle(screen, cx+float32(1*z), cy-float32(1*z), r*0.5,
				color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 150}, false)
		case entities.TypePrematureBomb:
			br := float32(5 * z)
			vector.DrawFilledCircle(screen, cx, cy, br,
				color.RGBA{R: 0x44, G: 0x44, B: 0x44, A: 255}, false)
			vector.StrokeCircle(screen, cx, cy, br, float32(1.5*z),
				color.RGBA{R: 0xFF, G: 0x60, B: 0x20, A: 200}, false)
		default:
			vector.DrawFilledCircle(screen, cx, cy, r,
				color.RGBA{R: 0xFF, G: 0xDD, B: 0x60, A: 255}, false)
		}
	}
}

func drawLightning(screen *ebiten.Image, x1, y1, x2, y2, lineWidth float32, col color.RGBA) {
	dx := x2 - x1
	dy := y2 - y1
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if dist < 1 {
		return
	}
	segs := int(dist/12) + 2
	prevX, prevY := x1, y1
	for i := 1; i < segs; i++ {
		t := float32(i) / float32(segs)
		midX := x1 + dx*t
		midY := y1 + dy*t
		jitter := dist * 0.06 * (rand.Float32()*2 - 1)
		perpX := -dy / dist * jitter
		perpY := dx / dist * jitter
		midX += perpX
		midY += perpY
		vector.StrokeLine(screen, prevX, prevY, midX, midY, lineWidth, col, false)
		prevX, prevY = midX, midY
	}
	vector.StrokeLine(screen, prevX, prevY, x2, y2, lineWidth, col, false)
}

var pawBaseImg *ebiten.Image
var smokeTex *ebiten.Image

var pawSVGPaths = []string{
	"M59,14.7c-1.2,6.8-5.7,11.4-10,10.3c-4.3-1.2-6.8-7.7-5.5-14.5c1.2-6.8,5.7-11.4,10-10.2C57.7,1.3,60.2,7.8,59,14.7z",
	"M77.2,35.3c-2.3,6.4-7.4,9.9-11.4,7.8c-4-2.1-5.5-9.1-3.2-15.5c2.3-6.4,7.4-9.9,11.4-7.8C78.1,22,79.5,28.9,77.2,35.3z",
	"M19.3,14.7c1.2,6.8,5.7,11.4,10,10.3c4.3-1.2,6.8-7.7,5.5-14.5C33.6,3.6,29.2-1,24.9,0.2C20.6,1.3,18.1,7.8,19.3,14.7z",
	"M1.1,35.3c2.3,6.4,7.4,9.9,11.4,7.8c4-2.1,5.5-9.1,3.2-15.5c-2.3-6.4-7.4-9.9-11.4-7.8C0.2,22-1.2,28.9,1.1,35.3z",
	"M61.9,53.8c0,9.4-5.9,17-13.1,17c-2,0-3.9-0.6-5.5-1.6c-1.3-0.8-2.7-1.2-4.1-1.2c-1.4,0-2.8,0.5-4.1,1.2 c-1.7,1-3.6,1.6-5.5,1.6c-7.2,0-13.1-7.6-13.1-17c0-7.2,3.5-13.4,8.5-15.8c2.3-1.1,4.3-2.8,6.2-4.8c2.2-2.3,5-3.7,8.1-3.7 c3,0,5.8,1.4,8.1,3.7c1.9,1.9,3.9,3.6,6.2,4.8C58.4,40.3,61.9,46.5,61.9,53.8z",
}

type svgPathState struct {
	points []path.Vector2D
	cur    path.Vector2D
	start  path.Vector2D
}

func (s *svgPathState) addCubic(x1, y1, x2, y2, x, y float64) {
	const samples = 16
	for i := 1; i <= samples; i++ {
		t := float64(i) / float64(samples)
		mt := 1 - t
		px := mt*mt*mt*s.cur.X + 3*mt*mt*t*x1 + 3*mt*t*t*x2 + t*t*t*x
		py := mt*mt*mt*s.cur.Y + 3*mt*mt*t*y1 + 3*mt*t*t*y2 + t*t*t*y
		s.points = append(s.points, path.Vector2D{X: px, Y: py})
	}
	s.cur = path.Vector2D{X: x, Y: y}
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func parseSVGPath(data string) []path.Vector2D {
	var tokens []string
	cur := ""
	flushNum := func() {
		if cur != "" {
			tokens = append(tokens, cur)
			cur = ""
		}
	}
	for _, ch := range data {
		if ch == ' ' || ch == ',' {
			flushNum()
		} else if (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') {
			flushNum()
			tokens = append(tokens, string(ch))
		} else if ch == '-' && len(cur) > 0 && cur[len(cur)-1] != 'e' && cur[len(cur)-1] != 'E' {
			flushNum()
			cur = "-"
		} else {
			cur += string(ch)
		}
	}
	flushNum()

	s := &svgPathState{}
	for i := 0; i < len(tokens); {
		cmd := tokens[i]
		i++
		switch cmd {
		case "M", "m":
			x := parseFloat(tokens[i])
			y := parseFloat(tokens[i+1])
			i += 2
			if cmd == "m" {
				x += s.cur.X
				y += s.cur.Y
			}
			s.start = path.Vector2D{X: x, Y: y}
			s.cur = s.start
			s.points = append(s.points, s.start)
		case "C":
			x1 := parseFloat(tokens[i])
			y1 := parseFloat(tokens[i+1])
			i += 2
			x2 := parseFloat(tokens[i])
			y2 := parseFloat(tokens[i+1])
			i += 2
			x := parseFloat(tokens[i])
			y := parseFloat(tokens[i+1])
			i += 2
			s.addCubic(x1, y1, x2, y2, x, y)
		case "c":
			x1 := parseFloat(tokens[i]) + s.cur.X
			y1 := parseFloat(tokens[i+1]) + s.cur.Y
			i += 2
			x2 := parseFloat(tokens[i]) + s.cur.X
			y2 := parseFloat(tokens[i+1]) + s.cur.Y
			i += 2
			x := parseFloat(tokens[i]) + s.cur.X
			y := parseFloat(tokens[i+1]) + s.cur.Y
			i += 2
			s.addCubic(x1, y1, x2, y2, x, y)
		case "z", "Z":
			s.points = append(s.points, s.start)
			s.cur = s.start
		}
	}
	return s.points
}

func initPawBase() {
	const imgSz = 90
	const svgCX = 39.15
	const svgCY = 35.35
	const imgC = float64(imgSz) / 2.0
	const offX = imgC - svgCX
	const offY = imgC - svgCY

	pawBaseImg = ebiten.NewImage(imgSz, imgSz)
	fill := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	for _, pathData := range pawSVGPaths {
		pts := parseSVGPath(pathData)
		if len(pts) < 3 {
			continue
		}
		scaled := make([][2]float32, len(pts))
		for i, p := range pts {
			scaled[i] = [2]float32{
				float32(offX + p.X),
				float32(offY + p.Y),
			}
		}
		drawFilledPolygon(pawBaseImg, scaled, fill)
	}

	smokeTex = ebiten.NewImage(128, 128)
		vector.DrawFilledCircle(smokeTex, 64, 64, 62, color.RGBA{R: 55, G: 50, B: 45, A: 255}, true)
}

func drawCatPaw(screen *ebiten.Image, cx, cy, radius float32, alpha uint8) {
	if pawBaseImg == nil {
		initPawBase()
	}
	const c = 45.0
	scale := float64(radius) / c
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(cx)-c*scale, float64(cy)-c*scale)
	op.ColorScale.ScaleAlpha(float32(alpha) / 255)
	screen.DrawImage(pawBaseImg, op)
}

// clampEnemyToRoadCell pushes the enemy's footprint back into road bounds.
// If the center is on a road cell: pushes the center just enough so the
// footprint stays inside that same cell (boundary collision).
// If the center is off-road: pushes the center to the nearest road cell
// boundary point (NOT the center).
// Returns true if clamping was applied.
func (g *Game) clampEnemyToRoadCell(enemy *entities.Enemy) bool {
	pos := enemy.Position()
	fpMinX, fpMinY, fpMaxX, fpMaxY := enemy.FootprintRect()

	ccol, crow := g.grid.CellFromWorld(pos.X, pos.Y)
	if !g.grid.IsValidCell(ccol, crow) {
		return false // off-screen (entry/exit zone)
	}
	if g.grid.CellAt(ccol, crow).IsRoadCell() {
		cx := float64(ccol * CellSize)
		cy := float64(crow * CellSize)

		pushX, pushY := 0.0, 0.0
		if fpMinX < cx {
			if !g.grid.IsValidCell(ccol-1, crow) || !g.grid.CellAt(ccol-1, crow).IsRoadCell() {
				// push only if neighbor is valid AND not road
				if g.grid.IsValidCell(ccol-1, crow) {
					pushX = cx - fpMinX
				}
			}
		} else if fpMaxX > cx+float64(CellSize) {
			if !g.grid.IsValidCell(ccol+1, crow) || !g.grid.CellAt(ccol+1, crow).IsRoadCell() {
				if g.grid.IsValidCell(ccol+1, crow) {
					pushX = cx + float64(CellSize) - fpMaxX
				}
			}
		}
		if fpMinY < cy {
			if !g.grid.IsValidCell(ccol, crow-1) || !g.grid.CellAt(ccol, crow-1).IsRoadCell() {
				if g.grid.IsValidCell(ccol, crow-1) {
					pushY = cy - fpMinY
				}
			}
		} else if fpMaxY > cy+float64(CellSize) {
			if !g.grid.IsValidCell(ccol, crow+1) || !g.grid.CellAt(ccol, crow+1).IsRoadCell() {
				if g.grid.IsValidCell(ccol, crow+1) {
					pushY = cy + float64(CellSize) - fpMaxY
				}
			}
		}

		if pushX != 0 || pushY != 0 {
			enemy.SetPosition(pos.X+pushX, pos.Y+pushY)
			return true
		}
		return false
	}

	// Center is on a non-road cell. Push to the nearest road cell boundary.
	bestDistSq := math.MaxFloat64
	var bestX, bestY float64
	for _, rc := range g.roadCells {
		rx := float64(rc.Col * CellSize)
		ry := float64(rc.Row * CellSize)
		cx := math.Max(rx, math.Min(pos.X, rx+float64(CellSize)))
		cy := math.Max(ry, math.Min(pos.Y, ry+float64(CellSize)))
		dx := pos.X - cx
		dy := pos.Y - cy
		d := dx*dx + dy*dy
		if d < bestDistSq {
			bestDistSq = d
			bestX = cx
			bestY = cy
		}
	}
	if bestDistSq != math.MaxFloat64 {
		enemy.SetPosition(bestX, bestY)
		return true
	}
	return false
}

// clampEnemiesToRoadCells forces every enemy onto road cells
// based on their physical footprint (body triangle).
// Does NOT clamp enemies outside the grid (entry/exit off-screen zone).
func (g *Game) clampEnemiesToRoadCells(enemies []*entities.Enemy) {
	for _, enemy := range enemies {
		if !enemy.IsActive() {
			continue
		}
		g.clampEnemyToRoadCell(enemy)
	}
}

// filterActive returns only active enemies from a slice
func (g *Game) filterActive(enemies []*entities.Enemy) []*entities.Enemy {
	active := make([]*entities.Enemy, 0)
	for _, e := range enemies {
		if e.IsActive() || e.IsAnimating() {
			active = append(active, e)
		}
	}
	return active
}

// filterActiveBullets returns only active bullets
func (g *Game) filterActiveBullets() []*entities.Bullet {
	active := make([]*entities.Bullet, 0)
	for _, b := range g.bullets {
		if b.IsActive() {
			active = append(active, b)
		}
	}
	return active
}

// filterActiveCoupleEffects returns only active couple effects
func (g *Game) filterActiveCoupleEffects() []*entities.CoupleEffect {
	active := make([]*entities.CoupleEffect, 0)
	for _, ce := range g.coupleEffects {
		if ce.IsActive() {
			active = append(active, ce)
		}
	}
	return active
}

func (g *Game) applyBulletEffect(target *entities.Enemy, sourceType entities.TowerType) {
	switch sourceType {
	case entities.TypeSelfDoubt:
		target.ApplySlow(0.25, 2.5)
	case entities.TypeJealousJolt:
		// Charged status is set on death in the bullet hit handler
	}
}

func (g *Game) modifyDamageForGender(baseDmg int, sourceType entities.TowerType, gender entities.Gender) int {
	stats := entities.TowerStatTable[sourceType]
	if stats.GenderedBias && gender == stats.GenderedGender {
		return int(float64(baseDmg) * stats.BiasMultiplier)
	}
	return baseDmg
}

func (g *Game) handleExplosion(bullet *entities.Bullet) {
	pos := bullet.Position()
	allEnemies := append(g.men, g.women...)
	for _, e := range allEnemies {
		if !e.IsActive() {
			continue
		}
		dx := e.Position().X - pos.X
		dy := e.Position().Y - pos.Y
		if math.Sqrt(dx*dx+dy*dy) <= 100 {
			dmg := int(bullet.GetDamage() + 0.5)
			if e.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				g.player.AddMoney(e.Reward())
			}
		}
	}
	g.explosions = append(g.explosions, ExplosionVFX{
		pos:        pos,
		timer:      0.6,
		duration:   0.6,
		sourceType: bullet.GetSourceType(),
	})
}

func (g *Game) handleCloudHit(bullet *entities.Bullet) {
	pos := bullet.Position()
	allEnemies := append(g.men, g.women...)
	for _, e := range allEnemies {
		if !e.IsActive() {
			continue
		}
		dx := e.Position().X - pos.X
		dy := e.Position().Y - pos.Y
		if math.Sqrt(dx*dx+dy*dy) <= bullet.GetCloudRadius() {
			if e.TakeDamage(int(bullet.GetDamage() + 0.5), bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				g.player.AddMoney(e.Reward())
			}
		}
	}
}

func (g *Game) handleBombExplosion(bullet *entities.Bullet) {
	pos := bullet.Position()
	const bombRadius = 110.0
	allEnemies := append(g.men, g.women...)
	for _, e := range allEnemies {
		if !e.IsActive() {
			continue
		}
		dx := e.Position().X - pos.X
		dy := e.Position().Y - pos.Y
		if math.Sqrt(dx*dx+dy*dy) <= bombRadius {
			if rand.Float64() < 0.10 {
				e.ApplyHaste(3.0, 1.5)
				continue
			}
			dmg := int(bullet.GetDamage() + 0.5)
			if e.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				g.player.AddMoney(e.Reward())
			}
		}
	}
	g.explosions = append(g.explosions, ExplosionVFX{
		pos:        pos,
		timer:      0.2,
		duration:   0.2,
		sourceType: bullet.GetSourceType(),
	})
	seed := int(pos.X*7919+pos.Y*6271) % 1000
	baseAngle := float64(seed%360) * math.Pi / 180.0
		for i := 0; i < 6; i++ {
			delay := 0.20 + float64(i)*0.10
		angle := baseAngle + float64(i)*2.0*math.Pi/6.0
			radius := 4.0 + float64((i+seed%5)%3)*4.0
		ox := math.Cos(angle) * radius
		oy := math.Sin(angle) * radius
		g.explosions = append(g.explosions, ExplosionVFX{
			pos:        pos,
			timer:      1.0,
			duration:   1.0,
			spawnDelay: delay,
			sourceType: bullet.GetSourceType(),
			offsetX:    ox,
			offsetY:    oy,
			smoke:      true,
		})
	}
}

func (g *Game) updateExplosions(dt float64) {
	writeIdx := 0
	for i := range g.explosions {
		if g.explosions[i].spawnDelay > 0 {
			g.explosions[i].spawnDelay -= dt
			g.explosions[writeIdx] = g.explosions[i]
			writeIdx++
			continue
		}
		g.explosions[i].timer -= dt
		if g.explosions[i].timer <= 0 {
			continue
		}
		g.explosions[writeIdx] = g.explosions[i]
		writeIdx++
	}
	g.explosions = g.explosions[:writeIdx]
	writeIdx = 0
	for i := range g.lightningArcs {
		g.lightningArcs[i].timer -= dt
		if g.lightningArcs[i].timer <= 0 {
			continue
		}
		g.lightningArcs[writeIdx] = g.lightningArcs[i]
		writeIdx++
	}
	g.lightningArcs = g.lightningArcs[:writeIdx]
}

func (g *Game) drawExplosions(screen *ebiten.Image) {
	if smokeTex == nil {
		smokeTex = ebiten.NewImage(128, 128)
		vector.DrawFilledCircle(smokeTex, 64, 64, 62, color.RGBA{R: 55, G: 50, B: 45, A: 255}, true)
	}
	for _, ex := range g.explosions {
		scrX, scrY := g.camera.WorldToScreen(ex.pos.X, ex.pos.Y)
		z := g.camera.Zoom()
		progress := 1.0 - ex.timer/ex.duration

		if ex.sourceType == entities.TypePrematureBomb {
			if ex.smoke {
				if ex.timer >= ex.duration-0.001 {
					continue
				}
				sp := float32(1.0 - ex.timer/ex.duration)
				alpha := float32(1.0-sp) * 0.65
				r := float32(20) * float32(z)
				sx := float64(r * 2 / 128)
				sy := float64(r * 2 / 128)
				ox := float32(ex.offsetX) * float32(z)
				oy := float32(ex.offsetY) * float32(z)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(sx, sy)
				op.GeoM.Translate(float64(float32(scrX)+ox-r), float64(float32(scrY)+oy-r))
				op.ColorScale.ScaleAlpha(alpha)
				screen.DrawImage(smokeTex, op)
			} else if ex.sourceType == entities.TypePrematureBomb {
				fireFrac := float32(progress)
				flashR := float32(15+fireFrac*35) * float32(z)
				flashAlpha := uint8(200 * (1.0 - fireFrac))
				flash := color.RGBA{R: 255, G: 255, B: 220, A: flashAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), flashR, flash, false)

				fireR := float32(fireFrac * 110) * float32(z)
				fireAlpha := uint8(180 * (1.0 - fireFrac))
				fire := color.RGBA{R: 255, G: 120, B: 30, A: fireAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), fireR, fire, false)

				innerFire := color.RGBA{R: 255, G: 200, B: 80, A: fireAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), fireR*0.5, innerFire, false)
			}
		} else if ex.sourceType == entities.TypeJealousJolt {
			// Bomb-style golden explosion, scaled ~3x smaller
			if ex.smoke {
				sp := float32(1.0 - ex.timer/ex.duration)
				alpha := float32(1.0-sp) * 0.5
				r := float32(6) * float32(z)
				sx := float64(r * 2 / 128)
				sy := float64(r * 2 / 128)
				ox := float32(ex.offsetX) * float32(z)
				oy := float32(ex.offsetY) * float32(z)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(sx, sy)
				op.GeoM.Translate(float64(float32(scrX)+ox-r), float64(float32(scrY)+oy-r))
				op.ColorScale.ScaleAlpha(alpha)
				screen.DrawImage(smokeTex, op)
			} else {
				fireFrac := float32(progress)
				flashR := float32(5+fireFrac*12) * float32(z)
				flashAlpha := uint8(200 * (1.0 - fireFrac))
				flash := color.RGBA{R: 255, G: 255, B: 200, A: flashAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), flashR, flash, false)

				fireR := float32(fireFrac * 37) * float32(z)
				fireAlpha := uint8(180 * (1.0 - fireFrac))
				fire := color.RGBA{R: 255, G: 215, B: 50, A: fireAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), fireR, fire, false)

				innerFire := color.RGBA{R: 255, G: 235, B: 100, A: fireAlpha}
				vector.DrawFilledCircle(screen, float32(scrX), float32(scrY), fireR*0.5, innerFire, false)
			}
		} else {
			maxR := 80.0
			radius := float32(20+progress*maxR) * float32(z)
			alpha := uint8(200 * (1 - progress))
			ringColor := color.RGBA{R: 0xFF, G: 0x80, B: 0x20, A: alpha}
			vector.StrokeCircle(screen, float32(scrX), float32(scrY), radius, float32(3*z), ringColor, false)
			vector.StrokeCircle(screen, float32(scrX), float32(scrY), radius*0.6, float32(2*z), ringColor, false)
		}
	}
}

func (g *Game) applyTerrainEffects(enemy *entities.Enemy) {
	pos := enemy.Position()
	col, row := g.grid.CellFromWorld(pos.X, pos.Y)
	if !g.grid.IsValidCell(col, row) {
		return
	}
	ct := g.grid.CellAt(col, row)
	enemy.ClearTerrainImmunity()
	switch ct {
	case grid.CellPinkRoad:
		enemy.SetTerrainImmunity(entities.CatSloth)
		enemy.SetTerrainImmunity(entities.CatStrife)
		enemy.SetTerrainImmunity(entities.CatFear)
	case grid.CellClubRoad:
		enemy.SetTerrainImmunity(entities.CatStrife)
	case grid.CellRageRoad:
		enemy.SetTerrainImmunity(entities.CatFear)
	case grid.CellSadRoad:
		enemy.SetTerrainImmunity(entities.CatSloth)
	}
}

func (g *Game) spawnChainJump(bullet *entities.Bullet, hitEnemy *entities.Enemy) {
	allEnemies := append(g.men, g.women...)
	var nearest *entities.Enemy
	nearestDist := bullet.ChainRange
	for _, e := range allEnemies {
		if !e.IsActive() || e == hitEnemy {
			continue
		}
		alreadyHit := false
		for _, h := range bullet.ChainBounces {
			if h == e {
				alreadyHit = true
				break
			}
		}
		if alreadyHit {
			continue
		}
		dx := e.Position().X - hitEnemy.Position().X
		dy := e.Position().Y - hitEnemy.Position().Y
		d := math.Sqrt(dx*dx + dy*dy)
		if d < nearestDist {
			nearestDist = d
			nearest = e
		}
	}
	if nearest != nil {
		child := entities.NewBulletPos(hitEnemy.Position(), nearest.Position(), bullet.GetDamage()*bullet.ChainDmgDecay, entities.BulletHoming, bullet.GetSourceType())
		child.SetTarget(nearest)
		child.ChainRemaining = bullet.ChainRemaining - 1
		child.ChainRange = bullet.ChainRange
		child.ChainDmgDecay = bullet.ChainDmgDecay
		child.ChainBounces = make([]*entities.Enemy, len(bullet.ChainBounces))
		copy(child.ChainBounces, bullet.ChainBounces)
		child.ChainBounces = append(child.ChainBounces, nearest)
		child.SetBulletType(entities.BulletChain)
		g.bullets = append(g.bullets, child)
	}
}

func (g *Game) retargetDrone(drone *entities.Bullet) {
	const droneVisionRadius = 150.0
	const pathCorridorWidth = 60.0

	allEnemies := append(g.men, g.women...)
	var closest *entities.Enemy
	var closestDist float64
	dronePos := drone.Position()
	towerX := drone.SourcePosX()
	towerY := drone.SourcePosY()

	towerToDroneX := dronePos.X - towerX
	towerToDroneY := dronePos.Y - towerY
	segLenSq := towerToDroneX*towerToDroneX + towerToDroneY*towerToDroneY

	for _, e := range allEnemies {
		if !e.IsActive() {
			continue
		}
		ePos := e.Position()
		dx := ePos.X - dronePos.X
		dy := ePos.Y - dronePos.Y
		d := math.Sqrt(dx*dx + dy*dy)

		inVision := d <= droneVisionRadius

		var inPathSegment bool
		if segLenSq > 0 {
			ex := ePos.X - towerX
			ey := ePos.Y - towerY
			t := (ex*towerToDroneX + ey*towerToDroneY) / segLenSq
			t = math.Max(0, math.Min(1, t))
			projX := towerX + t*towerToDroneX
			projY := towerY + t*towerToDroneY
			pdx := ePos.X - projX
			pdy := ePos.Y - projY
			inPathSegment = math.Sqrt(pdx*pdx+pdy*pdy) <= pathCorridorWidth
		}

		if (inVision || inPathSegment) && (closest == nil || d < closestDist) {
			closestDist = d
			closest = e
		}
	}
	drone.SetTarget(closest)
}

// Layout handles window resizing
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.screenWidth = float64(outsideWidth)
	g.screenHeight = float64(outsideHeight)
	g.camera.SetScreenSize(g.screenWidth, g.screenHeight)

	if g.hud != nil {
		g.hud.UpdateSizes(outsideWidth, outsideHeight)
	}

	scale := float64(outsideWidth) / 800.0
	if scale < 0.01 {
		scale = 0.01
	}
	if scale != g.hudFontScale {
		g.hudFontScale = scale

		if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
			if ttFont, err := truetype.Parse(fontData); err == nil {
				if f, err := truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    20 * scale,
					DPI:     72,
				}); err == nil {
					hud.SetFont(f)
				}
				if cf, err := truetype.NewFace(ttFont, &truetype.FaceOptions{
					Size:    13 * scale,
					DPI:     72,
				}); err == nil {
					hud.SetCardFont(cf)
				}
			}
		}
		if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
			if opentypeFont, err := opentype.Parse(emojiData); err == nil {
				if emojiFace, err := opentype.NewFace(opentypeFont, &opentype.FaceOptions{
					Size: 20 * scale,
					DPI:  72,
				}); err == nil {
					hud.SetEmojiFont(emojiFace)
				}
				if cardEmojiFace, err := opentype.NewFace(opentypeFont, &opentype.FaceOptions{
					Size: 13 * scale,
					DPI:  72,
				}); err == nil {
					hud.SetCardEmojiFont(cardEmojiFace)
				}
			}
		}
	}

	g.repositionGameOver()
	g.repositionVictory()
	g.repositionLevelSelect()
	return outsideWidth, outsideHeight
}

func main() {
	game := NewGame()

	ebiten.SetWindowSize(DefaultScreenWidth, DefaultScreenHeight)
	ebiten.SetWindowTitle("AntiCupid - Tower Defense")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
