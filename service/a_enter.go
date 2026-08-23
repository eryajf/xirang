// Package service owns the GORM-facing database service groups.
package service

import (
	"gorm.io/gorm"

	authservice "github.com/eryajf/xirang/service/auth"
	systemservice "github.com/eryajf/xirang/service/system"
)

type Group struct {
	DB     *gorm.DB
	Auth   *authservice.Service
	System *systemservice.Service
}

func NewGroup(db *gorm.DB) *Group {
	return &Group{DB: db, Auth: authservice.New(db), System: systemservice.New(db)}
}

func (g *Group) WithDB(db *gorm.DB) *Group { return NewGroup(db) }
