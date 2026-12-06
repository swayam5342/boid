package boid

import (
	"math"
	"slices"
	"testing"

	"github.com/swayam5342/boid/vector"
)

func TestOverlappingBoidsStayFinite(t *testing.T) {
	a := NewBoid(100, 100, center)
	b := NewBoid(100, 100, center)
	v := a.flock([]*Boid{b})
	if math.IsNaN(v.X) || math.IsNaN(v.Y) {
		t.Fatalf("velocity is NaN: %v", v)
	}
}

func TestGridNeighborsMatchBruteForce(t *testing.T) {
	g, _ := NewGame()
	g.buildGrid()
	for _, b := range g.boids {
		var want []*Boid
		for _, o := range g.boids {
			if o != b && b.position.DistanceTo(o.position) < perceptionRadius {
				want = append(want, o)
			}
		}
		got := g.getNeighbors(b)
		if len(got) != len(want) {
			t.Fatalf("got %d neighbours, want %d", len(got), len(want))
		}
		for _, w := range want {
			if !slices.Contains(got, w) {
				t.Fatal("grid missed a neighbour")
			}
		}
	}
}

func TestUpdateIsOrderIndependent(t *testing.T) {
	g1, _ := NewGame()
	g2 := &Game{nextVel: make([]vector.Vec2, boidCount), grid: map[cell][]*Boid{}}
	for i := len(g1.boids) - 1; i >= 0; i-- {
		c := *g1.boids[i]
		g2.boids = append(g2.boids, &c)
	}
	g1.Update()
	g2.Update()
	for i, b := range g1.boids {
		if b.position != g2.boids[len(g2.boids)-1-i].position {
			t.Fatal("result depends on boid order")
		}
	}
}
