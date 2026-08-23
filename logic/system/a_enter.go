package system

import systemservice "github.com/eryajf/xirang/service/system"

// Logic contains system-level rules; it receives a transaction-bound service
// rather than a raw *gorm.DB.
type Logic struct{ Service *systemservice.Service }

func New(service *systemservice.Service) *Logic                    { return &Logic{Service: service} }
func (l *Logic) WithService(service *systemservice.Service) *Logic { return &Logic{Service: service} }
