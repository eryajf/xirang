package auth

import "gorm.io/gorm"

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service                 { return &Service{db: db} }
func (s *Service) WithDB(db *gorm.DB) *Service { return &Service{db: db} }
func (s *Service) DB() *gorm.DB                { return s.db }
