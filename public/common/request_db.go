package common

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const TransactionContextKey = "xirang.transaction"

func RequestDB(c *gin.Context, fallback *gorm.DB) *gorm.DB {
	if value, ok := c.Get(TransactionContextKey); ok {
		if db, ok := value.(*gorm.DB); ok {
			return db
		}
	}
	return fallback
}
func SetRequestDB(c *gin.Context, db *gorm.DB) { c.Set(TransactionContextKey, db) }
