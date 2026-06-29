package entities

import (
	"anticupid/path"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// TowerCategory represents a tower archetype group
type TowerCategory int

const (
	CatSloth  TowerCategory = iota
	CatStrife
	CatFear
)

// TowerType identifies a specific tower variant
type TowerType int

const (
	// Sloth category
	TypeCouch TowerType = iota
	TypePet
	TypePhone
	// Strife category
	TypeStereotype
	TypeJealousJolt
	TypeEvilTongue
	// Fear category
	TypeSelfDoubt
	TypeLoveBomb
	TypePrematureBomb
)

// TowerStats holds per-type tower parameters
type TowerStats struct {
	Type          TowerType
	Category      TowerCategory
	Name          string
	Emoji         string
	Cost          int
	Size          float64
	RangeRadius   float64
	Damage        float64
	Cooldown      int
	Description   string
	Element       string
	GenderedBias   bool   // true if category has gender bias
	GenderedGender Gender // which gender takes extra damage
	BiasMultiplier  float64
	BodyColor     color.RGBA
	BorderColor   color.RGBA
}

func (ts TowerStats) NameStr() string {
	return ts.Name
}

var TowerStatTable = map[TowerType]TowerStats{}

func CategoryColors(cat TowerCategory) (body color.RGBA, border color.RGBA) {
	switch cat {
	case CatSloth:
		return color.RGBA{R: 0xB0, G: 0x8A, B: 0x5E, A: 255}, color.RGBA{R: 0x80, G: 0x5A, B: 0x3E, A: 255}
	case CatStrife:
		return color.RGBA{R: 0xA0, G: 0x50, B: 0xF0, A: 255}, color.RGBA{R: 0x70, G: 0x30, B: 0xC0, A: 255}
	case CatFear:
		return color.RGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 255}, color.RGBA{R: 0x1E, G: 0x80, B: 0xB0, A: 255}
	}
	return color.RGBA{A: 255}, color.RGBA{A: 255}
}

// Tower represents a defensive tower
type Tower struct {
	pos         path.Vector2D
	gridCol     int
	gridRow     int
	rangeRadius float64
	damage      float64
	cooldown    float64
	lastShotCD  float64
	target      *Enemy
	size        float64
	towerType   TowerType
	stats       TowerStats
	BeamFrames    int
	BeamTarget    *Enemy
	BeamFearAccum float64
	beamFocusFrames int
	beamTickAccum  float64
	auraDmgAccum   float64
	explosionArmed bool
	PendingRewards int
	kills          int
	DamageDealt    float64
	DroneDeployed  bool
}

// TowerType returns the tower's type.
func (t *Tower) TowerType() TowerType {
	return t.towerType
}

// Stats returns the tower's stat block.
func (t *Tower) Stats() TowerStats {
	return t.stats
}

// TowerSize returns the tower's size.
func (t *Tower) TowerSize() float64 {
	return t.size
}

// TowerRange returns the tower's range radius.
func (t *Tower) TowerRange() float64 {
	return t.rangeRadius
}

// ApplyRangeMultiplier adjusts the tower's range by the given multiplier (e.g. from terrain).
func (t *Tower) ApplyRangeMultiplier(mult float64) {
	t.rangeRadius *= mult
}

// TowerTarget returns the current target (nil if none).
func (t *Tower) TowerTarget() *Enemy {
	return t.target
}

// EffectiveTarget returns the current aiming target, including beam targets.
func (t *Tower) EffectiveTarget() *Enemy {
	if t.towerType == TypeLoveBomb && t.BeamTarget != nil && t.BeamTarget.IsActive() {
		return t.BeamTarget
	}
	return t.target
}

// BeamFramesRemaining returns remaining beam frames.
func (t *Tower) BeamFramesRemaining() int {
	return t.BeamFrames
}

const (
	TowerSize     = 30.0
	TowerRange    = 120.0
	TowerDamage   = 100
	TowerCooldown = 30
	TowerCost     = 50
)

// NewTower creates a tower of type Couch (default, backward compat)
func NewTower(x, y float64) *Tower {
	return NewTowerOfType(x, y, TypeCouch)
}

// NewTowerOfType creates a tower of the specified type
func NewTowerOfType(x, y float64, tt TowerType) *Tower {
	stats := TowerStatTable[tt]
	return &Tower{
		pos:            path.Vector2D{X: x, Y: y},
		rangeRadius:    stats.RangeRadius,
		damage:         stats.Damage,
		cooldown:       float64(stats.Cooldown),
		size:           stats.Size,
		towerType:      tt,
		stats:          stats,
		explosionArmed: tt == TypePrematureBomb,
	}
}

// Update finds targets and shoots. Returns any spawned bullets.
func (t *Tower) Update(enemies []*Enemy, frameCount int, midpoint path.Vector2D, speedMult float64) []*Bullet {
	if t.lastShotCD > 0 {
		t.lastShotCD -= speedMult
		if t.lastShotCD < 0 {
			t.lastShotCD = 0
		}
	}
	switch t.towerType {
	case TypeStereotype:
		return t.updateAura(enemies)
	case TypeLoveBomb:
		return t.updateLaser(enemies, midpoint, speedMult)
	case TypePrematureBomb:
		return t.updateExplosion(enemies, midpoint)
	case TypeEvilTongue:
		return t.updateTongue(enemies, midpoint)
	case TypePet:
		return t.updateCloud(enemies, midpoint)
	case TypeJealousJolt:
		return t.updateChain(enemies, midpoint)
	case TypeSelfDoubt:
		return t.updateSelfDoubt(enemies, midpoint)
	case TypePhone:
		return t.updatePhone(enemies, midpoint)
	default: // Couch (standard single-target)
		return t.updateStandard(enemies, midpoint)
	}
}

func (t *Tower) updateStandard(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBullet(t.pos, t.target, t.damage, BulletHoming, t.towerType)
		b.speed = 600
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updateTongue(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBullet(t.pos, t.target, t.damage, BulletTongue, t.towerType)
		b.speed = 600
		b.TongueOrigin = t.pos
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updateSelfDoubt(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if !t.canShootRaw() {
		return nil
	}
	t.target = t.findTargetSelfDoubt(enemies, midpoint)
	if t.target == nil {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBullet(t.pos, t.target, t.damage, BulletHoming, t.towerType)
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updateCloud(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBulletPos(t.pos, t.target.Position(), t.damage, BulletAoECloud, t.towerType)
		b.speed = 800
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updateChain(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBullet(t.pos, t.target, t.damage, BulletChain, t.towerType)
		b.ChainRemaining = 3
		b.ChainRange = 80
		b.ChainDmgDecay = 0.75
		b.ChainBounces = append(b.ChainBounces, t.target)
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updateAura(enemies []*Enemy) []*Bullet {
	t.auraDmgAccum += t.stats.Damage
	dealDamage := int(t.auraDmgAccum)
	t.auraDmgAccum -= float64(dealDamage)
	for _, e := range enemies {
		if !e.IsActive() {
			continue
		}
		if t.distanceToEnemy(e) <= t.rangeRadius {
			if dealDamage > 0 {
				t.DamageDealt += float64(dealDamage)
				if e.TakeDamage(dealDamage, CatStrife, t.pos.X, t.pos.Y) {
					t.PendingRewards += e.Reward()
				}
			}
		}
	}
	return nil
}

func (t *Tower) updateLaser(enemies []*Enemy, midpoint path.Vector2D, speedMult float64) []*Bullet {
	if t.BeamTarget != nil && t.BeamTarget.IsActive() && t.distanceToEnemy(t.BeamTarget) <= t.rangeRadius {
		t.beamTickAccum += speedMult
		for t.beamTickAccum >= 6 {
			t.beamTickAccum -= 6
			t.beamFocusFrames++
			ramp := 1.0 + float64(t.beamFocusFrames)*0.03
			if ramp > 3.0 {
				ramp = 3.0
			}
			dmg := int(t.stats.Damage*ramp + 0.5)
			t.DamageDealt += float64(dmg)
			if t.BeamTarget.TakeDamage(dmg, CatFear, t.pos.X, t.pos.Y) {
				t.PendingRewards += t.BeamTarget.Reward()
			}
			t.BeamFearAccum++
		}
		if t.BeamFearAccum >= 30 {
			t.BeamTarget = nil
			t.BeamFearAccum = 0
			t.beamFocusFrames = 0
			t.lastShotCD = 15
		}
		return nil
	}

	t.BeamTarget = nil
	t.BeamFearAccum = 0
	t.beamFocusFrames = 0

	if t.lastShotCD > 0 {
		return nil
	}

	t.target = t.findTargetDefault(enemies, midpoint)
	if t.target != nil {
		t.BeamTarget = t.target
		t.beamTickAccum = 0
	}
	return nil
}

func (t *Tower) updateExplosion(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DamageDealt += t.damage
		b := NewBullet(t.pos, t.target, t.damage, BulletHoming, t.towerType)
		b.speed = 300
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) updatePhone(enemies []*Enemy, midpoint path.Vector2D) []*Bullet {
	if t.target == nil || !t.target.IsActive() || t.distanceToEnemy(t.target) > t.rangeRadius {
		t.target = t.findTargetDefault(enemies, midpoint)
	}
	if t.target != nil && t.canShoot() {
		t.lastShotCD = t.cooldown
		t.DroneDeployed = true
		b := NewBullet(t.pos, t.target, t.damage, BulletDrone, t.towerType)
		b.lifetime = 9999
		b.speed = 600
		b.DroneTickInterval = 30
		b.DroneOrbitAngle = rand.Float64() * 2 * math.Pi
		b.DroneOrbitSpeed = 2.5
		b.DroneOrbitA = 45.0
		b.DroneOrbitB = 30.0
		b.SourceTower = t
		return []*Bullet{b}
	}
	return nil
}

func (t *Tower) findTargetDefault(enemies []*Enemy, midpoint path.Vector2D) *Enemy {
	var best *Enemy
	bestMidDist := math.MaxFloat64
	for _, enemy := range enemies {
		if !enemy.IsActive() {
			continue
		}
		enemyPos := enemy.Position()
		dx := enemyPos.X - t.pos.X
		dy := enemyPos.Y - t.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > t.rangeRadius {
			continue
		}
		midDx := enemyPos.X - midpoint.X
		midDy := enemyPos.Y - midpoint.Y
		midDist := math.Sqrt(midDx*midDx + midDy*midDy)
		if midDist < bestMidDist {
			bestMidDist = midDist
			best = enemy
		}
	}
	if best != nil {
		return best
	}
	var closest *Enemy
	minDist := t.rangeRadius
	for _, enemy := range enemies {
		if !enemy.IsActive() {
			continue
		}
		dist := t.distanceToEnemy(enemy)
		if dist < minDist {
			minDist = dist
			closest = enemy
		}
	}
	return closest
}

func (t *Tower) findTargetSelfDoubt(enemies []*Enemy, midpoint path.Vector2D) *Enemy {
	var best *Enemy
	bestMidDist := math.MaxFloat64
	for _, enemy := range enemies {
		if !enemy.IsActive() || enemy.IsSlowed() {
			continue
		}
		enemyPos := enemy.Position()
		dx := enemyPos.X - t.pos.X
		dy := enemyPos.Y - t.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > t.rangeRadius {
			continue
		}
		midDx := enemyPos.X - midpoint.X
		midDy := enemyPos.Y - midpoint.Y
		midDist := math.Sqrt(midDx*midDx + midDy*midDy)
		if midDist < bestMidDist {
			bestMidDist = midDist
			best = enemy
		}
	}
	if best != nil {
		return best
	}
	return t.findTargetDefault(enemies, midpoint)
}

func (t *Tower) canShoot() bool {
	return t.lastShotCD == 0 && t.target != nil
}

func (t *Tower) canShootRaw() bool {
	return t.lastShotCD == 0
}

func (t *Tower) distanceToEnemy(enemy *Enemy) float64 {
	pos := enemy.Position()
	dx := pos.X - t.pos.X
	dy := pos.Y - t.pos.Y
	return math.Sqrt(dx*dx + dy*dy)
}

// Position returns the tower's position
func (t *Tower) Position() path.Vector2D {
	return t.pos
}

// RangeRadius returns the tower's effective range radius
func (t *Tower) RangeRadius() float64 {
	return t.rangeRadius
}

// Kills returns the number of enemies this tower has killed
func (t *Tower) Kills() int {
	return t.kills
}

func (t *Tower) GridCell() (int, int) {
	return t.gridCol, t.gridRow
}

func (t *Tower) SetGridCell(col, row int) {
	t.gridCol = col
	t.gridRow = row
}

// Draw renders the tower
func (t *Tower) Draw(screen *ebiten.Image) {
	halfSize := t.size / 2

	// Draw tower range (faint circle)
	vector.StrokeCircle(
		screen,
		float32(t.pos.X), float32(t.pos.Y),
		float32(t.rangeRadius),
		1,
		color.RGBA{R: 100, G: 100, B: 255, A: 50},
		false,
	)

	// Draw tower as a blue square
	vector.DrawFilledRect(
		screen,
		float32(t.pos.X-halfSize), float32(t.pos.Y-halfSize),
		float32(t.size), float32(t.size),
		color.RGBA{R: 50, G: 100, B: 220, A: 255},
		false,
	)

	// Draw border
	vector.StrokeRect(
		screen,
		float32(t.pos.X-halfSize), float32(t.pos.Y-halfSize),
		float32(t.size), float32(t.size),
		2,
		color.RGBA{R: 30, G: 70, B: 180, A: 255},
		false,
	)

	// Draw target line if we have a target
	if t.target != nil && t.target.IsActive() {
		targetPos := t.target.Position()
		vector.StrokeLine(
			screen,
			float32(t.pos.X), float32(t.pos.Y),
			float32(targetPos.X), float32(targetPos.Y),
			1,
			color.RGBA{R: 255, G: 255, B: 0, A: 100},
			false,
		)
	}
}

// GetTowerCost returns the cost of the given tower type
func GetTowerCost(tt TowerType) int {
	if stats, ok := TowerStatTable[tt]; ok {
		return stats.Cost
	}
	return TowerCost
}
