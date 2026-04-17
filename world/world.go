package world

import (
	"ebit-game/sprites"

	"github.com/hajimehoshi/ebiten/v2"
)

// TownMap holds the tile data for the world.
type TownMap struct {
	Width, Height int
	Tiles         [][]int
	Collision     [][]bool
}

func NewTownMap() *TownMap {
	w, h := 30, 25

	// Legend:
	// 0=grass, 1=path, 2=water, 3=wallBot, 4=wallTop, 5=roof,
	// 6=door, 7=tree, 8=fence, 9=flower, 10=signpost
	// 11=treeTop, 12=roofLeft, 13=roofRight, 14=window

	tiles := make([][]int, h)
	collision := make([][]bool, h)
	for y := 0; y < h; y++ {
		tiles[y] = make([]int, w)
		collision[y] = make([]bool, w)
		for x := 0; x < w; x++ {
			tiles[y][x] = sprites.TileGrass
		}
	}

	setTile := func(x, y, t int, solid bool) {
		if x >= 0 && x < w && y >= 0 && y < h {
			tiles[y][x] = t
			collision[y][x] = solid
		}
	}

	// === Water pond (top-right) ===
	for y := 1; y <= 4; y++ {
		for x := 22; x <= 27; x++ {
			setTile(x, y, sprites.TileWater, true)
		}
	}

	// === Main path (horizontal through town) ===
	for x := 0; x < w; x++ {
		setTile(x, 12, sprites.TilePath, false)
		setTile(x, 13, sprites.TilePath, false)
	}
	// Vertical path to buildings
	for y := 6; y <= 18; y++ {
		setTile(14, y, sprites.TilePath, false)
		setTile(15, y, sprites.TilePath, false)
	}

	// === Player's House (top-left area) ===
	placeBuilding(setTile, 3, 5, 5, 4)

	// === Pokemon Lab (center-right) ===
	placeBuilding(setTile, 19, 7, 6, 4)

	// === Shop (bottom-left) ===
	placeBuilding(setTile, 3, 16, 5, 4)

	// === Neighbor house (bottom-right) ===
	placeBuilding(setTile, 21, 16, 5, 4)

	// === Trees border ===
	for x := 0; x < w; x++ {
		setTile(x, 0, sprites.TileTree, true)
		setTile(x, h-1, sprites.TileTree, true)
	}
	for y := 0; y < h; y++ {
		setTile(0, y, sprites.TileTree, true)
		setTile(w-1, y, sprites.TileTree, true)
	}

	// === Scattered trees ===
	treePosns := [][2]int{
		{10, 3}, {11, 3}, {10, 4}, {11, 4},
		{2, 10}, {2, 11},
		{27, 10}, {27, 11},
		{17, 2}, {18, 2},
		{10, 20}, {11, 20}, {12, 20},
		{25, 20}, {26, 20},
	}
	for _, p := range treePosns {
		setTile(p[0], p[1], sprites.TileTree, true)
	}

	// === Flowers ===
	flowerPosns := [][2]int{
		{5, 10}, {6, 10}, {7, 10},
		{17, 15}, {18, 15}, {19, 15},
		{8, 21}, {9, 21},
		{23, 6}, {24, 6},
	}
	for _, p := range flowerPosns {
		setTile(p[0], p[1], sprites.TileFlower, false)
	}

	// === Fences ===
	for x := 2; x <= 8; x++ {
		setTile(x, 14, sprites.TileFence, true)
	}
	for x := 20; x <= 27; x++ {
		setTile(x, 14, sprites.TileFence, true)
	}

	// === Signpost ===
	setTile(13, 11, sprites.TileSignpost, true)

	return &TownMap{
		Width:     w,
		Height:    h,
		Tiles:     tiles,
		Collision: collision,
	}
}

func placeBuilding(setTile func(x, y, t int, solid bool), bx, by, bw, bh int) {
	// Roof row (top)
	setTile(bx, by, sprites.TileRoofLeft, true)
	for x := bx + 1; x < bx+bw-1; x++ {
		setTile(x, by, sprites.TileRoof, true)
	}
	setTile(bx+bw-1, by, sprites.TileRoofRight, true)

	// Wall rows
	for y := by + 1; y < by+bh-1; y++ {
		for x := bx; x < bx+bw; x++ {
			setTile(x, y, sprites.TileWallTop, true)
		}
	}

	// Bottom wall with door and windows
	for x := bx; x < bx+bw; x++ {
		setTile(x, by+bh-1, sprites.TileWallBot, true)
	}

	// Door in center bottom
	doorX := bx + bw/2
	setTile(doorX, by+bh-1, sprites.TileDoor, true)

	// Windows
	if bw >= 5 {
		setTile(bx+1, by+2, sprites.TileWindow, true)
		setTile(bx+bw-2, by+2, sprites.TileWindow, true)
	}
}

func (m *TownMap) IsColliding(px, py, pw, ph float64) bool {
	// Check all tiles the rectangle overlaps
	startX := int(px) / sprites.TileSize
	startY := int(py) / sprites.TileSize
	endX := int(px+pw-1) / sprites.TileSize
	endY := int(py+ph-1) / sprites.TileSize

	for y := startY; y <= endY; y++ {
		for x := startX; x <= endX; x++ {
			if x < 0 || y < 0 || x >= m.Width || y >= m.Height {
				return true // Out of bounds = collision
			}
			if m.Collision[y][x] {
				return true
			}
		}
	}
	return false
}

func (m *TownMap) Draw(screen *ebiten.Image, camX, camY float64, screenW, screenH int) {
	// Only draw visible tiles
	startX := int(camX) / sprites.TileSize
	startY := int(camY) / sprites.TileSize
	endX := startX + screenW/sprites.TileSize + 2
	endY := startY + screenH/sprites.TileSize + 2

	for y := startY; y <= endY; y++ {
		for x := startX; x <= endX; x++ {
			if x < 0 || y < 0 || x >= m.Width || y >= m.Height {
				continue
			}
			tileID := m.Tiles[y][x]
			rect := sprites.TileRect(tileID)
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(
				float64(x*sprites.TileSize)-camX,
				float64(y*sprites.TileSize)-camY,
			)
			screen.DrawImage(sprites.TileSheet.SubImage(rect).(*ebiten.Image), op)
		}
	}
}
