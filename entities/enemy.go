package entities

import (
	"anticupid/path"
	"image/color"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Gender represents enemy gender
type Gender int

const (
	Male   Gender = iota
	Female
)

// EnemyType represents the enemy archetype
type EnemyType int

const (
	TypeNormis    EnemyType = iota // base
	TypeBusiness                   // fast, high attract
	TypeExtrovert                  // fast, high attract
	TypeStalker                    // tanky, slow
	TypeRich                       // elite
	TypeCelebrity                  // elite
	TypeLoveMonster                // boss
)

// EnemyStats holds per-type constants
type EnemyStats struct {
	Name         string
	HP           int
	Speed        float64
	Radius       float64
	Reward       int
	Wobble       bool
	WobbleMult   float64
	AttractRadius float64
	AttractMult  float64
	CoupleHearts int
	SlothMult    float64
	StrifeMult   float64
	FearMult     float64
	BodyColor    color.RGBA
	HeadColor    color.RGBA
	Emoji        string
	Description  string
	Tag          string
}

var EnemyStatsMap = map[EnemyType]EnemyStats{}

// RNG is the deterministic random source for enemy spawn wobble.
// Set before spawning enemies. If nil, falls back to global rand.
var RNG *rand.Rand



// Enemy represents an enemy that travels along the path
type Enemy struct {
	pos        path.Vector2D
	centerX    float64 // path centerline X
	centerY    float64 // path centerline Y
	offsetX    float64 // world offset X (constant per unit)
	offsetY    float64 // world offset Y
	hp         int
	maxHp      int
	speed      float64
	waypoint   int
	active     bool
	reachedEnd bool
	path       *path.Path
	radius     float64
	gender     Gender
	enemyType  EnemyType
	stats      EnemyStats
	terrainImmunity int // bitmask: 1=Sloth, 2=Strife, 4=Fear
	effects         []ActiveEffect

	deathActive     bool
	deathCategory   TowerCategory
	deathTargetX    float64
	deathTargetY    float64
	deathTimer      float64
	deathWasRumored bool
	deathExploded   bool
	deathCharged    bool // killed by Jealous Jolt — ghost explodes on contact with opposite gender
	walkPhase       float64
	facingRight     bool

	mutualSlow float64 // temporary speed multiplier from gender attraction (0 if none)
}

const (
	EnemyRadius    = 12.0
	EnemyHp        = 300
	EnemySpeed     = 50.0  // Pixels per second
	MoneyReward    = 10
	AttractRadius  = 60.0  // Gender attraction detection radius
	RoadHalfWidth  = 45.0  // Half-width of road for clamping

	// Physical footprint: body triangle.
	// Head is decorative and may overlap other sprites.
	FootprintHalfWidth = EnemyRadius * 0.7   // widest part of the body triangle
	FootprintTopRel    = -EnemyRadius * 0.15 // Y offset from center to top of body
	FootprintBotRel    = EnemyRadius * 0.65  // Y offset from center to bottom of body
)

// NewEnemy creates a new enemy of type Normis at the start of the path
func NewEnemy(p *path.Path, gender Gender, startPos path.Vector2D) *Enemy {
	return NewEnemyWithType(p, gender, startPos, TypeNormis)
}

// NewEnemyWithType creates a new enemy of the given type
func NewEnemyWithType(p *path.Path, gender Gender, startPos path.Vector2D, enemyType EnemyType) *Enemy {
	stats := EnemyStatsMap[enemyType]
	rng := RNG
	if rng == nil {
		rng = rand.New(rand.NewSource(0))
	}
	ox := (rng.Float64()*2 - 1) * RoadHalfWidth * 0.7
	oy := (rng.Float64()*2 - 1) * RoadHalfWidth * 0.7
	return &Enemy{
		pos:     path.Vector2D{X: startPos.X + ox, Y: startPos.Y + oy},
		centerX: startPos.X,
		centerY: startPos.Y,
		offsetX: ox,
		offsetY: oy,
		hp:      stats.HP,
		maxHp:   stats.HP,
		speed:   stats.Speed,
		waypoint:   0,
		active:     true,
		reachedEnd: false,
		path:       p,
		radius:     stats.Radius,
		gender:     gender,
		enemyType:  enemyType,
		stats:      stats,
	}
}

// Gender returns the enemy's gender
func (e *Enemy) Gender() Gender {
	return e.gender
}

// EnemyType returns the enemy's archetype
func (e *Enemy) EnemyType() EnemyType {
	return e.enemyType
}

// Stats returns the enemy's stat block
func (e *Enemy) Stats() EnemyStats {
	return e.stats
}

// Reward returns the gold reward for killing this enemy
func (e *Enemy) Reward() int {
	return e.stats.Reward
}

// CoupleHearts returns the hearts penalty when this enemy forms a couple
func (e *Enemy) CoupleHearts() int {
	return e.stats.CoupleHearts
}

// IsRumored returns whether the enemy has the rumored effect
func (e *Enemy) IsRumored() bool {
	return HasRumored(e.effects)
}

// IsSlowed returns whether the enemy has the slowed effect
func (e *Enemy) IsSlowed() bool {
	return HasEffect(e.effects, EffectSlowed)
}

// ApplySlow applies the slowed effect
func (e *Enemy) ApplySlow(amount, duration float64) {
	ApplyEffect(&e.effects, ActiveEffect{
		Effect: EffectSlowed, Remaining: duration, Value: amount,
	})
}

// SetRumored applies the rumored effect
func (e *Enemy) SetRumored(duration float64) {
	ApplyEffect(&e.effects, ActiveEffect{
		Effect: EffectRumored, Remaining: duration,
	})
}

// IsDeathCharged returns true if this enemy's ghost is charged (Jealous Jolt kill)
func (e *Enemy) IsDeathCharged() bool {
	return e.deathActive && e.deathCharged
}

// SetDeathCharged marks this death animation as charged
func (e *Enemy) SetDeathCharged() {
	e.deathCharged = true
}

// ApplyHaste applies the hasted effect
func (e *Enemy) ApplyHaste(duration, amount float64) {
	ApplyEffect(&e.effects, ActiveEffect{
		Effect: EffectHasted, Remaining: duration, Value: amount,
	})
}

// EffectsPtr returns a pointer to the effects slice for ApplyEffect
func (e *Enemy) EffectsPtr() *[]ActiveEffect {
	return &e.effects
}

// Update moves the enemy along the path, applying type-specific behaviour and effects.
func (e *Enemy) Update(dt float64) bool {
	if !e.active {
		return false
	}

	if e.deathActive {
		return e.updateDeathAnimation(dt)
	}

	e.mutualSlow = 0 // reset mutual slow each frame; attraction loop sets it for next frame

	e.effects = TickEffects(e.effects, dt)

	if e.waypoint >= e.path.WaypointCount()-1 {
		e.active = false
		e.reachedEnd = true
		return true
	}

	e.moveAlongPath(dt)
	return true
}

func (e *Enemy) moveAlongPath(dt float64) {
	current := e.path.GetWaypoint(e.waypoint)
	next := e.path.GetWaypoint(e.waypoint + 1)

	dx := next.X - current.X
	dy := next.Y - current.Y
	segLen := math.Sqrt(dx*dx + dy*dy)
	if segLen == 0 {
		e.waypoint++
		return
	}

	dirX := dx / segLen
	dirY := dy / segLen
	if math.Abs(dirX) > 0.01 {
		e.facingRight = dirX >= 0
	}

	speedMod := EffectiveSpeedModifier(e.effects)
	if e.mutualSlow > 0 && e.mutualSlow < speedMod {
		speedMod = e.mutualSlow
	}
	moveDist := e.speed * speedMod * dt

	e.centerX += dirX * moveDist
	e.centerY += dirY * moveDist

	e.pos.X = e.centerX + e.offsetX
	e.pos.Y = e.centerY + e.offsetY

	e.walkPhase += moveDist * 0.12

	remainingOnAxis := (next.X-e.centerX)*dirX + (next.Y-e.centerY)*dirY
	if remainingOnAxis <= 0 {
		e.waypoint++
	}
}

func (e *Enemy) updateDeathAnimation(dt float64) bool {
	ghostSpeed := 60.0
	moveDist := ghostSpeed * dt
	e.walkPhase += moveDist * 0.12

	switch e.deathCategory {
	case CatSloth:
		dx := e.deathTargetX - e.pos.X
		dy := e.deathTargetY - e.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 4 {
			e.active = false
			return false
		}
		e.pos.X += dx / dist * moveDist
		e.pos.Y += dy / dist * moveDist
		e.centerX = e.pos.X - e.offsetX
		e.centerY = e.pos.Y - e.offsetY

	case CatFear:
		if e.waypoint <= 0 {
			e.active = false
			return false
		}
		if e.waypoint >= e.path.WaypointCount()-1 {
			e.active = false
			return false
		}
		current := e.path.GetWaypoint(e.waypoint)
		next := e.path.GetWaypoint(e.waypoint + 1)
		dx := next.X - current.X
		dy := next.Y - current.Y
		segLen := math.Sqrt(dx*dx + dy*dy)
		if segLen == 0 {
			e.waypoint--
			return true
		}
		dirX := dx / segLen
		dirY := dy / segLen
		e.centerX -= dirX * moveDist
		e.centerY -= dirY * moveDist
		e.pos.X = e.centerX + e.offsetX
		e.pos.Y = e.centerY + e.offsetY
		if (e.centerX-current.X)*dirX+(e.centerY-current.Y)*dirY <= 0 {
			e.waypoint--
		}

	case CatStrife:
		if e.waypoint >= e.path.WaypointCount()-1 {
			e.active = false
			return false
		}
		current := e.path.GetWaypoint(e.waypoint)
		next := e.path.GetWaypoint(e.waypoint + 1)
		dx := next.X - current.X
		dy := next.Y - current.Y
		segLen := math.Sqrt(dx*dx + dy*dy)
		if segLen == 0 {
			e.waypoint++
			return true
		}
		dirX := dx / segLen
		dirY := dy / segLen
		e.centerX += dirX * moveDist
		e.centerY += dirY * moveDist
		e.pos.X = e.centerX + e.offsetX
		e.pos.Y = e.centerY + e.offsetY
		if (next.X-e.centerX)*dirX+(next.Y-e.centerY)*dirY <= 0 {
			e.waypoint++
		}
	}

	return true
}

// NudgeToward applies a gentle attraction force toward a target position.
// Overrides offsetX/Y so the enemy moves toward the opposite gender.
func (e *Enemy) NudgeToward(target path.Vector2D, strength float64, dt float64) {
	if !e.active {
		return
	}
	dx := target.X - e.pos.X
	dy := target.Y - e.pos.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist < 1 {
		return
	}
	nx := (dx / dist) * strength * dt
	ny := (dy / dist) * strength * dt
	e.offsetX += nx
	e.offsetY += ny
}

// ClampToRoad pushes the enemy back onto the road if it drifted off.
// Highest priority — overrides any offset changes from NudgeToward.
func (e *Enemy) ClampToRoad() {
	closest := e.path.ClosestPointOnPath(e.pos)
	dx := e.pos.X - closest.X
	dy := e.pos.Y - closest.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist > RoadHalfWidth {
		ratio := RoadHalfWidth / dist
		newX := closest.X + dx*ratio
		newY := closest.Y + dy*ratio
		e.offsetX += newX - e.pos.X
		e.offsetY += newY - e.pos.Y
		e.pos.X = newX
		e.pos.Y = newY
	}
}

func (e *Enemy) SetTerrainImmunity(category TowerCategory) {
	switch category {
	case CatSloth:
		e.terrainImmunity |= 1
	case CatStrife:
		e.terrainImmunity |= 2
	case CatFear:
		e.terrainImmunity |= 4
	}
}

func (e *Enemy) ClearTerrainImmunity() {
	e.terrainImmunity = 0
}

func (e *Enemy) HasTerrainImmunity(category TowerCategory) bool {
	switch category {
	case CatSloth:
		return e.terrainImmunity&1 != 0
	case CatStrife:
		return e.terrainImmunity&2 != 0
	case CatFear:
		return e.terrainImmunity&4 != 0
	}
	return false
}

// TakeDamage reduces the enemy's HP. Returns true if enemy died.
func (e *Enemy) TakeDamage(damage int, category TowerCategory, killerX float64, killerY float64) bool {
	if e.deathActive {
		return false
	}
	if e.HasTerrainImmunity(category) {
		return false
	}
	mult := 1.0
	switch category {
	case CatSloth:
		mult = e.stats.SlothMult
	case CatStrife:
		mult = e.stats.StrifeMult
	case CatFear:
		mult = e.stats.FearMult
	}
	effective := int(float64(damage)*mult + 0.5)
	if effective <= 0 {
		return false
	}
	e.hp -= effective
	if e.hp <= 0 {
		e.startDeathAnimation(category, killerX, killerY)
		return true
	}
	return false
}

func (e *Enemy) startDeathAnimation(cat TowerCategory, kx, ky float64) {
	e.deathActive = true
	e.deathCategory = cat
	e.deathWasRumored = HasRumored(e.effects)
	switch cat {
	case CatSloth:
		e.deathTargetX = kx
		e.deathTargetY = ky
	case CatFear:
		if e.waypoint > 0 {
			wp := e.path.GetWaypoint(e.waypoint - 1)
			e.deathTargetX, e.deathTargetY = wp.X, wp.Y
		} else {
			wp := e.path.GetWaypoint(0)
			e.deathTargetX, e.deathTargetY = wp.X, wp.Y
		}
	case CatStrife:
		if e.waypoint < e.path.WaypointCount()-1 {
			wp := e.path.GetWaypoint(e.waypoint + 1)
			e.deathTargetX, e.deathTargetY = wp.X, wp.Y
		} else {
			wp := e.path.GetWaypoint(e.path.WaypointCount() - 1)
			e.deathTargetX, e.deathTargetY = wp.X, wp.Y
		}
	}
}

// IsActive returns whether the enemy is still active (alive, not in death animation)
func (e *Enemy) IsActive() bool {
	return e.active && !e.deathActive
}

func (e *Enemy) IsAnimating() bool {
	return e.active && e.deathActive
}

func (e *Enemy) ShouldExplodeNow() bool {
	return e.deathActive && e.deathWasRumored && e.deathCategory == CatStrife && !e.deathExploded
}

func (e *Enemy) MarkExploded() {
	e.deathExploded = true
}

// Center returns the enemy's path centerline position (before lateral offset)
func (e *Enemy) Center() path.Vector2D {
	return path.Vector2D{X: e.centerX, Y: e.centerY}
}

// SetMutualSlow sets the mutual attraction speed multiplier (0 to clear).
func (e *Enemy) SetMutualSlow(slow float64) {
	e.mutualSlow = slow
}

// SetActive sets the enemy's active state
func (e *Enemy) SetActive(active bool) {
	e.active = active
}

// ReachedEnd returns whether the enemy reached the end of the path
func (e *Enemy) ReachedEnd() bool {
	return e.reachedEnd
}

// Position returns the enemy's current position
func (e *Enemy) Position() path.Vector2D {
	return e.pos
}

// SetPosition sets the enemy's position (used by hard boundary clamping).
func (e *Enemy) SetPosition(x, y float64) {
	e.offsetX += x - e.pos.X
	e.offsetY += y - e.pos.Y
	e.pos.X = x
	e.pos.Y = y
}

// FootprintRect returns the bounding box of the physical footprint
// (body triangle). The head (circle above) is decorative and excluded.
func (e *Enemy) FootprintRect() (minX, minY, maxX, maxY float64) {
	return e.pos.X - FootprintHalfWidth,
		e.pos.Y + FootprintTopRel,
		e.pos.X + FootprintHalfWidth,
		e.pos.Y + FootprintBotRel
}

// FootprintCorners returns the four corners of the footprint bounding box.
func (e *Enemy) FootprintCorners() [4][2]float64 {
	minX, minY, maxX, maxY := e.FootprintRect()
	return [4][2]float64{
		{minX, minY},
		{maxX, minY},
		{minX, maxY},
		{maxX, maxY},
	}
}

// HP returns the current hit points
func (e *Enemy) HP() int {
	return e.hp
}

// MaxHP returns the maximum hit points
func (e *Enemy) MaxHP() int {
	return e.maxHp
}

// Speed returns the base movement speed
func (e *Enemy) Speed() float64 {
	return e.speed
}

// WalkPhase returns the current walk animation phase
func (e *Enemy) WalkPhase() float64 {
	return e.walkPhase
}

// FacingRight returns true if the enemy is moving rightward.
func (e *Enemy) FacingRight() bool {
	return e.facingRight
}

// GetEffects returns the current active effects on the enemy
func (e *Enemy) GetEffects() []ActiveEffect {
	return e.effects
}

// Draw renders the enemy
func (e *Enemy) Draw(screen *ebiten.Image) {
	if !e.active {
		return
	}

	alpha := 1.0
	if e.deathActive {
		alpha = 0.35
	}

	e.drawGenderShape(screen, e.pos.X, e.pos.Y, 1.0, alpha)

	// Death-charged visual: pulsing golden aura on Jealous Jolt ghost
	if e.deathCharged && e.deathActive {
		chargePulse := 0.7 + math.Sin(float64(ebiten.ActualTPS())*0.1+float64(e.hp))*0.3
		auraR := float32(e.radius*1.8 + 4*chargePulse)
		chargeAlpha := uint8(80 + uint8(chargePulse*60))
		vector.StrokeCircle(screen, float32(e.pos.X), float32(e.pos.Y), auraR, 2,
			color.RGBA{R: 255, G: 215, B: 0, A: chargeAlpha}, false)
		vector.DrawFilledCircle(screen, float32(e.pos.X), float32(e.pos.Y), auraR*0.6,
			color.RGBA{R: 255, G: 220, B: 50, A: chargeAlpha / 3}, false)
	}

	if e.deathActive {
		return
	}

	// Draw HP bar
	barWidth := float32(e.radius * 2)
	barHeight := float32(4.0)
	barX := float32(e.pos.X - e.radius)
	barY := float32(e.pos.Y - e.radius - 8)

	vector.DrawFilledRect(
		screen,
		barX, barY,
		barWidth, barHeight,
		color.RGBA{R: 100, G: 0, B: 0, A: 255},
		false,
	)

	healthPercent := float32(e.hp) / float32(e.maxHp)
	vector.DrawFilledRect(
		screen,
		barX, barY,
		barWidth*healthPercent, barHeight,
		color.RGBA{R: 0, G: 200, B: 0, A: 255},
		false,
	)
}

var entityWhiteTex *ebiten.Image

func getEntityWhiteTex() *ebiten.Image {
	if entityWhiteTex == nil {
		entityWhiteTex = ebiten.NewImage(1, 1)
		entityWhiteTex.WritePixels([]byte{255, 255, 255, 255})
	}
	return entityWhiteTex
}

func drawFilledTriangle(screen *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, col color.RGBA) {
	tex := getEntityWhiteTex()
	vertices := []ebiten.Vertex{
		{DstX: x1, DstY: y1, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
		{DstX: x2, DstY: y2, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
		{DstX: x3, DstY: y3, SrcX: 0, SrcY: 0, ColorR: float32(col.R) / 255, ColorG: float32(col.G) / 255, ColorB: float32(col.B) / 255, ColorA: float32(col.A) / 255},
	}
	screen.DrawTriangles(vertices, []uint16{0, 1, 2}, tex, nil)
}

// drawTrapezoid renders a filled trapezoid centered on cx with top/bottom widths.
func drawTrapezoid(screen *ebiten.Image, cx, topY, botY, topW, botW float32, col color.RGBA) {
	tex := getEntityWhiteTex()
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

// drawGenderShape renders an articulated figure with head, torso, arms, and legs.
func (e *Enemy) drawGenderShape(screen *ebiten.Image, cx, cy float64, sizeScale float64, alpha float64) {
	bodyColor := e.stats.BodyColor
	headColor := e.stats.HeadColor
	bodyColor.A = uint8(float64(bodyColor.A) * alpha)
	headColor.A = uint8(float64(headColor.A) * alpha)

	// Wobble — subtle horizontal sway
	wobble := math.Sin(e.walkPhase*2) * float64(e.radius) * sizeScale * 0.12
	cx += wobble

	cxf := float32(cx)
	cyf := float32(cy)
	rf := float32(e.radius * sizeScale)

	// Head — circle above torso
	headR := rf * 0.38
	headY := cyf - rf*0.52
	vector.DrawFilledCircle(screen, cxf, headY, headR, headColor, false)

	// Torso — trapezoid: male wider at shoulders, female wider at hips
	shoulderW := rf * 0.65
	hipW := rf * 0.50
	if e.gender == Female {
		shoulderW = rf * 0.50
		hipW = rf * 0.65
	}
	torsoTopY := cyf - rf*0.18
	torsoBotY := cyf + rf*0.18
	drawTrapezoid(screen, cxf, torsoTopY, torsoBotY, shoulderW, hipW, bodyColor)

	// Walk phase
	phase := float32(e.walkPhase)

	// Legs — scissor motion from hip
	legLen := rf * 0.45
	legTopY := torsoBotY
	legSpread := rf * 0.35
	legThick := float32(2.0 * sizeScale)

	backX := cxf + float32(math.Sin(float64(phase)))*legSpread
	frontX := cxf + float32(math.Sin(float64(phase+math.Pi)))*legSpread
	legBotY := legTopY + legLen

	// Back leg (behind body)
	vector.StrokeLine(screen, cxf, legTopY, backX, legBotY, legThick, bodyColor, false)
	// Front leg (on top of body)
	vector.StrokeLine(screen, cxf, legTopY, frontX, legBotY, legThick, bodyColor, false)

	// Front arm (half-profile — arm swings near center of torso)
	armLen := rf * 0.35
	armSwing := float32(math.Sin(float64(phase+math.Pi))) * rf * 0.18
	armThick := float32(1.5 * sizeScale)
	vector.StrokeLine(screen, cxf+shoulderW*0.15, torsoTopY, cxf+shoulderW*0.15+armSwing, torsoTopY+armLen, armThick, bodyColor, false)
}
