package simulate

import (
	"anticupid/entities"
	"anticupid/grid"
	"anticupid/levels"
	"anticupid/path"
	"anticupid/player"
	"anticupid/road"
	"anticupid/towerslots"
	"anticupid/wave"
	"fmt"
	"math"
	mathrand "math/rand"
	"math/rand/v2"
	"sort"
	"strings"
)

const (
	GridCols = 16
	GridRows = 9
	CellSize = 128
)

type SimState struct {
	Hearts      int  `json:"hearts"`
	Money       int  `json:"money"`
	WaveNum     int  `json:"waveNum"`
	EnemyCount  int  `json:"enemyCount"`
	FrameCount  int  `json:"frameCount"`
	ElapsedTime float64 `json:"elapsedTime"`
	MaxCouples  int  `json:"maxCouples"`
	GameOver    bool `json:"gameOver"`
	LevelDone   bool `json:"levelDone"`
}

type SlotInfo struct {
	Index   int     `json:"index"`
	Col     int     `json:"col"`
	Row     int     `json:"row"`
	SubCol  int     `json:"subCol"`
	SubRow  int     `json:"subRow"`
	CenterX float64 `json:"centerX"`
	CenterY float64 `json:"centerY"`
	State   string  `json:"state"`
	Terrain string  `json:"terrain"`
	RangeMod float64 `json:"rangeMod"`
}

type EnemyInfo struct {
	ID       int     `json:"id"`
	Gender   string  `json:"gender"`
	EnemyType string `json:"type"`
	HP       int     `json:"hp"`
	MaxHP    int     `json:"maxHP"`
	Col      int     `json:"col"`
	Row      int     `json:"row"`
	Speed    float64 `json:"speed"`
	Slowed   bool    `json:"slowed"`
	Active   bool    `json:"active"`
}

type TowerInfo struct {
	ID       int     `json:"id"`
	Type     string  `json:"type"`
	Col      int     `json:"col"`
	Row      int     `json:"row"`
	Range    float64 `json:"range"`
	Kills    int     `json:"kills"`
	Damage   float64 `json:"damage"`
}

type Result struct {
	Hearts     int  `json:"hearts"`
	Stars      int  `json:"stars"`
	MaxCouples int  `json:"maxCouples"`
	Survived   bool `json:"survived"`
	MoneySpent int  `json:"moneySpent"`
}

type Simulator struct {
	player      *player.Player
	level       *levels.LevelDef
	grid        *grid.Grid
	slotManager *towerslots.SlotManager
	pathLeft    *path.Path
	pathRight   *path.Path
	midpoint    path.Vector2D
	roadCells   []road.RoadCell

	currentWave  *wave.Wave
	levelWaveIdx int
	waveNumber   int

	men           []*entities.Enemy
	women         []*entities.Enemy
	towers        []*entities.Tower
	bullets       []*entities.Bullet
	coupleEffects []*entities.CoupleEffect
	explosionTimers []float64

	frameCount  int
	elapsedTime float64
	speedMult   float64

	maxCouples int
	moneySpent int
	gameOver   bool

	Log    bool
	logBuf strings.Builder
}

func NewSimulator(levelPath string) (*Simulator, error) {
	loadEnemiesAndTowers()
	allLevels, err := dataLoadLevels(levelPath)
	if err != nil {
		return nil, err
	}
	if len(allLevels) == 0 {
		return nil, fmt.Errorf("no levels found")
	}
	lvl := allLevels[0]

	if err := levels.ValidateRoadLayout(lvl.RoadLayout); err != nil {
		return nil, fmt.Errorf("invalid road layout: %w", err)
	}

	s := &Simulator{
		level:    lvl,
		speedMult: 1.0,
	}

	s.initLevel()
	return s, nil
}

func (s *Simulator) initLevel() {
	s.grid = grid.NewGrid(GridCols, GridRows, CellSize)
	s.grid.ClearRoads()
	for row := 0; row < GridRows; row++ {
		for col := 0; col < GridCols; col++ {
			s.grid.SetCell(col, row, grid.CellGrass)
		}
	}
	for col := 0; col < GridCols; col++ {
		for row := 0; row < GridRows; row++ {
			ct := grid.CellType(s.level.RoadLayout[col][row])
			if ct != grid.CellGrass && !ct.IsRoadCell() {
				s.grid.SetCell(col, row, ct)
			}
		}
	}

	cellCoords := levels.LayoutToGridCells(s.level.RoadLayout)
	s.roadCells = make([]road.RoadCell, len(cellCoords))
	for i, c := range cellCoords {
		terrain := grid.CellType(s.level.RoadLayout[c[0]][c[1]])
		if !terrain.IsRoadCell() {
			terrain = grid.CellNormalRoad
		}
		s.grid.SetCell(c[0], c[1], terrain)
		s.roadCells[i] = road.RoadCell{
			Col:     c[0],
			Row:     c[1],
			Terrain: terrain,
		}
	}
	roadSet := make(map[[2]int]bool)
	for _, rc := range s.roadCells {
		roadSet[[2]int{rc.Col, rc.Row}] = true
	}
	for i := range s.roadCells {
		dirs := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
		for j, d := range dirs {
			if roadSet[[2]int{s.roadCells[i].Col + d[0], s.roadCells[i].Row + d[1]}] {
				s.roadCells[i].Connects[j] = true
			}
		}
	}

	cellsWithExtras := s.roadCells
	if len(s.roadCells) >= 2 {
		entryCol := s.roadCells[0].Col - (s.roadCells[1].Col - s.roadCells[0].Col)
		entryRow := s.roadCells[0].Row - (s.roadCells[1].Row - s.roadCells[0].Row)
		entryCell := road.RoadCell{Col: entryCol, Row: entryRow, Terrain: grid.CellNormalRoad}

		last := s.roadCells[len(s.roadCells)-1]
		prev := s.roadCells[len(s.roadCells)-2]
		exitCol := last.Col + (last.Col - prev.Col)
		exitRow := last.Row + (last.Row - prev.Row)
		exitCell := road.RoadCell{Col: exitCol, Row: exitRow, Terrain: grid.CellNormalRoad}

		cellsWithExtras = append([]road.RoadCell{entryCell}, s.roadCells...)
		cellsWithExtras = append(cellsWithExtras, exitCell)
	}

	s.pathLeft = path.PathFromRoadCells(cellsWithExtras, CellSize)
	s.pathRight = s.pathLeft.Reversed()
	s.midpoint = s.pathLeft.Midpoint()

	s.slotManager = towerslots.NewSlotManager(s.grid, s.roadCells)

	totalM, totalF := 0, 0
	for _, wDef := range s.level.Waves {
		for _, batch := range wDef.Batches {
			totalM += batch.MenCount
			totalF += batch.WomenCount
		}
	}
	if totalM < totalF {
		s.maxCouples = totalM
	} else {
		s.maxCouples = totalF
	}

	s.player = player.NewPlayerWithMoney(s.level.StartMoney)
	s.men = make([]*entities.Enemy, 0)
	s.women = make([]*entities.Enemy, 0)
	s.towers = make([]*entities.Tower, 0)
	s.bullets = make([]*entities.Bullet, 0)
	s.coupleEffects = make([]*entities.CoupleEffect, 0)

	for _, pt := range s.level.PreplacedTowers {
		s.placePreplaced(pt)
	}
	s.waveNumber = 1
	s.frameCount = 0
	s.gameOver = false
	s.levelWaveIdx = 0
	s.moneySpent = 0

	entities.RNG = mathrand.New(mathrand.NewSource(int64(s.level.Number)))

	s.loadCurrentWave()
}

func (s *Simulator) loadCurrentWave() {
	if s.level == nil || s.levelWaveIdx >= len(s.level.Waves) {
		return
	}
	wDef := s.level.Waves[s.levelWaveIdx]
	batches := make([]wave.SpawnBatch, len(wDef.Batches))
	for i, b := range wDef.Batches {
		batches[i] = wave.SpawnBatch{
			MenCount:   b.MenCount,
			WomenCount: b.WomenCount,
			PauseAfter: b.PauseAfter,
			EnemyType:  b.EnemyType,
		}
	}
	s.currentWave = wave.NewWave(s.levelWaveIdx+1, s.pathLeft, s.pathRight, batches)
}

func (s *Simulator) Tick() error {
	if s.gameOver {
		return nil
	}

	s.frameCount++
	dt := 1.0 / 60.0
	s.elapsedTime += dt

	if s.currentWave != nil {
		spawned := s.currentWave.Update(dt)
		for _, e := range spawned {
			if e == nil {
				continue
			}
			if e.Gender() == entities.Male {
				s.men = append(s.men, e)
			} else {
				s.women = append(s.women, e)
			}
		}
	}

	s.midpoint = s.pathLeft.Midpoint()

	for _, enemy := range s.men {
		if !enemy.IsActive() && !enemy.IsAnimating() {
			continue
		}
		enemy.Update(dt)
	}
	for _, enemy := range s.women {
		if !enemy.IsActive() && !enemy.IsAnimating() {
			continue
		}
		enemy.Update(dt)
	}

	// Gender attraction nudge
	for _, man := range s.men {
		if !man.IsActive() {
			continue
		}
		mStats := man.Stats()
		mPos := man.Position()
		for _, woman := range s.women {
			if !woman.IsActive() {
				continue
			}
			wStats := woman.Stats()
			wPos := woman.Position()
			dx := wPos.X - mPos.X
			dy := wPos.Y - mPos.Y
			d := math.Sqrt(dx*dx + dy*dy)
			detectR := mStats.AttractRadius
			if wStats.AttractRadius > detectR {
				detectR = wStats.AttractRadius
			}
			if d >= detectR || d <= 0 {
				continue
			}
		baseStrength := (detectR - d) / detectR * 40
		manSpeed := entities.EffectiveSpeedModifier(man.GetEffects())
		womanSpeed := entities.EffectiveSpeedModifier(woman.GetEffects())
		man.NudgeToward(wPos, baseStrength*mStats.AttractMult*manSpeed, dt)
		woman.NudgeToward(mPos, baseStrength*wStats.AttractMult*womanSpeed, dt)
		}
	}

	for _, enemy := range s.men {
		if !enemy.IsActive() {
			continue
		}
		enemy.ClampToRoad()
	}
	for _, enemy := range s.women {
		if !enemy.IsActive() {
			continue
		}
		enemy.ClampToRoad()
	}

	s.clampEnemiesToRoadCells(s.men)
	s.clampEnemiesToRoadCells(s.women)

	allEnemies := append(s.men, s.women...)

	for _, enemy := range allEnemies {
		if !enemy.IsActive() {
			continue
		}
		s.applyTerrainEffects(enemy)
	}

	// Rumored death explosions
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

	// Couple collision
	pairs := entities.FindPairs(s.men, s.women)
	for _, pair := range pairs {
		if pair.Man.IsRumored() || pair.Woman.IsRumored() {
			midX := (pair.Man.Position().X + pair.Woman.Position().X) / 2
			midY := (pair.Man.Position().Y + pair.Woman.Position().Y) / 2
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

		manLM := pair.Man.EnemyType() == entities.TypeLoveMonster
		womanLM := pair.Woman.EnemyType() == entities.TypeLoveMonster

		if manLM && womanLM {
			s.gameOver = true
			return nil
		}
		if manLM && !womanLM {
			s.player.AddHeart()
			pair.Woman.SetActive(false)
			continue
		}
		if !manLM && womanLM {
			s.player.AddHeart()
			pair.Man.SetActive(false)
			continue
		}

		hearts := pair.Man.CoupleHearts()
		if pair.Woman.CoupleHearts() > hearts {
			hearts = pair.Woman.CoupleHearts()
		}
		s.player.AddHearts(hearts)
		s.coupleEffects = append(s.coupleEffects, entities.NewCoupleEffect(pair.Man, pair.Woman, hearts))
		pair.Man.SetActive(false)
		pair.Woman.SetActive(false)

		if s.currentWave != nil {
			extraMan, extraWoman := s.currentWave.NewExtraPair(pair.Man.EnemyType())
			s.men = append(s.men, extraMan)
			s.women = append(s.women, extraWoman)
		}
	}

	// Update towers
	for _, tower := range s.towers {
		all := append(s.men, s.women...)
		bullets := tower.Update(all, s.frameCount, s.midpoint, 1.0)
		for _, bullet := range bullets {
			if bullet != nil {
				s.bullets = append(s.bullets, bullet)
			}
		}
		if tower.PendingRewards > 0 {
			s.player.AddMoney(tower.PendingRewards)
			tower.PendingRewards = 0
		}
	}

	// Update bullets
	for _, bullet := range s.bullets {
		if !bullet.IsActive() {
			continue
		}
		hit := bullet.Update(dt)

		if bullet.GetBulletType() == entities.BulletExplosion && hit {
			s.handleExplosion(bullet)
			continue
		}
		if bullet.GetBulletType() == entities.BulletAoECloud && hit {
			s.handleCloudHit(bullet)
			continue
		}
		if bullet.GetSourceType() == entities.TypePrematureBomb && hit {
			s.handleBombExplosion(bullet)
			continue
		}
		if bullet.GetBulletType() == entities.BulletChain && hit {
			target := bullet.GetTarget()
			if target != nil && target.IsActive() {
				s.applyBulletEffect(target, bullet.GetSourceType())
				dmg := s.modifyDamageForGender(bullet.GetDamageRounded(), bullet.GetSourceType(), target.Gender())
				if target.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
					s.player.AddMoney(target.Reward())
				}
				if bullet.ChainRemaining > 0 {
					s.spawnChainJump(bullet, target)
				}
			}
			continue
		}
		if bullet.GetBulletType() == entities.BulletDrone && hit {
			target := bullet.GetTarget()
			if target != nil && target.IsActive() {
				dmg := s.modifyDamageForGender(bullet.GetDamageRounded(), bullet.GetSourceType(), target.Gender())
				if target.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
					s.player.AddMoney(target.Reward())
				}
			}
			if bullet.GetTarget() == nil || !bullet.GetTarget().IsActive() {
				s.retargetDrone(bullet)
			}
			continue
		}
		if bullet.GetBulletType() == entities.BulletDrone && !hit && bullet.IsActive() {
			if bullet.GetTarget() == nil || !bullet.GetTarget().IsActive() {
				s.retargetDrone(bullet)
			}
			continue
		}

	if hit {
		target := bullet.GetTarget()
		if target != nil && target.IsActive() {
			s.applyBulletEffect(target, bullet.GetSourceType())
			dmg := s.modifyDamageForGender(bullet.GetDamageRounded(), bullet.GetSourceType(), target.Gender())
		if target.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				s.player.AddMoney(target.Reward())
			}
			}
		}
	}

	// Couple effects
	for _, ce := range s.coupleEffects {
		ce.Update(dt)
	}

	// Leak penalty
	for _, e := range s.men {
		if e.ReachedEnd() {
			s.player.AddHeart()
		}
	}
	for _, e := range s.women {
		if e.ReachedEnd() {
			s.player.AddHeart()
		}
	}

	// Cleanup
	s.men = s.filterActive(s.men)
	s.women = s.filterActive(s.women)
	s.bullets = s.filterActiveBullets()
	s.coupleEffects = s.filterActiveCoupleEffects()

	// Wave completion
	if s.currentWave != nil && s.currentWave.IsComplete() && len(s.activeAll()) == 0 {
		s.levelWaveIdx++
		if s.levelWaveIdx >= len(s.level.Waves) {
			s.gameOver = true // level complete
			return nil
		}
		s.waveNumber++
		s.loadCurrentWave()
	}

	if !s.player.IsAlive() {
		s.gameOver = true
	}

	return nil
}

func (s *Simulator) TickDuration(seconds float64) error {
	targetFrame := s.frameCount + int(seconds*60.0 + 0.5)
	for s.frameCount < targetFrame && !s.gameOver {
		if err := s.Tick(); err != nil {
			return err
		}
	}
	return nil
}

func (s *Simulator) PlaceTower(slotIndex int, towerType entities.TowerType) error {
	if slotIndex < 0 || slotIndex >= len(s.slotManager.Slots) {
		return fmt.Errorf("invalid slot index: %d", slotIndex)
	}

	slot := s.slotManager.Slots[slotIndex]
	if slot.State != towerslots.SlotAvailable {
		return fmt.Errorf("slot not available")
	}

	ct := s.grid.CellAt(slot.Col, slot.Row)
	if ct == grid.CellQuicksand {
		return fmt.Errorf("cannot build on quicksand")
	}

	cost := entities.GetTowerCost(towerType)
	if !s.player.CanAfford(cost) {
		return fmt.Errorf("cannot afford tower (need $%d, have $%d)", cost, s.player.Money())
	}

	s.player.SpendMoney(cost)
	s.moneySpent += cost

	slot.State = towerslots.SlotOccupied
	for _, ns := range s.slotManager.Neighbors(slot) {
		if ns.State == towerslots.SlotAvailable {
			ns.State = towerslots.SlotBlocked
		}
	}

	rangeMult := ct.RangeMultiplier()
	tower := entities.NewTowerOfType(slot.CenterX, slot.CenterY, towerType)
	tower.ApplyRangeMultiplier(rangeMult)
	tower.SetGridCell(slot.Col, slot.Row)
	s.towers = append(s.towers, tower)

	return nil
}

func (s *Simulator) GetSlots() []SlotInfo {
	slots := make([]SlotInfo, 0, len(s.slotManager.Slots))
	for i, sl := range s.slotManager.Slots {
		ct := s.grid.CellAt(sl.Col, sl.Row)
		terrain := "grass"
		switch ct {
		case grid.CellHill:
			terrain = "hill"
		case grid.CellSwamp:
			terrain = "swamp"
		case grid.CellQuicksand:
			terrain = "quicksand"
		}
		state := "available"
		switch sl.State {
		case towerslots.SlotOccupied:
			state = "occupied"
		case towerslots.SlotBlocked:
			state = "blocked"
		}
		slots = append(slots, SlotInfo{
			Index:    i,
			Col:      sl.Col,
			Row:      sl.Row,
			SubCol:   sl.SubCol,
			SubRow:   sl.SubRow,
			CenterX:  sl.CenterX,
			CenterY:  sl.CenterY,
			State:    state,
			Terrain:  terrain,
			RangeMod: ct.RangeMultiplier(),
		})
	}
	sort.Slice(slots, func(i, j int) bool {
		if slots[i].Col != slots[j].Col {
			return slots[i].Col < slots[j].Col
		}
		return slots[i].Row < slots[j].Row
	})
	return slots
}

var enemyTypeNames = map[entities.EnemyType]string{
	entities.TypeNormis:      "normis",
	entities.TypeBusiness:    "business",
	entities.TypeExtrovert:   "extrovert",
	entities.TypeStalker:     "stalker",
	entities.TypeRich:        "rich",
	entities.TypeCelebrity:   "celebrity",
	entities.TypeLoveMonster: "love_monster",
}

func (s *Simulator) GetEnemies() []EnemyInfo {
	all := append(s.men, s.women...)
	infos := make([]EnemyInfo, 0, len(all))
	for i, e := range all {
		gender := "M"
		if e.Gender() == entities.Female {
			gender = "F"
		}
		col := int(e.Position().X) / CellSize
		row := int(e.Position().Y) / CellSize
		infos = append(infos, EnemyInfo{
			ID:        i,
			Gender:    gender,
			EnemyType: enemyTypeNames[e.EnemyType()],
			HP:        e.HP(),
			MaxHP:     e.MaxHP(),
			Col:       col,
			Row:       row,
			Speed:     e.Speed() * entities.EffectiveSpeedModifier(e.GetEffects()),
			Slowed:    e.IsSlowed(),
			Active:    e.IsActive(),
		})
	}
	return infos
}

func (s *Simulator) GetTowers() []TowerInfo {
	infos := make([]TowerInfo, 0, len(s.towers))
	for i, t := range s.towers {
		col := int(t.Position().X) / CellSize
		row := int(t.Position().Y) / CellSize
		infos = append(infos, TowerInfo{
			ID:    i,
			Type:  entities.TowerStatTable[t.TowerType()].Name,
			Col:   col,
			Row:   row,
			Range: t.RangeRadius(),
			Kills: t.Kills(),
			Damage: t.DamageDealt,
		})
	}
	return infos
}

func (s *Simulator) State() SimState {
	return SimState{
		Hearts:      s.player.Hearts(),
		Money:       s.player.Money(),
		WaveNum:     s.waveNumber,
		EnemyCount:  len(s.activeAll()),
		FrameCount:  s.frameCount,
		ElapsedTime: s.elapsedTime,
		MaxCouples:  s.maxCouples,
		GameOver:    s.gameOver,
		LevelDone:   s.gameOver && s.levelWaveIdx >= len(s.level.Waves),
	}
}

func (s *Simulator) RunToCompletion(strategy func(s *Simulator) bool) Result {
	for !s.gameOver {
		if strategy != nil && !strategy(s) {
			break
		}
		s.Tick()
	}
	hearts := s.player.Hearts()
	stars := levels.StarRating(hearts, s.maxCouples)
	alive := s.player.IsAlive() && s.gameOver && s.levelWaveIdx >= len(s.level.Waves)
	return Result{
		Hearts:     hearts,
		Stars:      stars,
		MaxCouples: s.maxCouples,
		Survived:   alive,
		MoneySpent: s.moneySpent,
	}
}

func (s *Simulator) IsGameOver() bool { return s.gameOver }
func (s *Simulator) Player() *player.Player { return s.player }
func (s *Simulator) Level() *levels.LevelDef { return s.level }
func (s *Simulator) SlotManager() *towerslots.SlotManager { return s.slotManager }
func (s *Simulator) SetSpeed(mult float64) { s.speedMult = mult }

func (s *Simulator) placePreplaced(pt levels.PreplacedTower) {
	if s.slotManager == nil || pt.SlotIndex < 0 || pt.SlotIndex >= len(s.slotManager.Slots) {
		return
	}
	slot := s.slotManager.Slots[pt.SlotIndex]
	if slot.State != towerslots.SlotAvailable {
		return
	}
	ct := s.grid.CellAt(slot.Col, slot.Row)
	if ct == grid.CellQuicksand {
		return
	}
	slot.State = towerslots.SlotOccupied
	for _, ns := range s.slotManager.Neighbors(slot) {
		if ns.State == towerslots.SlotAvailable {
			ns.State = towerslots.SlotBlocked
		}
	}
	rangeMult := ct.RangeMultiplier()
	tower := entities.NewTowerOfType(slot.CenterX, slot.CenterY, pt.TowerType)
	tower.ApplyRangeMultiplier(rangeMult)
	tower.SetGridCell(slot.Col, slot.Row)
	s.towers = append(s.towers, tower)
	cost := entities.GetTowerCost(pt.TowerType)
	if s.player.CanAfford(cost) {
		s.player.SpendMoney(cost)
		s.moneySpent += cost
	}
}

// --- helpers duplicated from game.go ---

func (s *Simulator) clampEnemyToRoadCell(enemy *entities.Enemy) bool {
	pos := enemy.Position()
	fpMinX, fpMinY, fpMaxX, fpMaxY := enemy.FootprintRect()

	ccol, crow := s.grid.CellFromWorld(pos.X, pos.Y)
	if !s.grid.IsValidCell(ccol, crow) {
		return false
	}
	if s.grid.CellAt(ccol, crow).IsRoadCell() {
		cx := float64(ccol * CellSize)
		cy := float64(crow * CellSize)

		pushX, pushY := 0.0, 0.0
		if fpMinX < cx {
			if !s.grid.IsValidCell(ccol-1, crow) || !s.grid.CellAt(ccol-1, crow).IsRoadCell() {
				if s.grid.IsValidCell(ccol-1, crow) {
					pushX = cx - fpMinX
				}
			}
		} else if fpMaxX > cx+float64(CellSize) {
			if !s.grid.IsValidCell(ccol+1, crow) || !s.grid.CellAt(ccol+1, crow).IsRoadCell() {
				if s.grid.IsValidCell(ccol+1, crow) {
					pushX = cx + float64(CellSize) - fpMaxX
				}
			}
		}
		if fpMinY < cy {
			if !s.grid.IsValidCell(ccol, crow-1) || !s.grid.CellAt(ccol, crow-1).IsRoadCell() {
				if s.grid.IsValidCell(ccol, crow-1) {
					pushY = cy - fpMinY
				}
			}
		} else if fpMaxY > cy+float64(CellSize) {
			if !s.grid.IsValidCell(ccol, crow+1) || !s.grid.CellAt(ccol, crow+1).IsRoadCell() {
				if s.grid.IsValidCell(ccol, crow+1) {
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

	bestDistSq := math.MaxFloat64
	var bestX, bestY float64
	for _, rc := range s.roadCells {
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

func (s *Simulator) clampEnemiesToRoadCells(enemies []*entities.Enemy) {
	for _, enemy := range enemies {
		if !enemy.IsActive() {
			continue
		}
		s.clampEnemyToRoadCell(enemy)
	}
}

func (s *Simulator) applyTerrainEffects(enemy *entities.Enemy) {
	pos := enemy.Position()
	col, row := s.grid.CellFromWorld(pos.X, pos.Y)
	if !s.grid.IsValidCell(col, row) {
		return
	}
	ct := s.grid.CellAt(col, row)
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

func (s *Simulator) applyBulletEffect(target *entities.Enemy, sourceType entities.TowerType) {
	switch sourceType {
	case entities.TypeSelfDoubt:
		target.ApplySlow(0.25, 2.5)
	case entities.TypeJealousJolt:
		target.SetRumored(3.0)
	}
}

func (s *Simulator) modifyDamageForGender(baseDmg int, sourceType entities.TowerType, gender entities.Gender) int {
	stats := entities.TowerStatTable[sourceType]
	if stats.GenderedBias && gender == stats.GenderedGender {
		return int(float64(baseDmg) * stats.BiasMultiplier)
	}
	return baseDmg
}

func (s *Simulator) handleExplosion(bullet *entities.Bullet) {
	pos := bullet.Position()
	for _, e := range append(s.men, s.women...) {
		if !e.IsActive() {
			continue
		}
		dx := e.Position().X - pos.X
		dy := e.Position().Y - pos.Y
		if math.Sqrt(dx*dx+dy*dy) <= 100 {
			dmg := int(bullet.GetDamage() + 0.5)
			if e.TakeDamage(dmg, bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				s.player.AddMoney(e.Reward())
			}
		}
	}
}

func (s *Simulator) handleCloudHit(bullet *entities.Bullet) {
	pos := bullet.Position()
	for _, e := range append(s.men, s.women...) {
		if !e.IsActive() {
			continue
		}
		dx := e.Position().X - pos.X
		dy := e.Position().Y - pos.Y
		if math.Sqrt(dx*dx+dy*dy) <= bullet.GetCloudRadius() {
			if e.TakeDamage(int(bullet.GetDamage()+0.5), bullet.SourceCategory(), bullet.SourcePosX(), bullet.SourcePosY()) {
				s.player.AddMoney(e.Reward())
			}
		}
	}
}

func (s *Simulator) handleBombExplosion(bullet *entities.Bullet) {
	pos := bullet.Position()
	const bombRadius = 110.0
	for _, e := range append(s.men, s.women...) {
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
				s.player.AddMoney(e.Reward())
			}
		}
	}
}

func (s *Simulator) spawnChainJump(bullet *entities.Bullet, hitEnemy *entities.Enemy) {
	allEnemies := append(s.men, s.women...)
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
		child := entities.NewBulletPos(hitEnemy.Position(), nearest.Position(),
			bullet.GetDamage()*bullet.ChainDmgDecay, entities.BulletHoming, bullet.GetSourceType())
		child.SetTarget(nearest)
		child.ChainRemaining = bullet.ChainRemaining - 1
		child.ChainRange = bullet.ChainRange
		child.ChainDmgDecay = bullet.ChainDmgDecay
		child.ChainBounces = make([]*entities.Enemy, len(bullet.ChainBounces))
		copy(child.ChainBounces, bullet.ChainBounces)
		child.ChainBounces = append(child.ChainBounces, nearest)
		child.SetBulletType(entities.BulletChain)
		s.bullets = append(s.bullets, child)
	}
}

func (s *Simulator) retargetDrone(drone *entities.Bullet) {
	const droneVisionRadius = 150.0
	const pathCorridorWidth = 60.0
	allEnemies := append(s.men, s.women...)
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

func towerTypeName(tt entities.TowerType) string {
	switch tt {
	case entities.TypeCouch: return "couch"
	case entities.TypeEvilTongue: return "evil_tongue"
	case entities.TypeSelfDoubt: return "self_doubt"
	case entities.TypePhone: return "phone"
	case entities.TypePet: return "pet"
	case entities.TypeStereotype: return "stereotype"
	case entities.TypeJealousJolt: return "jealous_jolt"
	case entities.TypeLoveBomb: return "love_bomb"
	case entities.TypePrematureBomb: return "premature_bomb"
	default: return fmt.Sprintf("tower_%d", tt)
	}
}

func (s *Simulator) filterActive(enemies []*entities.Enemy) []*entities.Enemy {
	active := make([]*entities.Enemy, 0)
	for _, e := range enemies {
		if e.IsActive() || e.IsAnimating() {
			active = append(active, e)
		}
	}
	return active
}

func (s *Simulator) filterActiveBullets() []*entities.Bullet {
	active := make([]*entities.Bullet, 0)
	for _, b := range s.bullets {
		if b.IsActive() {
			active = append(active, b)
		}
	}
	return active
}

func (s *Simulator) filterActiveCoupleEffects() []*entities.CoupleEffect {
	active := make([]*entities.CoupleEffect, 0)
	for _, ce := range s.coupleEffects {
		if ce.IsActive() {
			active = append(active, ce)
		}
	}
	return active
}

func (s *Simulator) activeAll() []*entities.Enemy {
	active := make([]*entities.Enemy, 0)
	for _, e := range s.men {
		if e.IsActive() {
			active = append(active, e)
		}
	}
	for _, e := range s.women {
		if e.IsActive() {
			active = append(active, e)
		}
	}
	return active
}

// dataLoadLevels is a simplified loader for simulator
func dataLoadLevels(filePath string) ([]*levels.LevelDef, error) {
	// Reuse the existing data loader
	return loadLevelFile(filePath)
}
