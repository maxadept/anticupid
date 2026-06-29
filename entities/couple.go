package entities

import (
	"anticupid/path"
	"math"
	"math/rand"
)

const CoupleRadius = 30.0

// HeartParticle represents a floating heart in the couple animation.
type HeartParticle struct {
	X, Y   float64
	Vx, Vy float64
	Life   float64
	Alpha  uint8
}

// CoupleEffect represents a man+woman meeting animation
type CoupleEffect struct {
	pos          path.Vector2D
	timer        float64
	active       bool
	phase        int // 0=approach, 1=hearts, 2=fade
	totalHearts  int
	heartsSpawned int
	heartTimer   float64
	particles    []HeartParticle
	manType      EnemyType
	womanType    EnemyType
	manGender    Gender
	womanGender  Gender
}

// Pair represents a matched man+woman
type Pair struct {
	Man   *Enemy
	Woman *Enemy
}

// FindPairs detects man+woman pairs within CoupleRadius
func FindPairs(men, women []*Enemy) []Pair {
	matchedWomen := make([]bool, len(women))
	var pairs []Pair

	for _, man := range men {
		if !man.IsActive() {
			continue
		}
		manPos := man.Position()
		for j, woman := range women {
			if matchedWomen[j] || !woman.IsActive() {
				continue
			}
			womanPos := woman.Position()
			dx := womanPos.X - manPos.X
			dy := womanPos.Y - manPos.Y
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < CoupleRadius {
				matchedWomen[j] = true
				pairs = append(pairs, Pair{Man: man, Woman: woman})
				break
			}
		}
	}
	return pairs
}

// NewCoupleEffect creates a couple animation at midpoint of man and woman
func NewCoupleEffect(man, woman *Enemy, hearts int) *CoupleEffect {
	manPos := man.Position()
	womanPos := woman.Position()
	return &CoupleEffect{
		pos: path.Vector2D{
			X: (manPos.X + womanPos.X) / 2,
			Y: (manPos.Y + womanPos.Y) / 2,
		},
		timer:        0,
		active:       true,
		phase:        0,
		totalHearts:  hearts,
		manType:      man.EnemyType(),
		womanType:    woman.EnemyType(),
		manGender:    man.Gender(),
		womanGender:  woman.Gender(),
	}
}

// Update advances the couple animation
func (c *CoupleEffect) Update(dt float64) {
	if !c.active {
		return
	}

	c.timer += dt

	switch c.phase {
	case 0: // approach — 0.3 seconds
		if c.timer >= 0.3 {
			c.phase = 1
			c.timer = 0
			c.heartTimer = 0
		}
	case 1: // hearts fly up — ~0.15s per heart
		totalTime := 0.15 * float64(c.totalHearts)
		if totalTime < 0.4 {
			totalTime = 0.4
		}
		spawnInterval := totalTime / float64(c.totalHearts)
		if spawnInterval < 0.05 {
			spawnInterval = 0.05
		}
		for c.heartTimer >= spawnInterval && c.heartsSpawned < c.totalHearts {
			c.heartTimer -= spawnInterval
			c.heartsSpawned++
			c.particles = append(c.particles, HeartParticle{
				X:     (rand.Float64()*2 - 1) * 8,
				Y:     (rand.Float64()*2 - 1) * 4,
				Vx:    (rand.Float64()*2 - 1) * 15,
				Vy:    -(30 + rand.Float64()*40),
				Life:  0.8 + rand.Float64()*0.4,
				Alpha: 255,
			})
		}
		c.heartTimer += dt

		for i := range c.particles {
			c.particles[i].X += c.particles[i].Vx * dt
			c.particles[i].Y += c.particles[i].Vy * dt
			c.particles[i].Vy += 60 * dt
			c.particles[i].Life -= dt
			if c.particles[i].Life < 0 {
				c.particles[i].Alpha = 0
			} else if c.particles[i].Life < 0.2 {
				c.particles[i].Alpha = uint8(c.particles[i].Life / 0.2 * 255)
			}
		}

		if c.heartsSpawned >= c.totalHearts {
			allDead := true
			for _, p := range c.particles {
				if p.Alpha > 0 {
					allDead = false
					break
				}
			}
			if allDead && c.timer >= totalTime+0.5 {
				c.phase = 2
				c.timer = 0
			}
		}
	case 2: // fade out — 0.4 seconds
		if c.timer >= 0.4 {
			c.active = false
		}
	}
}

// IsActive returns whether the effect is still active
func (c *CoupleEffect) IsActive() bool {
	return c.active
}

// Position returns the world position of the couple effect
func (c *CoupleEffect) Position() path.Vector2D {
	return c.pos
}

// Phase returns the current animation phase (0, 1, or 2).
func (c *CoupleEffect) Phase() int { return c.phase }

// Timer returns the elapsed time in the current phase.
func (c *CoupleEffect) Timer() float64 { return c.timer }

// Progress returns phase progress from 0 to 1.
func (c *CoupleEffect) Progress() float64 {
	switch c.phase {
	case 0:
		return c.timer / 0.3
	case 1:
		return c.timer / (0.15*float64(c.totalHearts) + 0.5)
	case 2:
		return c.timer / 0.4
	}
	return 0
}

// Particles returns the current heart particles.
func (c *CoupleEffect) Particles() []HeartParticle { return c.particles }

// ManType returns the enemy type of the male participant.
func (c *CoupleEffect) ManType() EnemyType { return c.manType }

// WomanType returns the enemy type of the female participant.
func (c *CoupleEffect) WomanType() EnemyType { return c.womanType }

// ManGender returns the male participant's gender.
func (c *CoupleEffect) ManGender() Gender { return c.manGender }

// WomanGender returns the female participant's gender.
func (c *CoupleEffect) WomanGender() Gender { return c.womanGender }

// TotalHearts returns the number of hearts to spawn.
func (c *CoupleEffect) TotalHearts() int { return c.totalHearts }
