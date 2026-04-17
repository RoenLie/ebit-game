package main

import (
	"fmt"
	"image/color"
	"log"

	"ebit-game/network"
	"ebit-game/player"
	"ebit-game/sprites"
	"ebit-game/world"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	screenWidth  = 320
	screenHeight = 240
	scale        = 3
)

// Game states
const (
	StateLobby = iota
	StateConnecting
	StatePlaying
)

type Game struct {
	state   int
	status  string // status text for lobby
	player  *player.Player
	townMap *world.TownMap
	camX    float64
	camY    float64

	// Networking
	isHost bool
	server *network.Server
	client *network.Client
	myID   uint32

	// Send throttle
	sendTick int
}

func NewGame() *Game {
	sprites.Init()
	return &Game{
		state:  StateLobby,
		status: "Press ENTER to join the game",
	}
}

func (g *Game) startGame() {
	g.townMap = world.NewTownMap()
	startX := 14.0 * float64(sprites.TileSize)
	startY := 11.0 * float64(sprites.TileSize)
	g.player = player.New(startX, startY)
	g.state = StatePlaying
}

func (g *Game) tryConnect() {
	g.state = StateConnecting
	g.status = "Connecting..."

	go func() {
		// Try to connect to an existing host
		if network.CanConnect(network.DefaultAddr) {
			client, err := network.NewClient(network.DefaultAddr)
			if err != nil {
				g.status = fmt.Sprintf("Failed to connect: %v\nPress ENTER to retry", err)
				g.state = StateLobby
				return
			}
			g.client = client
			g.myID = client.MyID
			g.isHost = false
			g.status = fmt.Sprintf("Joined as player %d!", g.myID)
			g.startGame()
			return
		}

		// No host found — become the host
		server, err := network.NewServer()
		if err != nil {
			g.status = fmt.Sprintf("Failed to host: %v\nPress ENTER to retry", err)
			g.state = StateLobby
			return
		}
		g.server = server
		g.isHost = true
		g.myID = 0
		g.status = "Hosting! Waiting for players..."
		g.startGame()
	}()
}

func (g *Game) Update() error {
	switch g.state {
	case StateLobby:
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			g.tryConnect()
		}

	case StateConnecting:
		// Waiting for goroutine

	case StatePlaying:
		g.player.Update(func(x, y, w, h float64) bool {
			return g.townMap.IsColliding(x, y, w, h)
		})

		// Camera follows player
		g.camX = g.player.X - float64(screenWidth)/2 + float64(sprites.TileSize)/2
		g.camY = g.player.Y - float64(screenHeight)/2 + float64(sprites.TileSize)/2
		maxCamX := float64(g.townMap.Width*sprites.TileSize) - float64(screenWidth)
		maxCamY := float64(g.townMap.Height*sprites.TileSize) - float64(screenHeight)
		if g.camX < 0 {
			g.camX = 0
		}
		if g.camY < 0 {
			g.camY = 0
		}
		if g.camX > maxCamX {
			g.camX = maxCamX
		}
		if g.camY > maxCamY {
			g.camY = maxCamY
		}

		// Send our state to the network every 3 ticks
		g.sendTick++
		if g.sendTick >= 3 {
			g.sendTick = 0
			state := network.PlayerState{
				ID:     g.myID,
				X:      g.player.X,
				Y:      g.player.Y,
				Dir:    g.player.Dir,
				Frame:  g.player.Frame,
				Moving: g.player.Moving,
			}
			if g.isHost && g.server != nil {
				g.server.UpdateHostState(state)
			} else if g.client != nil {
				g.client.SendState(state)
			}
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0, 0, 0, 255})

	switch g.state {
	case StateLobby, StateConnecting:
		g.drawLobby(screen)

	case StatePlaying:
		g.townMap.Draw(screen, g.camX, g.camY, screenWidth, screenHeight)

		// Draw remote players
		var peers map[uint32]network.PlayerState
		if g.isHost && g.server != nil {
			peers = g.server.GetClientStates()
		} else if g.client != nil {
			peers = g.client.GetPeers()
		}
		for _, p := range peers {
			g.drawRemotePlayer(screen, p)
		}

		// Draw local player on top
		g.player.Draw(screen, g.camX, g.camY)

		role := "Host"
		if !g.isHost {
			role = fmt.Sprintf("Client #%d", g.myID)
		}
		ebitenutil.DebugPrint(screen, fmt.Sprintf("%s | WASD to move | TPS: %0.0f", role, ebiten.ActualTPS()))
	}
}

func (g *Game) drawLobby(screen *ebiten.Image) {
	// Title
	title := "~ POKEMON TOWN ~"
	titleX := screenWidth/2 - len(title)*3
	ebitenutil.DebugPrintAt(screen, title, titleX, 60)

	// Button area
	btnX := screenWidth/2 - 60
	btnY := 110
	btnW := 120
	btnH := 24

	// Draw button background
	btnColor := color.RGBA{60, 100, 200, 255}
	if g.state == StateConnecting {
		btnColor = color.RGBA{100, 100, 100, 255}
	}
	for y := btnY; y < btnY+btnH; y++ {
		for x := btnX; x < btnX+btnW; x++ {
			screen.Set(x, y, btnColor)
		}
	}
	// Button border
	for x := btnX; x < btnX+btnW; x++ {
		screen.Set(x, btnY, color.RGBA{255, 255, 255, 255})
		screen.Set(x, btnY+btnH-1, color.RGBA{255, 255, 255, 255})
	}
	for y := btnY; y < btnY+btnH; y++ {
		screen.Set(btnX, y, color.RGBA{255, 255, 255, 255})
		screen.Set(btnX+btnW-1, y, color.RGBA{255, 255, 255, 255})
	}

	btnLabel := "[ ENTER to Join ]"
	if g.state == StateConnecting {
		btnLabel = "[ Connecting... ]"
	}
	lblX := screenWidth/2 - len(btnLabel)*3
	ebitenutil.DebugPrintAt(screen, btnLabel, lblX, btnY+8)

	// Status text
	ebitenutil.DebugPrintAt(screen, g.status, 20, 160)

	// Info
	info := "Auto-detects host. If none found, you host."
	infoX := screenWidth/2 - len(info)*3
	ebitenutil.DebugPrintAt(screen, info, infoX, 190)
}

func (g *Game) drawRemotePlayer(screen *ebiten.Image, state network.PlayerState) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(state.X-g.camX, state.Y-g.camY)
	rect := sprites.PlayerRect(state.Dir, state.Frame)
	screen.DrawImage(sprites.PlayerSheet.SubImage(rect).(*ebiten.Image), op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	ebiten.SetWindowSize(screenWidth*scale, screenHeight*scale)
	ebiten.SetWindowTitle("Pokemon Town")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
