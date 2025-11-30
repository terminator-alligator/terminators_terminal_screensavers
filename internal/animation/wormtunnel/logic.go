package wormtunnel

import (
	"math"
	"math/rand"
)

// simInit initializes the grid and adds the first worm
func (m *WormTunnel) simInit() {
	m.worms = nil
	m.grid = make([][]int, m.Width)
	for i := range m.grid {
		m.grid[i] = make([]int, m.Height)
	}
	for x := 0; x < m.Width; x++ {
		for y := 0; y < m.Height; y++ {
			m.grid[x][y] = empty
		}
	}
	m.addWorm()
}

// addWorm creates a new worm at a default location
func (m *WormTunnel) addWorm() {
	// Start moving Right (East)
	w := &worm{hedPos: vec2{10, 10}, hedDir: vec2{1, 0}}
	for i := 0; i < 7; i++ {
		w.addToBody()
	}
	m.worms = append(m.worms, w)
}

// safeSet safely sets a grid character if coordinates are within bounds.
func (m *WormTunnel) safeSet(x, y int, val int) {
	if x >= 0 && x < m.Width && y >= 0 && y < m.Height {
		m.grid[x][y] = val
	}
}

// safeDrawWall sets a grid character only if it doesn't overwrite an existing corner.
// This preserves the corners placed by the Turn logic during the next frame's straight movement.
func (m *WormTunnel) safeDrawWall(x, y int, val int) {
	if x >= 0 && x < m.Width && y >= 0 && y < m.Height {
		current := m.grid[x][y]
		// If the current cell is a corner piece, do not overwrite it with a straight wall.
		if current >= cornerNE && current <= cornerNW {
			return
		}
		m.grid[x][y] = val
	}
}

// simUpdate updates the simulation state
func (m *WormTunnel) simUpdate() {
	for _, w := range m.worms {
		// 1. Update the body segments
		for i := len(w.body) - 1; i >= 0; i-- {
			if i == 0 {
				w.body[0] = w.hedPos
			} else {
				w.body[i] = w.body[i-1]
			}
		}

		// 2. Capture direction BEFORE moving or turning
		oldDir := w.hedDir

		// 3. Move the head
		w.hedPos = vec2{w.hedPos.x + w.hedDir.x, w.hedPos.y + w.hedDir.y}
		w.moveLength--
		m.bounceCheck(w)

		// 4. Determine new direction (Turn Logic)
		if w.moveLength <= 0 {
			if rand.Float64() <= 0.25 {
				if rand.Float64() <= 0.5 {
					m.turnLeft(w)
				} else {
					m.turnRight(w)
				}
			}
			w.moveLength = 4 + rand.Intn(5)
		}

		newDir := w.hedDir
		x, y := w.hedPos.x, w.hedPos.y

		// 5. Clear the path at the new head position
		m.safeSet(x, y, empty)

		// 6. Draw Walls based on transition from OldDir to NewDir
		if oldDir == newDir {
			// We use safeDrawWall to ensure we don't overwrite corners placed by a previous turn.
			if math.Abs(float64(newDir.x)) == 1 {
				m.safeDrawWall(x, y-1, hWall)
				m.safeDrawWall(x, y+1, hWall)
			} else {
				m.safeDrawWall(x-1, y, vWall)
				m.safeDrawWall(x+1, y, vWall)
			}
		} else {
			dx, dy := oldDir.x, oldDir.y
			ndx, ndy := newDir.x, newDir.y

			switch {
			// East (1,0) -> South (0,1)
			case dx == 1 && ndy == 1:
				m.safeSet(x, y-1, hWall)      // Top (Keep straight wall)
				m.safeSet(x+1, y, vWall)      // Right (Start new wall)
				m.safeSet(x+1, y-1, cornerNE) // Outer Corner
				m.safeSet(x-1, y+1, cornerNE) // Inner Corner

			// East (1,0) -> North (0,-1)
			case dx == 1 && ndy == -1:
				m.safeSet(x, y+1, hWall)      // Bottom
				m.safeSet(x+1, y, vWall)      // Right
				m.safeSet(x+1, y+1, cornerSE) // Outer Corner
				m.safeSet(x-1, y-1, cornerSE) // Inner Corner

			// West (-1,0) -> South (0,1)
			case dx == -1 && ndy == 1:
				m.safeSet(x, y-1, hWall)      // Top
				m.safeSet(x-1, y, vWall)      // Left
				m.safeSet(x-1, y-1, cornerNW) // Outer Corner
				m.safeSet(x+1, y+1, cornerNW) // Inner Corner

			// West (-1,0) -> North (0,-1)
			case dx == -1 && ndy == -1:
				m.safeSet(x, y+1, hWall)      // Bottom
				m.safeSet(x-1, y, vWall)      // Left
				m.safeSet(x-1, y+1, cornerSW) // Outer Corner
				m.safeSet(x+1, y-1, cornerSW) // Inner Corner

			// South (0,1) -> East (1,0)
			case dy == 1 && ndx == 1:
				m.safeSet(x-1, y, vWall)      // Left
				m.safeSet(x, y+1, hWall)      // Bottom
				m.safeSet(x-1, y+1, cornerSW) // Outer Corner
				m.safeSet(x+1, y-1, cornerSW) // Inner Corner

			// South (0,1) -> West (-1,0)
			case dy == 1 && ndx == -1:
				m.safeSet(x+1, y, vWall)      // Right
				m.safeSet(x, y+1, hWall)      // Bottom
				m.safeSet(x+1, y+1, cornerSE) // Outer Corner
				m.safeSet(x-1, y-1, cornerSE) // Inner Corner

			// North (0,-1) -> East (1,0)
			case dy == -1 && ndx == 1:
				m.safeSet(x-1, y, vWall)      // Left
				m.safeSet(x, y-1, hWall)      // Top
				m.safeSet(x-1, y-1, cornerNW) // Outer Corner
				m.safeSet(x+1, y+1, cornerNW) // Inner Corner

			// North (0,-1) -> West (-1,0)
			case dy == -1 && ndx == -1:
				m.safeSet(x+1, y, vWall)      // Right
				m.safeSet(x, y-1, hWall)      // Top
				m.safeSet(x+1, y-1, cornerNE) // Outer Corner
				m.safeSet(x-1, y+1, cornerNE) // Inner Corner
			}
		}
	}
}

// bounceCheck wraps the worm around the screen edges
func (m *WormTunnel) bounceCheck(w *worm) {
	if w.hedPos.x < 0 {
		w.hedPos.x = m.Width - 1
	} else if w.hedPos.x >= m.Width {
		w.hedPos.x = 0
	}
	if w.hedPos.y < 0 {
		w.hedPos.y = m.Height - 1
	} else if w.hedPos.y >= m.Height {
		w.hedPos.y = 0
	}
}

// turnRight rotates the direction vector 90 degrees clockwise
func (m *WormTunnel) turnRight(w *worm) {
	w.hedDir = vec2{-w.hedDir.y, w.hedDir.x}
}

// turnLeft rotates the direction vector 90 degrees counter-clockwise
func (m *WormTunnel) turnLeft(w *worm) {
	w.hedDir = vec2{w.hedDir.y, -w.hedDir.x}
}
