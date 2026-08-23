package system

import "gorm.io/gorm"

// Service exposes the database boundary for identity, permission, platform and
// audit services. WithDB binds all service calls to a request transaction.
type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service                 { return &Service{db: db} }
func (s *Service) WithDB(db *gorm.DB) *Service { return &Service{db: db} }
func (s *Service) DB() *gorm.DB                { return s.db }
