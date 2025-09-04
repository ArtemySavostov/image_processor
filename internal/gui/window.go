package gui

import (
	"image_processor/internal/image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type Window struct {
	app          fyne.App
	window       fyne.Window
	imageDisplay *canvas.Image
	loader       *image.Loader
}

func NewWindow() *Window {
	myApp := app.New()
	myWindow := myApp.NewWindow("Image Processor")
	myWindow.Resize(fyne.NewSize(1000, 700))

	return &Window{
		app:    myApp,
		window: myWindow,
		loader: image.NewLoader(),
	}
}

func (w *Window) SetupUI() {
	w.imageDisplay = canvas.NewImageFromResource(nil)
	w.imageDisplay.FillMode = canvas.ImageFillContain

	loadButton := widget.NewButton("Загрузить изображение", w.onLoadImage)

	content := container.NewBorder(
		loadButton,
		nil,
		nil,
		nil,
		w.imageDisplay,
	)

	w.window.SetContent(content)
}

func (w *Window) onLoadImage() {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, w.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()

		imageResource, err := w.loader.LoadFromURI(reader.URI())
		if err != nil {
			dialog.ShowError(err, w.window)
			return
		}

		w.imageDisplay.Resource = imageResource
		w.imageDisplay.Refresh()
	}, w.window)
}

func (w *Window) ShowAndRun() {
	w.window.ShowAndRun()
}
