package image

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
)

type Loader struct{}

func NewLoader() *Loader {
	return &Loader{}
}

func (l *Loader) LoadFromURI(uri fyne.URI) (fyne.Resource, error) {
	return storage.LoadResourceFromURI(uri)
}
