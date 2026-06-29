package entities

import (
	"anticupid/path"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BulletType represents projectile behaviour
type BulletType int

const (
	BulletHoming    BulletType = iota
	BulletAoECloud
	BulletChain
	BulletExplosion
	BulletTongue
	BulletDrone
)

// Bullet represents a projectile fired by a tower
type Bullet struct {
	pos        path.Vector2D
	target     *Enemy
	targetPos  path.Vector2D
	damage     float64
	speed      float64
	active     bool
	radius     float64
	bulletType BulletType
	sourceType TowerType
	sourcePosX float64
	sourcePosY float64
	SourceTower *Tower

	cloudRadius   float64
	cloudDuration float64
	cloudTimer    float64
	cloudActive   bool

	ChainBounces   []*Enemy
	ChainRemaining int
	ChainRange     float64
	ChainDmgDecay  float64

	TongueReturn bool
	TongueOrigin path.Vector2D

	DroneTickTimer    float64
	DroneTickInterval float64
	DroneRetryCooldown int
	DroneOrbitAngle    float64
	DroneOrbitSpeed    float64
	DroneOrbitA        float64
	DroneOrbitB        float64
	DroneVelX          float64
	DroneVelY          float64

	lifetime int
}

const (
	BulletRadius = 4.0
	BulletSpeed  = 400.0 // Pixels per second
)

// NewBullet creates a new bullet targeting an enemy
func NewBullet(startPos path.Vector2D, target *Enemy, damage float64, bType BulletType, sourceType TowerType) *Bullet {
	return &Bullet{
		pos:        startPos,
		target:     target,
		damage:     damage,
		speed:      BulletSpeed,
		active:     true,
		radius:     BulletRadius,
		bulletType: bType,
		sourceType: sourceType,
		sourcePosX: startPos.X,
		sourcePosY: startPos.Y,
	}
}

// NewBulletPos creates a bullet targeting a position (for AoE cloud)
func NewBulletPos(startPos path.Vector2D, targetPos path.Vector2D, damage float64, bType BulletType, sourceType TowerType) *Bullet {
	return &Bullet{
		pos:        startPos,
		targetPos:  targetPos,
		damage:     damage,
		speed:      BulletSpeed,
		active:     true,
		radius:     BulletRadius,
		bulletType: bType,
		sourceType: sourceType,
		sourcePosX: startPos.X,
		sourcePosY: startPos.Y,
		cloudRadius:   65,
		cloudDuration: 2.0,
		cloudTimer:    2.0,
	}
}

// Update moves the bullet. Returns true if it hit the target.
func (b *Bullet) Update(dt float64) bool {
	if !b.active {
		return false
	}
	if b.lifetime > 0 {
		b.lifetime--
		if b.lifetime == 0 {
			b.active = false
			return false
		}
	}

	switch b.bulletType {
	case BulletHoming:
		return b.updateHoming(dt)
	case BulletAoECloud:
		return b.updateCloud(dt)
	case BulletChain:
		return b.updateHoming(dt)
	case BulletExplosion:
		b.active = false
		return true
	case BulletTongue:
		return b.updateTongue(dt)
	case BulletDrone:
		return b.updateDrone(dt)
	}
	return false
}

func (b *Bullet) updateHoming(dt float64) bool {
	if b.target == nil || !b.target.IsActive() {
		if b.sourceType == TypePrematureBomb {
			b.active = false
			return true
		}
		b.active = false
		return false
	}
	targetPos := b.target.Position()
	dx := targetPos.X - b.pos.X
	dy := targetPos.Y - b.pos.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist == 0 || b.speed*dt >= dist {
		b.pos = targetPos
		b.active = false
		return true
	}
	b.pos.X += (dx / dist) * b.speed * dt
	b.pos.Y += (dy / dist) * b.speed * dt
	return false
}

func (b *Bullet) updateCloud(dt float64) bool {
	if !b.cloudActive {
		dx := b.targetPos.X - b.pos.X
		dy := b.targetPos.Y - b.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist == 0 || b.speed*dt >= dist {
			b.cloudActive = true
			b.pos = b.targetPos
			return true
		}
		b.pos.X += (dx / dist) * b.speed * dt
		b.pos.Y += (dy / dist) * b.speed * dt
		return false
	}
	b.cloudTimer -= dt
	if b.cloudTimer <= 0 {
		b.active = false
	}
	return false
}

func (b *Bullet) updateTongue(dt float64) bool {
	if !b.TongueReturn {
		if b.target == nil || !b.target.IsActive() {
			b.active = false
			return false
		}
		targetPos := b.target.Position()
		dx := targetPos.X - b.pos.X
		dy := targetPos.Y - b.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist == 0 || b.speed*dt >= dist {
			b.pos = targetPos
			b.TongueReturn = true
			return true
		}
		b.pos.X += (dx / dist) * b.speed * dt
		b.pos.Y += (dy / dist) * b.speed * dt
		return false
	}
	dx := b.TongueOrigin.X - b.pos.X
	dy := b.TongueOrigin.Y - b.pos.Y
	dist := math.Sqrt(dx*dx + dy*dy)
	if dist == 0 || b.speed*dt >= dist {
		b.active = false
		return false
	}
	b.pos.X += (dx / dist) * b.speed * dt
	b.pos.Y += (dy / dist) * b.speed * dt
	return false
}

func (b *Bullet) updateDrone(dt float64) bool {
	if b.target != nil && b.target.IsActive() {
		targetPos := b.target.Position()

		b.DroneOrbitAngle += b.DroneOrbitSpeed * dt
		orbitX := b.DroneOrbitA * math.Cos(b.DroneOrbitAngle)
		orbitY := b.DroneOrbitB * math.Sin(b.DroneOrbitAngle)
		desiredX := targetPos.X + orbitX
		desiredY := targetPos.Y + orbitY

		dx := desiredX - b.pos.X
		dy := desiredY - b.pos.Y
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist < 0.5 {
			b.DroneVelX = 0
			b.DroneVelY = 0
		} else {
			dirX := dx / dist
			dirY := dy / dist

			maxSpd := b.speed
			desiredSpd := dist * 3.0
			if desiredSpd > maxSpd {
				desiredSpd = maxSpd
			}
			if desiredSpd < 30 {
				desiredSpd = 30
			}

			desiredVelX := dirX * desiredSpd
			desiredVelY := dirY * desiredSpd

			steerFactor := 2.5
			b.DroneVelX += (desiredVelX - b.DroneVelX) * steerFactor * dt
			b.DroneVelY += (desiredVelY - b.DroneVelY) * steerFactor * dt
		}

		b.pos.X += b.DroneVelX * dt
		b.pos.Y += b.DroneVelY * dt

		b.DroneTickTimer += dt * 60
		if b.DroneTickTimer >= b.DroneTickInterval {
			b.DroneTickTimer -= b.DroneTickInterval
			return true
		}
		return false
	}

	homeX := b.sourcePosX
	homeY := b.sourcePosY
	hdx := homeX - b.pos.X
	hdy := homeY - b.pos.Y
	hdist := math.Sqrt(hdx*hdx + hdy*hdy)
	if hdist < 8 && b.DroneVelX*b.DroneVelX+b.DroneVelY*b.DroneVelY < 100 {
		b.pos.X = homeX
		b.pos.Y = homeY
		b.DroneVelX = 0
		b.DroneVelY = 0
		b.active = false
		return false
	}
	if hdist < 0.5 {
		b.DroneVelX = 0
		b.DroneVelY = 0
	} else {
		dirX := hdx / hdist
		dirY := hdy / hdist

		homeMaxSpd := b.speed * 0.5
		desiredSpd := hdist * 2.5
		if desiredSpd > homeMaxSpd {
			desiredSpd = homeMaxSpd
		}
		if desiredSpd < 20 {
			desiredSpd = 20
		}

		desiredVelX := dirX * desiredSpd
		desiredVelY := dirY * desiredSpd

		steerFactor := 3.0
		b.DroneVelX += (desiredVelX - b.DroneVelX) * steerFactor * dt
		b.DroneVelY += (desiredVelY - b.DroneVelY) * steerFactor * dt
	}
	b.pos.X += b.DroneVelX * dt
	b.pos.Y += b.DroneVelY * dt
	return false
}

// IsActive returns whether the bullet is still active
func (b *Bullet) IsActive() bool {
	return b.active
}

// Position returns the bullet's current position
func (b *Bullet) Position() path.Vector2D {
	return b.pos
}

// GetDamage returns the bullet's damage as float64
func (b *Bullet) GetDamage() float64 {
	return b.damage
}

// GetDamageRounded returns the bullet's damage rounded to nearest int
func (b *Bullet) GetDamageRounded() int {
	return int(b.damage + 0.5)
}

// SourceCategory returns the tower category that fired this bullet
func (b *Bullet) SourceCategory() TowerCategory {
	return TowerStatTable[b.sourceType].Category
}

func (b *Bullet) SourcePos() (float64, float64) {
	return b.sourcePosX, b.sourcePosY
}

func (b *Bullet) SourcePosX() float64 { return b.sourcePosX }
func (b *Bullet) SourcePosY() float64 { return b.sourcePosY }

// GetTarget returns the bullet's target
func (b *Bullet) GetTarget() *Enemy {
	return b.target
}

// SetTarget sets the bullet's target
func (b *Bullet) SetTarget(t *Enemy) {
	b.target = t
}

// SetSpeed sets the bullet's speed
func (b *Bullet) SetSpeed(s float64) {
	b.speed = s
}

// SetActive sets the bullet's active state
func (b *Bullet) SetActive(active bool) {
	b.active = active
}

// GetBulletType returns the bullet's behaviour type
func (b *Bullet) GetBulletType() BulletType {
	return b.bulletType
}

// SetBulletType sets the bullet's behaviour type
func (b *Bullet) SetBulletType(bt BulletType) {
	b.bulletType = bt
}

// GetSourceType returns which tower type fired this bullet
func (b *Bullet) GetSourceType() TowerType {
	return b.sourceType
}

// GetCloudActive returns whether the AoE cloud is active
func (b *Bullet) GetCloudActive() bool {
	return b.cloudActive
}

// GetCloudRadius returns the AoE cloud radius
func (b *Bullet) GetCloudRadius() float64 {
	return b.cloudRadius
}

// GetCloudTimer returns remaining cloud duration
func (b *Bullet) GetCloudTimer() float64 {
	return b.cloudTimer
}

// GetTargetPos returns the target position (for AoE/positional bullets)
func (b *Bullet) GetTargetPos() path.Vector2D {
	return b.targetPos
}

// GetTongueOrigin returns the origin position for tongue bullets.
func (b *Bullet) GetTongueOrigin() path.Vector2D {
	return b.TongueOrigin
}

// Draw renders the bullet
func (b *Bullet) Draw(screen *ebiten.Image) {
	if !b.active {
		return
	}

	// Draw bullet as a yellow circle
	vector.DrawFilledCircle(
		screen,
		float32(b.pos.X), float32(b.pos.Y),
		float32(b.radius),
		color.RGBA{R: 255, G: 255, B: 0, A: 255},
		false,
	)
}
