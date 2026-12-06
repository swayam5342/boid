package boid

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	ev "github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/swayam5342/boid/vector"
)

const trailLen = 10

type Boid struct {
	position, vel, target vector.Vec2
	trail                 [trailLen]vector.Vec2 // ring buffer of past positions
	trailHead, trailCount int
}

const (
	moveSpeed                 = 20
	perceptionRadius          = 100
	steerForce                = 1
	alignmentForce            = 0.1
	cohesionForce             = 0.05
	separationForce           = 0.3
	centralizationForce       = 0.3
	centralizationForceRadius = 200
)

func NewBoid(x, y float64, tarcen vector.Vec2) *Boid {
	return &Boid{
		position: vector.Vec2{X: x, Y: y},
		vel:      vector.Vec2{X: rand.Float64()*2 - 1, Y: rand.Float64()*2 - 1},
		target:   tarcen,
	}
}
func (b *Boid) Draw(screen *ebiten.Image) {
	dir := b.vel.Normalize()
	if dir.X == 0 && dir.Y == 0 {
		dir = vector.Vec2{X: 1}
	}
	clr := headingColor(dir)

	// Fading trail, oldest segment first. No anti-alias: Ebiten's AA paths need a stencil
	// image up to 4093 px wide, which panics on browsers with a smaller WebGL texture limit (Firefox).
	for i := 1; i < b.trailCount; i++ {
		p0 := b.trail[(b.trailHead-b.trailCount+i-1+trailLen)%trailLen]
		p1 := b.trail[(b.trailHead-b.trailCount+i+trailLen)%trailLen]
		a := float32(i) / float32(b.trailCount) * 0.5
		tc := color.RGBA{uint8(float32(clr.R) * a), uint8(float32(clr.G) * a), uint8(float32(clr.B) * a), uint8(255 * a)}
		ev.StrokeLine(screen, float32(p0.X), float32(p0.Y), float32(p1.X), float32(p1.Y), 2, tc, false)
	}

	// Stamp the pre-drawn dart sprite, rotated along velocity and tinted.
	sprite := dartSprite()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-dartOriginX*dartScale, -dartOriginY*dartScale)
	op.GeoM.Scale(1.0/dartScale, 1.0/dartScale)
	op.GeoM.Rotate(math.Atan2(dir.Y, dir.X))
	op.GeoM.Translate(b.position.X, b.position.Y)
	op.ColorScale.ScaleWithColor(clr)
	screen.DrawImage(sprite, op)
}

// The dart points along +X in a 23x16 box; (dartOriginX, dartOriginY) is the boid's position in it.
const (
	dartScale   = 2 // drawn at 2x and scaled down for smooth edges
	dartOriginX = 9
	dartOriginY = 8
)

var dartImg *ebiten.Image

// dartSprite draws the white dart once; per-boid tint comes from ColorScale.
func dartSprite() *ebiten.Image {
	if dartImg != nil {
		return dartImg
	}
	dartImg = ebiten.NewImage(23*dartScale, 16*dartScale)
	pt := func(x, y float32) (float32, float32) {
		return (x + dartOriginX) * dartScale, (y + dartOriginY) * dartScale
	}
	var path ev.Path
	path.MoveTo(pt(12, 0))  // tip
	path.LineTo(pt(-7, 6))  // left wing
	path.LineTo(pt(-3, 0))  // notch
	path.LineTo(pt(-7, -6)) // right wing
	path.Close()
	ev.FillPath(dartImg, &path, nil, &ev.DrawPathOptions{AntiAlias: true})
	return dartImg
}

// headingColor maps the flight direction to a hue so boids flying together share a colour.
func headingColor(dir vector.Vec2) color.RGBA {
	h := (math.Atan2(dir.Y, dir.X) + math.Pi) / (2 * math.Pi) * 6
	x := 1 - math.Abs(math.Mod(h, 2)-1)
	var r, g, bl float64
	switch int(h) % 6 {
	case 0:
		r, g = 1, x
	case 1:
		r, g = x, 1
	case 2:
		g, bl = 1, x
	case 3:
		g, bl = x, 1
	case 4:
		r, bl = x, 1
	default:
		r, bl = 1, x
	}
	// Pastel: blend toward white.
	return color.RGBA{uint8(255 * (0.45 + 0.55*r)), uint8(255 * (0.45 + 0.55*g)), uint8(255 * (0.45 + 0.55*bl)), 0xff}
}

// flock returns b's next velocity from its neighbours, without moving it.
func (b *Boid) flock(neighbors []*Boid) vector.Vec2 {
	return b.vel.
		Add(b.alignment(neighbors)).
		Add(b.cohesion(neighbors)).
		Add(b.separation(neighbors)).
		Add(b.centralization()).
		Limit(moveSpeed)
}

func (b *Boid) move(vel vector.Vec2) {
	b.vel = vel
	b.position = b.position.Add(b.vel)

	b.trail[b.trailHead] = b.position
	b.trailHead = (b.trailHead + 1) % trailLen
	b.trailCount = min(b.trailCount+1, trailLen)
}

func (b *Boid) SetTargetCenter(center vector.Vec2) {
	b.target = center
}

func (b *Boid) alignment(boids []*Boid) vector.Vec2 {
	if len(boids) == 0 {
		return vector.Vec2{}
	}
	var sum vector.Vec2
	for _, other := range boids {
		sum = sum.Add(other.vel)
	}
	avg := sum.Div(float64(len(boids)))
	return b.steer(avg.Normalize().Mul(moveSpeed)).Mul(alignmentForce)
}

func (b *Boid) cohesion(boids []*Boid) vector.Vec2 {
	if len(boids) == 0 {
		return vector.Vec2{}
	}
	var sum vector.Vec2
	for _, other := range boids {
		sum = sum.Add(other.position)
	}
	avg := sum.Div(float64(len(boids)))
	return b.steer(avg.Sub(b.position).Normalize().Mul(moveSpeed)).Mul(cohesionForce)
}

func (b *Boid) separation(boids []*Boid) vector.Vec2 {
	const r = perceptionRadius / 2
	var sum vector.Vec2
	n := 0
	for _, other := range boids {
		d2 := b.position.DistanceSq(other.position)
		if d2 == 0 || d2 >= r*r { // d2 == 0: overlapping boids have no direction to push; dividing would give NaN
			continue
		}
		// Push away, weighted by 1/distance.
		sum = sum.Add(b.position.Sub(other.position).Div(d2))
		n++
	}
	if n == 0 {
		return sum
	}
	return b.steer(sum.Normalize().Mul(moveSpeed)).Mul(separationForce)
}

func (b *Boid) centralization() vector.Vec2 {
	if b.position.DistanceSq(b.target) < centralizationForceRadius*centralizationForceRadius {
		return vector.Vec2{}
	}
	d := b.target.Sub(b.position).Normalize().Mul(moveSpeed)
	return b.steer(d).Mul(centralizationForce)
}

// steer caps the correction at steerForce, so small corrections stay small.
func (b *Boid) steer(target vector.Vec2) vector.Vec2 {
	return target.Sub(b.vel).Limit(steerForce)
}
