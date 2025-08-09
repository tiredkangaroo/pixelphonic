package main

import "github.com/veandco/go-sdl2/sdl"

type Color uint8 // RGB values
const (
	ColorNone Color = iota
	ColorWhite
	ColorRed
	ColorOrange
	ColorYellow
	ColorGreen
	ColorBlue
	ColorPurple
	ColorBlack
)

func (c Color) String() string {
	switch c {
	case ColorWhite:
		return "white"
	case ColorRed:
		return "red"
	case ColorOrange:
		return "orange"
	case ColorYellow:
		return "yellow"
	case ColorGreen:
		return "green"
	case ColorBlue:
		return "blue"
	case ColorPurple:
		return "purple"
	case ColorBlack:
		return "black"
	default:
		return "none"
	}
}

func (c Color) FrequencyHz() Frequency {
	switch c {
	case ColorWhite:
		return 440
	case ColorRed:
		return 494
	case ColorOrange:
		return 523
	case ColorYellow:
		return 587
	case ColorGreen:
		return 659
	case ColorBlue:
		return 698
	case ColorPurple:
		return 784
	case ColorBlack:
		return 880
	default:
		return 0
	}
}

func (c Color) Uint32(pfmt *sdl.PixelFormat) uint32 {
	switch c {
	case ColorWhite:
		return sdl.MapRGB(pfmt, 255, 255, 255)
	case ColorRed:
		return sdl.MapRGB(pfmt, 255, 0, 0)
	case ColorOrange:
		return sdl.MapRGB(pfmt, 255, 165, 0)
	case ColorYellow:
		return sdl.MapRGB(pfmt, 255, 255, 0)
	case ColorGreen:
		return sdl.MapRGB(pfmt, 0, 255, 0)
	case ColorBlue:
		return sdl.MapRGB(pfmt, 0, 0, 255)
	case ColorPurple:
		return sdl.MapRGB(pfmt, 128, 0, 128)
	case ColorBlack:
		return sdl.MapRGB(pfmt, 0, 0, 0)
	default:
		return 0x00000000
	}
}

type Frequency uint16

func (f Frequency) Color() Color {
	switch f {
	case 440:
		return ColorWhite
	case 494:
		return ColorRed
	case 523:
		return ColorOrange
	case 587:
		return ColorYellow
	case 659:
		return ColorGreen
	case 698:
		return ColorBlue
	case 784:
		return ColorPurple
	case 880:
		return ColorBlack
	default:
		return ColorNone
	}
}
