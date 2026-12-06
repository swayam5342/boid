package boid

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/swayam5342/boid/vector"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	boidCount    = 100
)

var center = vector.Vec2{X: ScreenWidth / 2, Y: ScreenHeight / 2}

type cell [2]int

type Game struct {
	boids     []*Boid
	nextVel   []vector.Vec2
	grid      map[cell][]*Boid // buckets of perceptionRadius size, so neighbours are in the 3x3 cells around a boid
	neighbors []*Boid          // reused buffer
}

func NewGame() (*Game, error) {
	g := &Game{
		boids:   make([]*Boid, boidCount),
		nextVel: make([]vector.Vec2, boidCount),
		grid:    map[cell][]*Boid{},
	}

	for i := range g.boids {
		g.boids[i] = NewBoid(
			rand.Float64()*ScreenWidth,
			rand.Float64()*ScreenHeight,
			center,
		)
	}
	return g, nil
}

func (g *Game) Update() error {
	target := center
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		target = vector.Vec2{X: float64(x), Y: float64(y)}
	}

	g.buildGrid()
	// Two phases so every boid reacts to the same snapshot, not to neighbours already moved this frame.
	for i, b := range g.boids {
		b.SetTargetCenter(target)
		g.nextVel[i] = b.flock(g.getNeighbors(b))
	}
	for i, b := range g.boids {
		b.move(g.nextVel[i])
	}
	return nil
}

func cellOf(p vector.Vec2) cell {
	return cell{int(math.Floor(p.X / perceptionRadius)), int(math.Floor(p.Y / perceptionRadius))}
}

func (g *Game) buildGrid() {
	for k := range g.grid {
		g.grid[k] = g.grid[k][:0]
	}
	for _, b := range g.boids {
		c := cellOf(b.position)
		g.grid[c] = append(g.grid[c], b)
	}
}

// getNeighbors returns boids within perceptionRadius of b; the slice is reused on the next call.
func (g *Game) getNeighbors(b *Boid) []*Boid {
	g.neighbors = g.neighbors[:0]
	c := cellOf(b.position)
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for _, other := range g.grid[cell{c[0] + dx, c[1] + dy}] {
				if b != other && b.position.DistanceSq(other.position) < perceptionRadius*perceptionRadius {
					g.neighbors = append(g.neighbors, other)
				}
			}
		}
	}
	return g.neighbors
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{14, 17, 28, 0xff})
	for _, b := range g.boids {
		b.Draw(screen)
	}
	msg := fmt.Sprintf("FPS: %0.2f\nHold left mouse to lead the flock", ebiten.ActualFPS())
	ebitenutil.DebugPrint(screen, msg)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return ScreenWidth, ScreenHeight
}
