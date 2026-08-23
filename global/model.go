package global

import "time"

// BaseModel is shared by persistent domain entities. It intentionally contains
// no database handle or mutable application singleton.
type BaseModel struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
