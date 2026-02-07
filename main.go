package main

import "math"

type Cell byte
type Direction byte
type Action byte

const (
	GridWidth  int = 320
	GridHeight int = 240

	Empty   Cell = '.'
	Wall    Cell = '#'
	Unknown Cell = '?'

	North Direction = '^'
	East  Direction = '>'
	South Direction = 'v'
	West  Direction = '<'

	TurnLeft    Action = 'L'
	TurnRight   Action = 'R'
	MoveForward Action = 'F'
)

type Point struct {
	X int
	Y int
}

type Agent struct {
	Position         Point
	Heading          Direction
	KnownMap         Map
	ViewDistance     float64
	FieldOfViewAngle float64
	LastAction       Action
	CurrentAction    Action
}

func (a *Agent) ObserveEnvironment() {
	// build a triangle based on Field of View Angle, View Distance and Heading

	var viewAngle float64
	switch a.Heading {
	case East:
		viewAngle = 0
	case South:
		viewAngle = 90
	case West:
		viewAngle = 180
	case North:
		viewAngle = 270
	default:
		viewAngle = 0
	}

	numRays := int(10 * a.ViewDistance)

	currentAngle := viewAngle - a.FieldOfViewAngle/2.0
	angleStep := a.FieldOfViewAngle / float64(numRays)

	for range numRays {
		a.CastRay(currentAngle)
		currentAngle += angleStep
	}
}

func (a *Agent) CastRay(angle float64) {
	dx := math.Cos(angle)
	dy := math.Sin(angle)

	cx := a.Position.X
	cy := a.Position.Y

	var stepX, stepY int
	if dx > 0 {
		stepX = 1
	} else {
		stepX = -1
	}
	if dy > 0 {
		stepY = 1
	} else {
		stepY = -1
	}

	tDeltaX := 1 / math.Abs(dx)
	tDeltaY := 1 / math.Abs(dy)

	var tMaxX, tMaxY float64
	if dx > 0 {
		tMaxX = float64((cx+1)-a.Position.X) / dx
	} else {
		tMaxX = float64(a.Position.X-cx) / math.Abs(dx)
	}
}

type Map [][]Cell

type Game struct {
	Agent        Agent
	CanonicalMap Map
}

func (g *Game) Step() {
	// What should player do next?
}

func main() {

}
