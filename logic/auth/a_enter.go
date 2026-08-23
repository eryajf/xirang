package auth

import authservice "github.com/eryajf/xirang/service/auth"

type Logic struct{ Service *authservice.Service }

func New(service *authservice.Service) *Logic                    { return &Logic{Service: service} }
func (l *Logic) WithService(service *authservice.Service) *Logic { return &Logic{Service: service} }
