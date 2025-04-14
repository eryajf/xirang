package system

import "github.com/eryajf/xirang/global"

type User struct {
	global.BaseModel
	global.BaseOperator
	Username      string `gorm:"type:varchar(50);not null;unique;comment:'用户名'" json:"username"` // 用户名
	Password      string `gorm:"size:255;not null;comment:'用户密码'" json:"password"`               // 用户密码
	Nickname      string `gorm:"type:varchar(50);comment:'中文名'" json:"nickname"`                 // 昵称
	Avatar        string `gorm:"type:varchar(255);comment:'头像'" json:"avatar"`                   // 头像
	Gender        uint   `gorm:"type:tinyint;default:2;comment:性别 1男 2女 3未知" json:"gender"`      //性别 1男 2女 3未知
	GivenName     string `gorm:"type:varchar(50);comment:'花名'" json:"givenName"`                 // 花名
	Email         string `gorm:"type:varchar(100);comment:'邮箱'" json:"email"`                    // 邮箱
	Mobile        string `gorm:"type:varchar(15);comment:'手机号'" json:"mobile"`                   // 手机号
	PostalAddress string `gorm:"type:varchar(255);comment:'地址'" json:"postalAddress"`            // 地址
	JobNumber     string `gorm:"type:varchar(20);comment:'工号'" json:"jobNumber"`                 // 工号
	Position      string `gorm:"type:varchar(128);comment:'职位'" json:"position"`                 //  职位
	Introduction  string `gorm:"type:varchar(255);comment:'个人简介'" json:"introduction"`           // 个人简介
	Status        uint   `gorm:"type:tinyint(1);default:1;comment:'状态:1在职, 0离职'" json:"status"`  // 状态
	DeptID        uint   `gorm:"comment:'所属部门ID'" json:"deptID"`                                 // 所属部门
	// Dept          *Dept   `json:"dept"`                                                              // 所属部门
	Roles []*Role `gorm:"many2many:user_roles" json:"roles"` // 角色
}
