// Package routes is the composition root and public route-registration entry.
package routes

import (
	"io/fs"
	"net/http"

	"github.com/eryajf/xirang/controller"
)

type Application struct{ controllers *controller.Group }

func NewApplication(webFS fs.FS) (*Application, error) {
	controllers, err := controller.NewGroup(webFS)
	if err != nil {
		return nil, err
	}
	return &Application{controllers: controllers}, nil
}

func (a *Application) Handler() http.Handler { return a.controllers.System.Handler() }
func (a *Application) Address() string       { return a.controllers.System.Address() }
func (a *Application) Close() error          { return a.controllers.System.Close() }
