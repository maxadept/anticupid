package data

import (
	"anticupid/entities"
	"anticupid/grid"
	"anticupid/levels"
	"embed"
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed *.json levels/*.json
var dataFS embed.FS

// readDataFile reads from embedded FS first, falls back to os.ReadFile.
// This ensures WASM builds work (os.ReadFile fails in browser WASM).
func readDataFile(path string) ([]byte, error) {
	rel := strings.TrimPrefix(path, "data/")
	if data, err := dataFS.ReadFile(rel); err == nil {
		return data, nil
	}
	return os.ReadFile(path)
}

type enemyDef struct {
	Type          string  `json:"type"`
	Name          string  `json:"name"`
	HP            int     `json:"hp"`
	Speed         float64 `json:"speed"`
	Radius        float64 `json:"radius"`
	Reward        int     `json:"reward"`
	Wobble        bool    `json:"wobble"`
	WobbleMult    float64 `json:"wobbleMult"`
	AttractRadius float64 `json:"attractRadius"`
	AttractMult   float64 `json:"attractMult"`
	CoupleHearts  int     `json:"coupleHearts"`
	SlothMult    float64 `json:"slothMult"`
	StrifeMult   float64 `json:"strifeMult"`
	FearMult     float64 `json:"fearMult"`
	BodyColor     string  `json:"bodyColor"`
	HeadColor     string  `json:"headColor"`
	Emoji         string  `json:"emoji"`
	Description   string  `json:"description"`
	Tag           string  `json:"tag"`
}

type towerDef struct {
	Type           string  `json:"type"`
	Category       string  `json:"category"`
	Emoji          string  `json:"emoji"`
	Name           string  `json:"name"`
	Cost           int     `json:"cost"`
	Size           float64 `json:"size"`
	RangeRadius    float64 `json:"rangeRadius"`
	Damage         float64 `json:"damage"`
	Cooldown       int     `json:"cooldown"`
	Description    string  `json:"description"`
	Element        string  `json:"element"`
	GenderedBias   bool    `json:"genderedBias"`
	GenderedGender string  `json:"genderedGender"`
	BiasMultiplier float64 `json:"biasMultiplier"`
}

type terrainDef struct {
	CellType    int    `json:"cellType"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type spawnBatchDef struct {
	Men        int    `json:"men"`
	Women      int    `json:"women"`
	PauseAfter float64 `json:"pauseAfter"`
	EnemyType  string `json:"enemyType"`
}

type waveDef struct {
	Batches []spawnBatchDef `json:"batches"`
}

type preplacedDef struct {
	Slot int    `json:"slot"`
	Type string `json:"type"`
}

type levelDef struct {
	Number          int             `json:"number"`
	Name            string          `json:"name"`
	StartMoney      int             `json:"startMoney"`
	Terrain         [][]int         `json:"terrain"`
	Waves           []waveDef       `json:"waves"`
	AvailableTowers []string        `json:"availableTowers"`
	Preplaced       []preplacedDef  `json:"preplaced"`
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

var categoryMap = map[string]entities.TowerCategory{
	"sloth":  entities.CatSloth,
	"strife": entities.CatStrife,
	"fear":   entities.CatFear,
}

var genderMap = map[string]entities.Gender{
	"male":   entities.Male,
	"female": entities.Female,
}

func parseHexColor(s string) color.RGBA {
	if len(s) == 7 && s[0] == '#' {
		r, _ := strconv.ParseUint(s[1:3], 16, 8)
		g, _ := strconv.ParseUint(s[3:5], 16, 8)
		b, _ := strconv.ParseUint(s[5:7], 16, 8)
		return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
	}
	return color.RGBA{A: 255}
}

// LoadEnemies reads enemies.json and populates entities.EnemyStatsMap.
func LoadEnemies(path string) error {
	data, err := readDataFile(path)
	if err != nil {
		return fmt.Errorf("read enemies: %w", err)
	}
	var defs []enemyDef
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("parse enemies: %w", err)
	}
	for _, d := range defs {
		t, ok := enemyTypeMap[d.Type]
		if !ok {
			return fmt.Errorf("unknown enemy type: %s", d.Type)
		}
		existing := entities.EnemyStatsMap[t]
		existing.Name = d.Name
		existing.HP = d.HP
		existing.Speed = d.Speed
		existing.Radius = d.Radius
		existing.Reward = d.Reward
		existing.Wobble = d.Wobble
		existing.WobbleMult = d.WobbleMult
		existing.AttractRadius = d.AttractRadius
		existing.AttractMult = d.AttractMult
		existing.CoupleHearts = d.CoupleHearts
		existing.SlothMult = d.SlothMult
		existing.StrifeMult = d.StrifeMult
		existing.FearMult = d.FearMult
		existing.BodyColor = parseHexColor(d.BodyColor)
		existing.HeadColor = parseHexColor(d.HeadColor)
		existing.Emoji = d.Emoji
		existing.Description = d.Description
		existing.Tag = d.Tag
		entities.EnemyStatsMap[t] = existing
	}
	return nil
}

// LoadTowers reads towers.json and populates entities.TowerStatTable.
func LoadTowers(path string) error {
	data, err := readDataFile(path)
	if err != nil {
		return fmt.Errorf("read towers: %w", err)
	}
	var defs []towerDef
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("parse towers: %w", err)
	}
	for _, d := range defs {
		t, ok := towerTypeMap[d.Type]
		if !ok {
			return fmt.Errorf("unknown tower type: %s", d.Type)
		}
		cat, ok := categoryMap[d.Category]
		if !ok {
			return fmt.Errorf("unknown category: %s", d.Category)
		}
		var g entities.Gender
		if d.GenderedBias {
			g = genderMap[d.GenderedGender]
		}
		existing := entities.TowerStatTable[t]
		existing.Type = t
		existing.Category = cat
		existing.Name = d.Name
		existing.Emoji = d.Emoji
		existing.Cost = d.Cost
		existing.Size = d.Size
		existing.RangeRadius = d.RangeRadius
		existing.Damage = d.Damage
		existing.Cooldown = d.Cooldown
		existing.Description = d.Description
		existing.Element = d.Element
		existing.GenderedBias = d.GenderedBias
		existing.GenderedGender = g
		existing.BiasMultiplier = d.BiasMultiplier
		existing.BodyColor, existing.BorderColor = entities.CategoryColors(cat)
		entities.TowerStatTable[t] = existing
	}
	return nil
}

// LoadTerrains reads terrains.json and populates grid.TerrainInfoMap.
func LoadTerrains(path string) error {
	data, err := readDataFile(path)
	if err != nil {
		return fmt.Errorf("read terrains: %w", err)
	}
	var defs []terrainDef
	if err := json.Unmarshal(data, &defs); err != nil {
		return fmt.Errorf("parse terrains: %w", err)
	}
	for _, d := range defs {
		ct := grid.CellType(d.CellType)
		grid.TerrainInfoMap[ct] = grid.TerrainInfo{
			Name:        d.Name,
			Description: d.Description,
		}
	}
	return nil
}

func parsePreplaced(defs []preplacedDef) []levels.PreplacedTower {
	if len(defs) == 0 {
		return nil
	}
	out := make([]levels.PreplacedTower, 0, len(defs))
	for _, d := range defs {
		tt, ok := towerTypeMap[d.Type]
		if !ok {
			continue
		}
		out = append(out, levels.PreplacedTower{
			SlotIndex: d.Slot,
			TowerType: tt,
		})
	}
	return out
}

// LoadLevels reads all level JSON files from a directory and returns sorted LevelDefs.
func LoadLevels(dir string) ([]*levels.LevelDef, error) {
	rel := strings.TrimPrefix(dir, "data/")

	var entries []os.DirEntry
	if ents, err := dataFS.ReadDir(rel); err == nil {
		entries = ents
	} else if ents, err := os.ReadDir(dir); err == nil {
		entries = ents
	} else {
		return nil, fmt.Errorf("read levels dir: %w", err)
	}

	var defs []*levelDef
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := readDataFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		var d levelDef
		if err := json.Unmarshal(data, &d); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		defs = append(defs, &d)
	}
	sort.Slice(defs, func(i, j int) bool {
		return defs[i].Number < defs[j].Number
	})

	result := make([]*levels.LevelDef, len(defs))
	for i, d := range defs {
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

		result[i] = &levels.LevelDef{
			Number:          d.Number,
			Name:            d.Name,
			StartMoney:      d.StartMoney,
			RoadLayout:      layout,
			Waves:           waves,
			AvailableTowers: available,
			PreplacedTowers: parsePreplaced(d.Preplaced),
		}
	}
	return result, nil
}
