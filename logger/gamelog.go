package logger

import (
	"anticupid/entities"
	"anticupid/levels"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GameLog records gameplay events to a file in simulator-like format.
type GameLog struct {
	file    *os.File
	started time.Time

	levelNumber  int
	levelName    string
	startMoney   int
	maxCouples   int
	totalMen     int
	totalWomen   int
	seed         int64

	waveNumber    int
	currentWave   int
	hearts        int
	money         int
	alive         int
	allMen        int
	allWomen      int
	towersPlaced  int
	couplesFormed int
	heartsLost    int

	logTowers  []placedTower
}

type placedTower struct {
	towerType string
	slotIndex int
	col       int
	row       int
	cost      int
}

// New creates a logger that writes to logs/ directory.
func New(level *levels.LevelDef) (*GameLog, error) {
	if err := os.MkdirAll("logs", 0755); err != nil {
		return nil, fmt.Errorf("create logs dir: %w", err)
	}

	ts := time.Now().Format("20060102_150405")
	filename := filepath.Join("logs", fmt.Sprintf("game_%s.log", ts))
	f, err := os.Create(filename)
	if err != nil {
		return nil, fmt.Errorf("create log file: %w", err)
	}

	totalM, totalF := 0, 0
	for _, wd := range level.Waves {
		for _, b := range wd.Batches {
			totalM += b.MenCount
			totalF += b.WomenCount
		}
	}
	maxC := totalM
	if totalF < maxC {
		maxC = totalF
	}

	gl := &GameLog{
		file:        f,
		started:     time.Now(),
		levelNumber: level.Number,
		levelName:   level.Name,
		startMoney:  level.StartMoney,
		maxCouples:  maxC,
		totalMen:    totalM,
		totalWomen:  totalF,
	}
	gl.writeHeader(level)
	return gl, nil
}

func (gl *GameLog) writeHeader(level *levels.LevelDef) {
	fmt.Fprintf(gl.file, "# L%d %s | $%d\n", gl.levelNumber, gl.levelName, gl.startMoney)
	fmt.Fprintf(gl.file, "# %s\n", gl.started.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(gl.file, "# %dM + %dF enemies across %d waves\n", gl.totalMen, gl.totalWomen, len(level.Waves))
	fmt.Fprintf(gl.file, "# Max couples: %d\n", gl.maxCouples)
	fmt.Fprintf(gl.file, "# Towers: %s\n\n", towerList(level.AvailableTowers))
}

func towerList(tts []entities.TowerType) string {
	parts := make([]string, len(tts))
	for i, tt := range tts {
		parts[i] = towerName(tt)
	}
	return strings.Join(parts, ", ")
}

// SetSeed records the RNG seed used for this game session.
func (gl *GameLog) SetSeed(seed int64) {
	gl.seed = seed
	fmt.Fprintf(gl.file, "# RNG seed: %d\n\n", seed)
}

func towerName(tt entities.TowerType) string {
	switch tt {
	case entities.TypeCouch:
		return "couch"
	case entities.TypeEvilTongue:
		return "evil_tongue"
	case entities.TypeSelfDoubt:
		return "self_doubt"
	case entities.TypePhone:
		return "phone"
	case entities.TypePet:
		return "pet"
	case entities.TypeStereotype:
		return "stereotype"
	case entities.TypeJealousJolt:
		return "jealous_jolt"
	case entities.TypeLoveBomb:
		return "love_bomb"
	case entities.TypePrematureBomb:
		return "premature_bomb"
	default:
		return fmt.Sprintf("tower_%d", tt)
	}
}

// StateLine logs a periodic state snapshot.
func (gl *GameLog) StateLine(t float64, wave int, hearts int, money int, alive int) {
	gl.hearts = hearts
	gl.money = money
	gl.alive = alive
	gl.currentWave = wave
	fmt.Fprintf(gl.file, "  t=%.1f w=%d hearts=%d $=%d alive=%d\n", t, wave, hearts, money, alive)
}

// EnemyDump logs the position and HP of all active enemies.
func (gl *GameLog) EnemyDump(men, women []*entities.Enemy) {
	for _, e := range men {
		if !e.IsActive() {
			continue
		}
		col := int(e.Position().X) / 128
		row := int(e.Position().Y) / 128
		fmt.Fprintf(gl.file, "    M %-8s hp=%-4d col=%-2d row=%-2d\n", enemyTypeLabel(e.EnemyType()), e.HP(), col, row)
	}
	for _, e := range women {
		if !e.IsActive() {
			continue
		}
		col := int(e.Position().X) / 128
		row := int(e.Position().Y) / 128
		fmt.Fprintf(gl.file, "    F %-8s hp=%-4d col=%-2d row=%-2d\n", enemyTypeLabel(e.EnemyType()), e.HP(), col, row)
	}
}

func enemyTypeLabel(tt entities.EnemyType) string {
	switch tt {
	case entities.TypeNormis:
		return "normis"
	case entities.TypeBusiness:
		return "business"
	case entities.TypeExtrovert:
		return "extrovert"
	case entities.TypeStalker:
		return "stalker"
	case entities.TypeRich:
		return "rich"
	case entities.TypeCelebrity:
		return "celebrity"
	case entities.TypeLoveMonster:
		return "love_monster"
	default:
		return "unknown"
	}
}

// TowerDump logs the position and total damage dealt of all towers.
func (gl *GameLog) TowerDump(towers []*entities.Tower) {
	for _, t := range towers {
		name := towerName(t.TowerType())
		col, row := t.GridCell()
		fmt.Fprintf(gl.file, "    %-12s col=%-2d row=%-2d dmg=%.0f\n", name, col, row, t.DamageDealt)
	}
}

// PlaceTower logs a tower placement attempt.
func (gl *GameLog) PlaceTower(tt entities.TowerType, slotIndex int, slotCol, slotRow int, cost int, moneyAfter int, ok bool, t float64) {
	gl.money = moneyAfter
	name := towerName(tt)
	if ok {
		gl.towersPlaced++
		gl.logTowers = append(gl.logTowers, placedTower{
			towerType: name,
			slotIndex: slotIndex,
			col:       slotCol,
			row:       slotRow,
			cost:      cost,
		})
		fmt.Fprintf(gl.file, "> t=%.1f place %s [%d] (%d,%d) | OK $=%d\n", t, name, slotIndex, slotCol, slotRow, moneyAfter)
	} else {
		fmt.Fprintf(gl.file, "> t=%.1f place %s [%d] (%d,%d) | FAILED $=%d\n", t, name, slotIndex, slotCol, slotRow, moneyAfter)
	}
}

// WaveStart logs the beginning of a wave.
func (gl *GameLog) WaveStart(waveNum int, batches int, totalEnemies int) {
	gl.currentWave = waveNum
	fmt.Fprintf(gl.file, "\n--- WAVE %d | %d batches | %d enemies ---\n", waveNum, batches, totalEnemies)
}

// CoupleFormed logs a couple formation.
func (gl *GameLog) CoupleFormed(hearts int, extraPair bool) {
	gl.couplesFormed++
	gl.heartsLost += hearts
	extra := ""
	if extraPair {
		extra = " +extra pair"
	}
	fmt.Fprintf(gl.file, "  💔 couple +%d❤%s (total couples: %d, hearts lost: %d)\n", hearts, extra, gl.couplesFormed, gl.heartsLost)
}

// EnemyKilled logs an enemy kill.
func (gl *GameLog) EnemyKilled(category string) {
	// Batched — too spammy; only log periodically or aggregated.
	// Currently no-op; can be enabled for debug.
}

// EnemyLeaked logs when an enemy reaches the end of the path.
func (gl *GameLog) EnemyLeaked(count int) {
	if count > 0 {
		fmt.Fprintf(gl.file, "  💧 %d enemy leaked +%d❤\n", count, count)
	}
}

// SpeedChanged logs a speed multiplier change.
func (gl *GameLog) SpeedChanged(multiplier float64) {
	label := "1x"
	switch {
	case multiplier < 0.01:
		label = "PAUSED"
	case multiplier <= 1.01:
		label = "1x"
	case multiplier <= 2.01:
		label = "2x"
	default:
		label = "5x"
	}
	fmt.Fprintf(gl.file, "  ⏩ speed %s\n", label)
}

// GameOver logs the death of the player.
func (gl *GameLog) GameOver(t float64) {
	fmt.Fprintf(gl.file, "\n> end\n")
	fmt.Fprintf(gl.file, "  t=%.1f w=%d hearts=%d $=%d alive=%d DEAD\n", t, gl.currentWave, gl.hearts, gl.money, gl.alive)
	fmt.Fprintf(gl.file, "  RESULT: 0 stars (hearts=%d maxCouples=%d)\n", gl.hearts, gl.maxCouples)
	fmt.Fprintf(gl.file, "  %d towers placed | %d couples formed\n", gl.towersPlaced, gl.couplesFormed)
}

// LevelComplete logs successful level completion.
func (gl *GameLog) LevelComplete(t float64, hearts int) {
	stars := levels.StarRating(hearts, gl.maxCouples)
	starStr := ""
	for i := 0; i < stars; i++ {
		starStr += "⭐"
	}
	if starStr == "" {
		starStr = "0 stars"
	}
	fmt.Fprintf(gl.file, "\n> end\n")
	fmt.Fprintf(gl.file, "  t=%.1f w=%d hearts=%d $=%d alive=0 DONE\n", t, gl.currentWave, hearts, gl.money)
	fmt.Fprintf(gl.file, "  RESULT: %s (hearts=%d maxCouples=%d)\n", starStr, hearts, gl.maxCouples)
	fmt.Fprintf(gl.file, "  %d towers placed | %d couples formed\n", gl.towersPlaced, gl.couplesFormed)
}

// Close flushes and closes the log file.
func (gl *GameLog) Close() {
	if gl.file != nil {
		fmt.Fprintf(gl.file, "\n# Session ended: %s\n", time.Now().Format("2006-01-02 15:04:05"))
		gl.file.Close()
		gl.file = nil
	}
}
