package main

import "log/slog"

func main() {
	renderer := NewRenderer()
	board := &Board{
		SelectedColor: ColorRed,
	}

	err := renderer.Start(board)
	if err != nil {
		slog.Error("start renderer (fatal)", "error", err)
		return
	}
}
