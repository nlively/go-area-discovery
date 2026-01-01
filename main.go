package main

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

	var viewAngle int
	switch a.Heading {
	case East:
		viewAngle = 90
	case South:
		viewAngle = 180
	case West:
		viewAngle = 270
	default:
		viewAngle = 0
	}

	// calculate first vertex of triangle
	dx, dy :=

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
