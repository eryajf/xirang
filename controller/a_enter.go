// Package controller owns HTTP binding and delegates each business group.
package controller

import (
	"io/fs"

	systemcontroller "github.com/eryajf/xirang/controller/system"
	"github.com/eryajf/xirang/logic"
	"github.com/eryajf/xirang/service"
)

type Group struct {
	System *systemcontroller.App
	Logic  *logic.Group
}

func NewGroup(webFS fs.FS) (*Group, error) {
	system, err := systemcontroller.New(webFS)
	if err != nil {
		return nil, err
	}
	services := service.NewGroup(system.Database())
	return &Group{System: system, Logic: logic.NewGroup(services)}, nil
}
