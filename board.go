package main

const VIRTUAL_SIDE_LENGTH = 8

type Board struct {
	Cells         [VIRTUAL_SIDE_LENGTH][VIRTUAL_SIDE_LENGTH]Cell
	SelectedColor Color
}

type Cell struct {
	Color Color // R, G, B
}
