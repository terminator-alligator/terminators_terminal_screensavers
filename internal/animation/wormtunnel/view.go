package wormtunnel

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var baseStyle = lipgloss.NewStyle().
	Background(lipgloss.ANSIColor(0)).
	Foreground(lipgloss.ANSIColor(7))

var bgRender = baseStyle.Render(" ")

var wallChars = []string{
	baseStyle.Render(""),  // empty
	baseStyle.Render("─"), // hWall
	baseStyle.Render("│"), // vWall
	baseStyle.Render("┐"), // cornerNE
	baseStyle.Render("└"), // cornerSW
	baseStyle.Render("┘"), // cornerSE
	baseStyle.Render("┌"), // cornerNW
}

var (
	wormHeadChar = baseStyle.Render("@")
	wormBodyChar = baseStyle.Render("#")
)

func (m *WormTunnel) View() string {
	if m.Width == 0 || m.Height == 0 || len(m.grid) == 0 {
		return ""
	}

	var view strings.Builder
	// Pre-allocate with a reasonable capacity
	view.Grow(m.Width * m.Height * 12)

	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			rendered := false

			for _, w := range m.worms {
				// Check for Worm Head
				if w.hedPos.x == x && w.hedPos.y == y {
					view.WriteString(wormHeadChar)
					rendered = true
					break
				}

				if !rendered {
					for _, b := range w.body {
						if b.x == x && b.y == y {
							view.WriteString(wormBodyChar)
							rendered = true
							break
						}
					}
					if rendered {
						break
					}
				}
			}

			if !rendered {
				wallType := m.grid[x][y]
				if wallType != empty {
					view.WriteString(wallChars[wallType])
				} else {
					view.WriteString(bgRender)
				}
			}

		}
		if y < m.Height-1 {
			view.WriteRune('\n')
		}
	}
	return view.String()
}
