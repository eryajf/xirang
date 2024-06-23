package global

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 每个对象的基础 model
type BaseModel struct {
	ID        uint           `json:"id" gorm:"primaryKey;autoIncrement;comment:主键"` //主键
	CreatedAt time.Time      `json:"createdAt" gorm:"comment:创建时间"`                 //创建时间
	UpdatedAt time.Time      `json:"updatedAt" gorm:"comment:最后更新时间"`               //最后更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;comment:删除时间"`                   //删除时间
}

// BaseOperator 操作者
type BaseOperator struct {
	Creator string `gorm:"type:varchar(10);comment:'创建者'" json:"creator"`
	Updater string `gorm:"type:varchar(10);comment:'更新者'" json:"updater"`
}
