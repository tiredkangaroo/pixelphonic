package main

import (
	"fmt"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const RENDERER_SIDE_LENGTH = 640
const CELL_SIDE_LENGTH = RENDERER_SIDE_LENGTH / VIRTUAL_SIDE_LENGTH
const FPS = 30

type Renderer struct {
	window  *sdl.Window
	surface *sdl.Surface
	board   *Board
}

func (r *Renderer) Start(b *Board) error {
	r.board = b

	if err := sdl.Init(sdl.INIT_EVERYTHING); err != nil {
		return err
	}

	var err error
	r.window, err = sdl.CreateWindow("pixelphonic", sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED, RENDERER_SIDE_LENGTH, RENDERER_SIDE_LENGTH+50, sdl.WINDOW_SHOWN)
	if err != nil {
		return fmt.Errorf("create window: %w", err)
	}
	r.surface, err = r.window.GetSurface()
	if err != nil {
		return fmt.Errorf("get window surface: %w", err)
	}

	for {
		t := time.Now()
		if !r.loop() {
			break // r.loop returned false, so we want to exit
		}
		time.Sleep((time.Second / time.Duration(FPS)) - time.Since(t)) // sleep to maintain FPS
		r.window.UpdateSurface()
	}
	return nil
}

func (r *Renderer) loop() bool {
	if r.surface == nil || r.window == nil {
		return false
	}

	for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
		switch event := event.(type) {
		case *sdl.QuitEvent:
			sdl.Quit()
			return false
		case *sdl.MouseButtonEvent:
			if event.Type == sdl.MOUSEBUTTONDOWN {
				r.handleMouseClick(event)
			}
		}
	}
	for rowNumber, row := range r.board.Cells {
		for columnNumber, cell := range row {
			r.surface.FillRect(&sdl.Rect{
				X: int32(columnNumber) * CELL_SIDE_LENGTH,
				Y: int32(rowNumber) * CELL_SIDE_LENGTH,
				W: CELL_SIDE_LENGTH,
				H: CELL_SIDE_LENGTH,
			}, cell.Color.Uint32(r.surface.Format))
		}
	}

	r.renderMenu()

	return true
}

func (r *Renderer) renderMenu() {
	r.renderColorSelection()
	r.renderVolumeButton()
}

func (r *Renderer) renderColorSelection() {
	for i, color := range []Color{ColorRed, ColorOrange, ColorYellow, ColorGreen, ColorBlue, ColorPurple, ColorBlack} {
		r.surface.FillRect(&sdl.Rect{
			X: int32(i*35) + 10,
			Y: RENDERER_SIDE_LENGTH + 25,
			W: 20,
			H: 20,
		}, color.Uint32(r.surface.Format))
	}
}

func (r *Renderer) renderVolumeButton() {
	r.surface.FillRect(&sdl.Rect{
		X: RENDERER_SIDE_LENGTH - 30,
		Y: RENDERER_SIDE_LENGTH + 25,
		W: 20,
		H: 20,
	}, ColorWhite.Uint32(r.surface.Format))
}

func (r *Renderer) handleMouseClick(event *sdl.MouseButtonEvent) bool {
	if event.Button != sdl.BUTTON_LEFT {
		return false
	}

	row := int(event.Y / CELL_SIDE_LENGTH)
	column := int(event.X / CELL_SIDE_LENGTH)

	if row < 0 || row >= VIRTUAL_SIDE_LENGTH || column < 0 || column >= VIRTUAL_SIDE_LENGTH {
		// handle the other clicks, like color selection
		if !r.handleColorSelection(event.X, event.Y) {
			return r.handleVolumeButtonPress(event.X, event.Y)
		}
		return false
	}

	cell := &r.board.Cells[row][column]
	cell.Color = r.board.SelectedColor
	return false
}

func (r *Renderer) handleColorSelection(x, y int32) bool {
	colors := []Color{ColorRed, ColorOrange, ColorYellow, ColorGreen, ColorBlue, ColorPurple, ColorBlack}
	for i, color := range colors {
		if x >= int32(i*35)+10 && x <= int32(i*35)+30 && y >= RENDERER_SIDE_LENGTH+25 && y <= RENDERER_SIDE_LENGTH+45 {
			// Set the selected color in the board
			r.board.SelectedColor = color
			return true
		}
	}
	return false
}

func (r *Renderer) handleVolumeButtonPress(x, y int32) bool {
	if x < RENDERER_SIDE_LENGTH-30 || x > RENDERER_SIDE_LENGTH-10 || y < RENDERER_SIDE_LENGTH+25 || y > RENDERER_SIDE_LENGTH+45 {
		return false // not within the volume button area
	}

	frequencies := make([]Frequency, VIRTUAL_SIDE_LENGTH*VIRTUAL_SIDE_LENGTH)
	for _, row := range r.board.Cells {
		for _, cell := range row {
			frequencies = append(frequencies, cell.Color.FrequencyHz())
		}
	}

	ap := AudioPlayer{
		frequencies: frequencies,
	}
	ap.Play()
	select {}

}

func NewRenderer() *Renderer {
	return &Renderer{}
}
