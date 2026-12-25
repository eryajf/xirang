// Package controller owns HTTP binding and application controller wiring.
package controller

import (
	"io/fs"

	systemcontroller "github.com/eryajf/xirang/controller/system"
)

type Group struct {
	System *systemcontroller.App
}

func NewGroup(webFS fs.FS) (*Group, error) {
	system, err := systemcontroller.New(webFS)
	if err != nil {
		return nil, err
	}
	return &Group{System: system}, nil
}
