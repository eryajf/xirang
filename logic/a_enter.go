// Package logic holds cross-entity business rules and transaction orchestration.
package logic

import (
	authlogic "github.com/eryajf/xirang/logic/auth"
	systemlogic "github.com/eryajf/xirang/logic/system"
	"github.com/eryajf/xirang/service"
)

type Group struct {
	Services *service.Group
	Auth     *authlogic.Logic
	System   *systemlogic.Logic
}

func NewGroup(services *service.Group) *Group {
	return &Group{Services: services, Auth: authlogic.New(services.Auth), System: systemlogic.New(services.System)}
}
