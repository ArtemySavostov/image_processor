package main

import (
	"image_processor/internal/gui"
)

func main() {
	window := gui.NewWindow()
	window.SetupUI()

	window.ShowAndRun()
}
