package player

import (
	"ebit-game/sprites"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	moveSpeed    = 2
	animSpeed    = 8 // ticks per frame
	playerWidth  = 16
	playerHeight = 16
)

type Player struct {
	X, Y     float64 // pixel position (top-left of sprite)
	Dir      int     // 0=down,1=left,2=right,3=up
	Frame    int     // animation frame 0-2
	AnimTick int
	Moving   bool
}

func New(x, y float64) *Player {
	return &Player{
		X:   x,
		Y:   y,
		Dir: sprites.DirDown,
	}
}

func (p *Player) Update(collides func(x, y, w, h float64) bool) {
	dx, dy := 0.0, 0.0

	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		dy = -moveSpeed
		p.Dir = sprites.DirUp
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		dy = moveSpeed
		p.Dir = sprites.DirDown
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		dx = -moveSpeed
		p.Dir = sprites.DirLeft
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		dx = moveSpeed
		p.Dir = sprites.DirRight
	}

	// Normalize diagonal
	if dx != 0 && dy != 0 {
		dx *= 0.707
		dy *= 0.707
	}

	p.Moving = dx != 0 || dy != 0

	// Collision detection: use a smaller hitbox (bottom half of sprite)
	hitboxOffY := 8.0
	hitboxH := 8.0
	hitboxInset := 2.0

	newX := p.X + dx
	newY := p.Y + dy

	// Try X movement
	if dx != 0 && !collides(newX+hitboxInset, p.Y+hitboxOffY, float64(playerWidth)-hitboxInset*2, hitboxH) {
		p.X = newX
	}
	// Try Y movement
	if dy != 0 && !collides(p.X+hitboxInset, newY+hitboxOffY, float64(playerWidth)-hitboxInset*2, hitboxH) {
		p.Y = newY
	}

	// Animation
	if p.Moving {
		p.AnimTick++
		if p.AnimTick >= animSpeed {
			p.AnimTick = 0
			p.Frame = (p.Frame + 1) % 3
		}
	} else {
		p.Frame = 0
		p.AnimTick = 0
	}

	// Sprint
	_ = inpututil.IsKeyJustPressed(ebiten.KeyShiftLeft)
}

func (p *Player) Draw(screen *ebiten.Image, camX, camY float64) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(p.X-camX, p.Y-camY)

	rect := sprites.PlayerRect(p.Dir, p.Frame)
	screen.DrawImage(sprites.PlayerSheet.SubImage(rect).(*ebiten.Image), op)
}
