package wave

import (
	"anticupid/entities"
	"anticupid/path"
	"math/rand/v2"
)

// SpawnBatch defines a group of enemies to spawn
type SpawnBatch struct {
	MenCount   int
	WomenCount int
	EnemyType  entities.EnemyType
	PauseAfter float64 // seconds after this batch completes
}

// Wave manages spawning enemies from batches
type Wave struct {
	number       int
	batches      []SpawnBatch
	batchIndex   int
	menInBatch   int
	womenInBatch int
	spawnTimer   float64
	pauseTimer   float64
	onPause      bool
	pathLeft     *path.Path
	pathRight    *path.Path
	rng          *rand.Rand
}

const (
	SpawnInterval = 0.1 // seconds between individual enemy spawns
)

// NewWave creates a new wave from batch definitions
func NewWave(number int, pathLeft, pathRight *path.Path, batches []SpawnBatch) *Wave {
	return &Wave{
		number:      number,
		batches:     batches,
		batchIndex:  0,
		spawnTimer:  0,
		pauseTimer:  0,
		onPause:     false,
		pathLeft:    pathLeft,
		pathRight:   pathRight,
		rng:         rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())),
	}
}

// SpawnOffscreenPos returns the entry cell center (first waypoint).
// The actual spawn offset is added by NewEnemyWithType.
func SpawnOffscreenPos(p *path.Path, rng *rand.Rand) path.Vector2D {
	return p.GetStart()
}

// Update spawns enemies based on batch configuration
func (w *Wave) Update(dt float64) []*entities.Enemy {
	var spawned []*entities.Enemy

	if w.IsComplete() {
		return nil
	}

	if w.onPause {
		w.pauseTimer -= dt
		if w.pauseTimer <= 0 {
			w.onPause = false
			w.batchIndex++
		}
		return nil
	}

	if w.batchIndex >= len(w.batches) {
		return nil
	}

	batch := w.batches[w.batchIndex]

	w.spawnTimer -= dt
	for w.spawnTimer <= 0 && w.batchIndex < len(w.batches) &&
		(w.menInBatch < w.batches[w.batchIndex].MenCount || w.womenInBatch < w.batches[w.batchIndex].WomenCount) {
		w.spawnTimer += SpawnInterval

		if w.menInBatch < batch.MenCount && w.womenInBatch < batch.WomenCount {
			menRemaining := batch.MenCount - w.menInBatch
			womenRemaining := batch.WomenCount - w.womenInBatch
			spawnedCount := w.menInBatch + w.womenInBatch

			if menRemaining > womenRemaining && (spawnedCount%2 == 0) {
				spawned = append(spawned, w.spawnMan())
			} else if womenRemaining > menRemaining && (spawnedCount%2 == 1) {
				spawned = append(spawned, w.spawnWoman())
			} else if spawnedCount%2 == 0 {
				spawned = append(spawned, w.spawnMan())
			} else {
				spawned = append(spawned, w.spawnWoman())
			}
		} else if w.menInBatch < batch.MenCount {
			spawned = append(spawned, w.spawnMan())
		} else if w.womenInBatch < batch.WomenCount {
			spawned = append(spawned, w.spawnWoman())
		}

		if w.menInBatch >= batch.MenCount && w.womenInBatch >= batch.WomenCount {
			if batch.PauseAfter > 0 {
				w.onPause = true
				w.pauseTimer = batch.PauseAfter
				w.menInBatch = 0
				w.womenInBatch = 0
			} else {
				w.batchIndex++
				w.menInBatch = 0
				w.womenInBatch = 0
			}
		}
	}

	return spawned
}

func (w *Wave) spawnMan() *entities.Enemy {
	w.menInBatch++
	pos := SpawnOffscreenPos(w.pathLeft, w.rng)
	batch := w.batches[w.batchIndex]
	return entities.NewEnemyWithType(w.pathLeft, entities.Male, pos, batch.EnemyType)
}

func (w *Wave) spawnWoman() *entities.Enemy {
	w.womenInBatch++
	pos := SpawnOffscreenPos(w.pathRight, w.rng)
	batch := w.batches[w.batchIndex]
	return entities.NewEnemyWithType(w.pathRight, entities.Female, pos, batch.EnemyType)
}

// NewExtraPair spawns a man and a woman off-screen using the wave's paths
func (w *Wave) NewExtraPair(enemyType entities.EnemyType) (*entities.Enemy, *entities.Enemy) {
	manPos := SpawnOffscreenPos(w.pathLeft, w.rng)
	womanPos := SpawnOffscreenPos(w.pathRight, w.rng)
	man := entities.NewEnemyWithType(w.pathLeft, entities.Male, manPos, enemyType)
	woman := entities.NewEnemyWithType(w.pathRight, entities.Female, womanPos, enemyType)
	return man, woman
}

// IsComplete returns whether the wave has finished all batches
func (w *Wave) IsComplete() bool {
	return w.batchIndex >= len(w.batches) && !w.onPause
}

// Number returns the wave number
func (w *Wave) Number() int {
	return w.number
}

// TotalMen returns total men across all batches
func (w *Wave) TotalMen() int {
	total := 0
	for _, b := range w.batches {
		total += b.MenCount
	}
	return total
}

// TotalWomen returns total women across all batches
func (w *Wave) TotalWomen() int {
	total := 0
	for _, b := range w.batches {
		total += b.WomenCount
	}
	return total
}
