package wormtunnel

import (
	tea "github.com/charmbracelet/bubbletea"
	"main.go/config"
	"main.go/internal/animation/base"
)

const (
	empty = iota
	hWall
	vWall
	cornerNE // ┐
	cornerSW // └
	cornerSE // ┘
	cornerNW // ┌
)

// This is not exactly in a finished state
// But it is good enough for now, it needs revisiting and reworking at some point.
type vec2 struct {
	x int
	y int
}

type WormTunnel struct {
	base.Base
	grid  [][]int
	worms []*worm
}

type worm struct {
	hedPos     vec2
	hedDir     vec2
	body       []vec2
	moveLength int
}

func (w *worm) addToBody() {
	var last vec2
	if len(w.body) > 0 {
		last = w.body[len(w.body)-1]
	} else {
		last = w.hedPos
	}
	last.x = last.x - 1
	w.body = append(w.body, last)
}

func (m *WormTunnel) Init() tea.Cmd {
	return nil
}

// New implements the base.IAnimation interface.
func (m *WormTunnel) New(appConfig config.AppConfig) base.IAnimation {
	return &WormTunnel{
		Base: base.Base{Config: appConfig, TimeScale: appConfig.WormTunnel.TimeScale},
	}
}

func (m *WormTunnel) GetTimeScale() float64 {
	return m.TimeScale
}

func (m *WormTunnel) Name() string {
	return "WormTunnel"
}
