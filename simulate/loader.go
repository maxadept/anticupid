package simulate

import (
	"anticupid/data"
	"anticupid/entities"
	"anticupid/levels"
	"encoding/json"
	"fmt"
	"os"
)

func loadEnemiesAndTowers() {
	if err := data.LoadEnemies("data/enemies.json"); err != nil {
		panic(fmt.Sprintf("load enemies: %v", err))
	}
	if err := data.LoadTowers("data/towers.json"); err != nil {
		panic(fmt.Sprintf("load towers: %v", err))
	}
	if err := data.LoadTerrains("data/terrains.json"); err != nil {
		panic(fmt.Sprintf("load terrains: %v", err))
	}
}

type preplacedDefJSON struct {
	Slot int    `json:"slot"`
	Type string `json:"type"`
}

type levelDefJSON struct {
	Number          int                 `json:"number"`
	Name            string              `json:"name"`
	StartMoney      int                 `json:"startMoney"`
	Terrain         [][]int             `json:"terrain"`
	Waves           []waveDefJSON       `json:"waves"`
	AvailableTowers []string            `json:"availableTowers"`
	Preplaced       []preplacedDefJSON  `json:"preplaced"`
}

type waveDefJSON struct {
	Batches []batchDefJSON `json:"batches"`
}

type batchDefJSON struct {
	Men        int     `json:"men"`
	Women      int     `json:"women"`
	PauseAfter float64 `json:"pauseAfter"`
	EnemyType  string  `json:"enemyType"`
}

var enemyTypeMap = map[string]entities.EnemyType{
	"normis":       entities.TypeNormis,
	"business":     entities.TypeBusiness,
	"extrovert":    entities.TypeExtrovert,
	"stalker":      entities.TypeStalker,
	"rich":         entities.TypeRich,
	"celebrity":    entities.TypeCelebrity,
	"love_monster": entities.TypeLoveMonster,
}

var towerTypeMap = map[string]entities.TowerType{
	"couch":          entities.TypeCouch,
	"pet":            entities.TypePet,
	"phone":          entities.TypePhone,
	"stereotype":     entities.TypeStereotype,
	"jealous_jolt":   entities.TypeJealousJolt,
	"evil_tongue":    entities.TypeEvilTongue,
	"self_doubt":     entities.TypeSelfDoubt,
	"love_bomb":      entities.TypeLoveBomb,
	"premature_bomb": entities.TypePrematureBomb,
}

func loadLevelFile(filePath string) ([]*levels.LevelDef, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read level file: %w", err)
	}

	var d levelDefJSON
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("parse level: %w", err)
	}

	var layout [16][9]int
	for col := 0; col < 16 && col < len(d.Terrain); col++ {
		for row := 0; row < 9 && row < len(d.Terrain[col]); row++ {
			layout[col][row] = d.Terrain[col][row]
		}
	}

	waves := make([]levels.WaveDef, len(d.Waves))
	for wi, w := range d.Waves {
		batches := make([]levels.SpawnBatch, len(w.Batches))
		for bi, b := range w.Batches {
			et := entities.TypeNormis
			if t, ok := enemyTypeMap[b.EnemyType]; ok {
				et = t
			}
			batches[bi] = levels.SpawnBatch{
				MenCount:   b.Men,
				WomenCount: b.Women,
				PauseAfter: b.PauseAfter,
				EnemyType:  et,
			}
		}
		waves[wi] = levels.WaveDef{Batches: batches}
	}

	available := make([]entities.TowerType, 0, len(d.AvailableTowers))
	for _, tName := range d.AvailableTowers {
		if tt, ok := towerTypeMap[tName]; ok {
			available = append(available, tt)
		}
	}
	if len(available) == 0 {
		available = []entities.TowerType{entities.TypeCouch}
	}

	preplaced := make([]levels.PreplacedTower, 0, len(d.Preplaced))
	for _, pd := range d.Preplaced {
		if tt, ok := towerTypeMap[pd.Type]; ok {
			preplaced = append(preplaced, levels.PreplacedTower{
				SlotIndex: pd.Slot,
				TowerType: tt,
			})
		}
	}

	return []*levels.LevelDef{{
		Number:          d.Number,
		Name:            d.Name,
		StartMoney:      d.StartMoney,
		RoadLayout:      layout,
		Waves:           waves,
		AvailableTowers: available,
		PreplacedTowers: preplaced,
	}}, nil
}
