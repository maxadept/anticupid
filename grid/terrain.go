package grid

// TerrainInfo holds display data for a terrain type.
type TerrainInfo struct {
	Name        string
	Description string
}

// TerrainInfoMap maps CellType to its display info.
var TerrainInfoMap = map[CellType]TerrainInfo{}
