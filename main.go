package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"time"

	gc "github.com/rthornton128/goncurses"
)

type Cell byte
type Direction byte
type Action byte

type Map [][]Cell

const (
	GridWidth  int = 100
	GridHeight int = 30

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

type Vec2 struct {
	X float64
	Y float64
}

type Agent struct {
	Position         Point
	LastStop         Point
	MoveDestination  Point
	Heading          Direction
	KnownMap         Map
	ViewDistance     float64
	FieldOfViewAngle float64
	LastAction       Action
	CurrentAction    Action
	Turns            int
}

func (a *Agent) TurnClockwise() {
	switch a.Heading {
	case East:
		a.Heading = South
	case South:
		a.Heading = West
	case West:
		a.Heading = North
	default:
		a.Heading = East
	}
}

func clamp(x, min, max int) int {
	if x < min {
		return min
	}
	if x > max {
		return max
	}
	return x
}

func deg2rad(angle float64) float64 {
	return (math.Pi / 180.0) * angle
}

func vectorFromAngle(angle float64) Vec2 {
	rad := deg2rad(angle)
	return Vec2{
		X: math.Cos(rad),
		Y: math.Sin(rad),
	}
}

// func rad2deg(radians float64) float64 {
// 	return (180.0 / math.Pi) * radians
// }

func (a *Agent) ViewAngle() float64 {
	switch a.Heading {
	case South:
		return 90
	case West:
		return 180
	case North:
		return 270
	default:
		return 0
	}
}

func (a *Agent) DirectionVector() Vec2 {
	return vectorFromAngle(a.ViewAngle())
}

func (g *Game) ObserveEnvironment() {
	// build a triangle based on Field of View Angle, View Distance and Heading

	viewAngle := g.Agent.ViewAngle()
	log.Printf("view angle: %0.2f", viewAngle)

	// todo: optimize this
	numRays := int(15 * g.Agent.ViewDistance)

	currentAngle := viewAngle - g.Agent.FieldOfViewAngle/2.0
	angleStep := g.Agent.FieldOfViewAngle / float64(numRays)

	for {
		g.CastRay(currentAngle)
		currentAngle += angleStep
	}
}

func (g *Game) CastRay(angle float64) {
	radians := deg2rad(angle)
	// calculate a direction vector based on the angle
	dx := math.Cos(radians)
	dy := math.Sin(radians)

	log.Printf("Direction vector for angle %0.2f is (%0.4f,%0.4f)", angle, dx, dy)

	position := g.Agent.Position

	// cx,cy will track where we are, starting at user's current position
	cx := position.X
	cy := position.Y

	// calculate farthest x,y our ray can travel based on agent's view distance
	maxX := cx + int(float64(dx)*g.Agent.ViewDistance)
	maxY := cy + int(float64(dy)*g.Agent.ViewDistance)

	// clamp maxX and maxY to global grid boundaries
	maxX = clamp(maxX, 0, GridWidth)
	maxY = clamp(maxY, 0, GridHeight)

	log.Printf("Starting position: %d,%d; Max position of ray: %d,%d", cx, cy, maxX, maxY)

	// stepX and stepY determine whether we increase or decrease x and y based on the direction vector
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

	// how much t increases to cross a vertical gridline
	tDeltaX := 1 / math.Abs(dx)
	// how much t in creases to cross a horizontal gridline
	tDeltaY := 1 / math.Abs(dy)

	// look ahead at progression along ray to determine whether we cross x or y gridline first
	// another way to think about them is "time until we cross vertical (tMaxX) / horizontal (tMaxY) boundary"
	var tMaxX, tMaxY float64
	if dx > 0 {
		tMaxX = float64((cx+1)-position.X) / dx
	} else {
		tMaxX = float64(position.X-cx) / math.Abs(dx)
	}
	if dy > 0 {
		tMaxY = float64((cy+1)-position.Y) / dy
	} else {
		tMaxY = float64(position.Y-cy) / math.Abs(dy)
	}

	// loop until we reach our view distance or hit a wall
	for {
		// mark cx,cy visible if it's within sector/range
		mapCell := g.CanonicalMap[cx][cy]
		g.Agent.KnownMap[cx][cy] = mapCell

		if mapCell == Wall {
			log.Println("ray has hit a wall")
			break
		}

		if tMaxX < tMaxY {
			cx += stepX
			tMaxX += tDeltaX
			if tMaxX > g.Agent.ViewDistance {
				log.Println("ray has reached its max travel distance")
				break
			}
		} else {
			cy += stepY
			tMaxY += tDeltaY
			if tMaxY > g.Agent.ViewDistance {
				log.Println("ray has reached its max travel distance")
				break
			}
		}

		if cx <= 0 || cy <= 0 || cx >= GridWidth || cy >= GridHeight {
			log.Println("ray has reached a grid boundary")
			break
		}
	}
}

type Game struct {
	Agent        Agent
	CanonicalMap Map
}

func (g *Game) SetAgentMoveDestination() {

}

func (g *Game) MoveAgentForward() {

}

func (g *Game) Step() {
	// What should player do next?

	// if circle around user has unoccluded unknowns, turn clockwise
	if g.Agent.Turns > 0 && g.Agent.Turns%4 == 0 {
		// move agent forward along its current heading
		direction := g.Agent.DirectionVector()
		moveDistance := 5.0
		g.Agent.MoveDestination = Point{
			X: int(direction.X * moveDistance),
			Y: int(direction.Y * moveDistance),
		}

	} else {
		g.Agent.TurnClockwise()
		g.Agent.Turns++
	}
}

func (g *Game) Draw(w *gc.Window) {
	w.Erase()

	for x, col := range g.Agent.KnownMap {
		for y, cell := range col {
			w.Move(y, x)
			if x == g.Agent.Position.X && y == g.Agent.Position.Y {
				var char byte
				switch g.Agent.Heading {
				case East:
					char = '>'
				case South:
					char = 'v'
				case West:
					char = '<'
				default:
					char = '^'
				}
				w.AddChar(gc.Char(char))
				continue
			}
			switch cell {
			case Unknown:
				w.AddChar(gc.Char('?'))
			case Wall:
				w.AddChar(gc.Char('#'))
			case Empty:
				w.AddChar(gc.Char('.'))
			}
		}
	}
}

func setupLogger() (*os.File, error) {
	f, err := os.OpenFile("debug.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	log.SetOutput(f)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	return f, nil
}

func main() {
	logFile, err := setupLogger()
	if err != nil {
		panic(err)
	}
	defer logFile.Close()

	var emptyMap [][]Cell = make([][]Cell, GridWidth)
	var canonicalGrid [][]Cell = make([][]Cell, GridWidth)

	for x := range GridWidth {
		col := make([]Cell, GridHeight)
		for y := range GridHeight {
			col[y] = Unknown
		}
		emptyMap[x] = col
		canonicalGrid[x] = make([]Cell, GridHeight)
	}

	agent := Agent{
		Position:         Point{15, 20},
		Heading:          North,
		KnownMap:         emptyMap,
		ViewDistance:     10,
		FieldOfViewAngle: 90,
		LastAction:       MoveForward,
		CurrentAction:    MoveForward,
	}

	mapPath := "data/map1.txt"
	mapData, err := os.ReadFile(mapPath)
	if err != nil {
		log.Fatalf("cannot read map from path %s", mapPath)
	}

	mapStr := string(mapData)

	mapStr = strings.Trim(mapStr, "\n")
	lines := strings.Split(mapStr, "\n")
	if len(lines) != GridHeight {
		log.Fatalf("expected map to have %d lines, but there are %d\n", GridHeight, len(lines))
	}
	for y, line := range lines {
		if len(line) != GridWidth {
			log.Fatalf("expected map line to have %d characters, but there are %d\n", GridWidth, len(line))
		}
		for x, chr := range line {
			canonicalGrid[x][y] = Cell(chr)
		}
	}

	game := &Game{
		Agent:        agent,
		CanonicalMap: canonicalGrid,
	}

	stdscr, err := gc.Init()
	if err != nil {
		log.Fatalf("goncurses.Init: %v", err)
	}
	defer gc.End()

	// basic terminal modes
	gc.Echo(false)
	gc.CBreak(true)
	gc.Cursor(0)

	// model: grid of booleans
	cells := make([][]bool, GridHeight)
	for y := 0; y < GridHeight; y++ {
		cells[y] = make([]bool, GridWidth)
	}

	for {
		// handle too-small terminals
		rows, cols := stdscr.MaxYX()
		if rows < GridHeight || cols < GridWidth {
			stdscr.Erase()
			stdscr.MovePrint(0, 0,
				fmt.Sprintf("Terminal too small. Need at least %dx%d (columns x rows). Current: %dx%d. Resize or quit (q).",
					GridWidth, GridHeight,
					cols, rows))
			stdscr.Refresh()

			ch := stdscr.GetChar()
			if ch == 'q' || ch == 'Q' {
				return
			}
			continue
		}

		// run until game manually quit or we discover the whole map
		game.ObserveEnvironment()
		game.Draw(stdscr)
		game.Step()
		stdscr.Refresh()

		time.Sleep(2000 * time.Millisecond)
	}
}
