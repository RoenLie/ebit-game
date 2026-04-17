package sprites

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

const TileSize = 16

// Direction constants
const (
	DirDown  = 0
	DirLeft  = 1
	DirRight = 2
	DirUp    = 3
)

// Tile type constants
const (
	TileGrass     = 0
	TilePath      = 1
	TileWater     = 2
	TileWallBot   = 3
	TileWallTop   = 4
	TileRoof      = 5
	TileDoor      = 6
	TileTree      = 7
	TileFence     = 8
	TileFlower    = 9
	TileSignpost  = 10
	TileTreeTop   = 11
	TileRoofLeft  = 12
	TileRoofRight = 13
	TileWindow    = 14
)

var (
	TileSheet   *ebiten.Image
	PlayerSheet *ebiten.Image
)

func Init() {
	TileSheet = generateTileSheet()
	PlayerSheet = generatePlayerSheet()
}

func setPixel(img *image.RGBA, x, y int, c color.RGBA) {
	if x >= 0 && x < img.Bounds().Dx() && y >= 0 && y < img.Bounds().Dy() {
		img.SetRGBA(x, y, c)
	}
}

func fillRect(img *image.RGBA, x0, y0, w, h int, c color.RGBA) {
	for y := y0; y < y0+h; y++ {
		for x := x0; x < x0+w; x++ {
			setPixel(img, x, y, c)
		}
	}
}

func generateTileSheet() *ebiten.Image {
	cols := 15
	img := image.NewRGBA(image.Rect(0, 0, cols*TileSize, TileSize))

	grass1 := color.RGBA{72, 160, 72, 255}
	grass2 := color.RGBA{64, 144, 64, 255}
	grass3 := color.RGBA{80, 176, 80, 255}

	// Grass tile
	ox := TileGrass * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := grass1
			if (x+y)%7 == 0 {
				c = grass2
			}
			if (x*3+y*5)%11 == 0 {
				c = grass3
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Path tile
	ox = TilePath * TileSize
	pathC := color.RGBA{210, 180, 140, 255}
	pathD := color.RGBA{190, 160, 120, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := pathC
			if (x*2+y*3)%9 == 0 {
				c = pathD
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Water tile
	ox = TileWater * TileSize
	waterC := color.RGBA{64, 120, 200, 255}
	waterH := color.RGBA{80, 140, 220, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := waterC
			if (x+y*2)%6 == 0 {
				c = waterH
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Wall bottom
	ox = TileWallBot * TileSize
	wallC := color.RGBA{200, 180, 160, 255}
	wallD := color.RGBA{180, 160, 140, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := wallC
			if x == 0 || x == TileSize-1 || y == 0 || y == TileSize-1 {
				c = wallD
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Wall top
	ox = TileWallTop * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := wallC
			if x == 0 || x == TileSize-1 || y == TileSize-1 {
				c = wallD
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Roof center
	ox = TileRoof * TileSize
	roofC := color.RGBA{180, 60, 60, 255}
	roofD := color.RGBA{160, 50, 50, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := roofC
			if y%3 == 0 {
				c = roofD
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Door
	ox = TileDoor * TileSize
	doorC := color.RGBA{120, 80, 40, 255}
	doorH := color.RGBA{140, 100, 50, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := wallC
			if x >= 4 && x <= 11 && y >= 2 {
				c = doorC
				if x == 4 || x == 11 || y == 2 {
					c = doorH
				}
			}
			// Door knob
			if x == 9 && y == 9 {
				c = color.RGBA{220, 200, 60, 255}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Tree trunk (bottom part)
	ox = TileTree * TileSize
	trunkC := color.RGBA{100, 70, 40, 255}
	leafC := color.RGBA{30, 120, 30, 255}
	leafH := color.RGBA{40, 140, 40, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := grass1
			// Trunk
			if x >= 5 && x <= 10 && y >= 0 && y <= 12 {
				c = trunkC
			}
			// Lower canopy
			if y <= 8 {
				dx := x - 8
				dy := y - 4
				if dx*dx+dy*dy <= 36 {
					c = leafC
					if (x+y)%3 == 0 {
						c = leafH
					}
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Fence
	ox = TileFence * TileSize
	fenceC := color.RGBA{160, 120, 70, 255}
	fenceD := color.RGBA{140, 100, 55, 255}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := grass1
			// Horizontal rails
			if (y == 4 || y == 10) && x >= 0 && x < TileSize {
				c = fenceC
			}
			// Posts
			if (x == 2 || x == 13) && y >= 2 && y <= 13 {
				c = fenceD
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Flower
	ox = TileFlower * TileSize
	flowerColors := []color.RGBA{
		{220, 60, 60, 255},
		{220, 200, 60, 255},
		{60, 60, 220, 255},
	}
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := grass1
			if (x+y)%7 == 0 {
				c = grass2
			}
			setPixel(img, ox+x, y, c)
		}
	}
	// Flower petals
	positions := [][2]int{{4, 4}, {11, 6}, {7, 11}, {13, 13}}
	for i, p := range positions {
		fc := flowerColors[i%len(flowerColors)]
		setPixel(img, ox+p[0], p[1], fc)
		setPixel(img, ox+p[0]-1, p[1], fc)
		setPixel(img, ox+p[0]+1, p[1], fc)
		setPixel(img, ox+p[0], p[1]-1, fc)
		setPixel(img, ox+p[0], p[1]+1, color.RGBA{40, 140, 40, 255})
	}

	// Signpost
	ox = TileSignpost * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := grass1
			// Post
			if x >= 7 && x <= 8 && y >= 6 && y <= 15 {
				c = fenceC
			}
			// Sign board
			if x >= 3 && x <= 12 && y >= 2 && y <= 7 {
				c = fenceC
				if x == 3 || x == 12 || y == 2 || y == 7 {
					c = fenceD
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Tree top (canopy only)
	ox = TileTreeTop * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := color.RGBA{0, 0, 0, 0}
			dx := x - 8
			dy := y - 8
			if dx*dx+dy*dy <= 56 {
				c = leafC
				if (x+y)%3 == 0 {
					c = leafH
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Roof left
	ox = TileRoofLeft * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := color.RGBA{0, 0, 0, 0}
			if x >= y/2 {
				c = roofC
				if y%3 == 0 {
					c = roofD
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Roof right
	ox = TileRoofRight * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := color.RGBA{0, 0, 0, 0}
			if x <= TileSize-1-y/2 {
				c = roofC
				if y%3 == 0 {
					c = roofD
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	// Window
	ox = TileWindow * TileSize
	for y := 0; y < TileSize; y++ {
		for x := 0; x < TileSize; x++ {
			c := wallC
			if x >= 3 && x <= 12 && y >= 3 && y <= 12 {
				c = color.RGBA{160, 200, 240, 255}
				if x == 3 || x == 12 || y == 3 || y == 12 {
					c = color.RGBA{100, 80, 60, 255}
				}
				// Cross
				if x == 7 || x == 8 || y == 7 || y == 8 {
					if x >= 3 && x <= 12 && y >= 3 && y <= 12 {
						c = color.RGBA{100, 80, 60, 255}
					}
				}
			}
			setPixel(img, ox+x, y, c)
		}
	}

	return ebiten.NewImageFromImage(img)
}

func generatePlayerSheet() *ebiten.Image {
	// 4 directions x 3 frames = 12 frames, each 16x16
	img := image.NewRGBA(image.Rect(0, 0, 3*TileSize, 4*TileSize))

	skinC := color.RGBA{240, 200, 160, 255}
	hairC := color.RGBA{40, 40, 40, 255}
	shirtC := color.RGBA{60, 100, 200, 255}
	pantsC := color.RGBA{40, 40, 100, 255}
	shoeC := color.RGBA{60, 40, 30, 255}
	eyeC := color.RGBA{20, 20, 20, 255}
	hatC := color.RGBA{200, 40, 40, 255}

	for dir := 0; dir < 4; dir++ {
		for frame := 0; frame < 3; frame++ {
			ox := frame * TileSize
			oy := dir * TileSize

			// Clear
			for y := 0; y < TileSize; y++ {
				for x := 0; x < TileSize; x++ {
					setPixel(img, ox+x, oy+y, color.RGBA{0, 0, 0, 0})
				}
			}

			// Hat
			fillRect(img, ox+4, oy+0, 8, 3, hatC)

			// Hair
			fillRect(img, ox+5, oy+2, 6, 2, hairC)

			// Head/face
			fillRect(img, ox+5, oy+3, 6, 4, skinC)

			// Eyes depend on direction
			switch dir {
			case DirDown:
				setPixel(img, ox+6, oy+5, eyeC)
				setPixel(img, ox+9, oy+5, eyeC)
			case DirUp:
				// No eyes visible from back
				fillRect(img, ox+5, oy+3, 6, 4, hairC)
			case DirLeft:
				setPixel(img, ox+6, oy+5, eyeC)
			case DirRight:
				setPixel(img, ox+9, oy+5, eyeC)
			}

			// Body/shirt
			fillRect(img, ox+5, oy+7, 6, 4, shirtC)

			// Arms - animate with walking
			if frame == 1 { // Left step
				fillRect(img, ox+4, oy+7, 1, 3, shirtC)
				fillRect(img, ox+4, oy+10, 1, 1, skinC)
				fillRect(img, ox+11, oy+8, 1, 3, shirtC)
				fillRect(img, ox+11, oy+11, 1, 1, skinC)
			} else if frame == 2 { // Right step
				fillRect(img, ox+4, oy+8, 1, 3, shirtC)
				fillRect(img, ox+4, oy+11, 1, 1, skinC)
				fillRect(img, ox+11, oy+7, 1, 3, shirtC)
				fillRect(img, ox+11, oy+10, 1, 1, skinC)
			} else { // Standing
				fillRect(img, ox+4, oy+7, 1, 3, shirtC)
				fillRect(img, ox+4, oy+10, 1, 1, skinC)
				fillRect(img, ox+11, oy+7, 1, 3, shirtC)
				fillRect(img, ox+11, oy+10, 1, 1, skinC)
			}

			// Legs/pants - animate with walking
			switch frame {
			case 0: // Standing
				fillRect(img, ox+5, oy+11, 3, 3, pantsC)
				fillRect(img, ox+8, oy+11, 3, 3, pantsC)
			case 1: // Left step
				fillRect(img, ox+4, oy+11, 3, 3, pantsC)
				fillRect(img, ox+9, oy+11, 3, 3, pantsC)
			case 2: // Right step
				fillRect(img, ox+5, oy+11, 3, 3, pantsC)
				fillRect(img, ox+8, oy+11, 3, 3, pantsC)
			}

			// Shoes
			switch frame {
			case 0:
				fillRect(img, ox+5, oy+14, 3, 2, shoeC)
				fillRect(img, ox+8, oy+14, 3, 2, shoeC)
			case 1:
				fillRect(img, ox+4, oy+14, 3, 2, shoeC)
				fillRect(img, ox+9, oy+14, 3, 2, shoeC)
			case 2:
				fillRect(img, ox+5, oy+14, 3, 2, shoeC)
				fillRect(img, ox+8, oy+14, 3, 2, shoeC)
			}
		}
	}

	return ebiten.NewImageFromImage(img)
}

// TileRect returns the source rect for a tile in the tile sheet.
func TileRect(tileID int) image.Rectangle {
	x := tileID * TileSize
	return image.Rect(x, 0, x+TileSize, TileSize)
}

// PlayerRect returns the source rect for a player frame.
func PlayerRect(dir, frame int) image.Rectangle {
	x := frame * TileSize
	y := dir * TileSize
	return image.Rect(x, y, x+TileSize, y+TileSize)
}
