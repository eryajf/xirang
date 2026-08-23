package auth

import (
	"time"

	"github.com/eryajf/xirang/model/system"
)

// RefreshSession is deliberately separate from User: it is an authentication
// concern while the account itself remains in the system identity domain.
type RefreshSession struct {
	ID           string          `json:"id" gorm:"primaryKey;size:36"`
	FamilyID     string          `json:"familyId" gorm:"size:36;index;not null"`
	UserID       uint            `json:"userId" gorm:"index;not null"`
	User         system.User     `json:"-" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	TokenHash    string          `json:"-" gorm:"size:64;uniqueIndex;not null"`
	ExpiresAt    time.Time       `json:"expiresAt" gorm:"index;not null"`
	RevokedAt    *time.Time      `json:"revokedAt" gorm:"index"`
	ReplacedByID *string         `json:"replacedById" gorm:"size:36"`
	Replacement  *RefreshSession `json:"-" gorm:"foreignKey:ReplacedByID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	IPAddress    string          `json:"ipAddress" gorm:"size:64"`
	UserAgent    string          `json:"userAgent" gorm:"size:512"`
	CreatedAt    time.Time       `json:"createdAt"`
}
