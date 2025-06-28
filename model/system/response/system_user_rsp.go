package response

import "github.com/eryajf/xirang/model/system"

type UserListRsp struct {
	Total int        `json:"total"`
	List  []UserList `json:"list"`
}

type UserList struct {
	ID       uint   `json:"id"`       //主键
	Username string `json:"username"` // 用户名
	Nickname string `json:"nickname"` // 昵称
	// Avatar        string `json:"avatar"`        // 头像
	Gender        uint           `json:"gender"`        //性别 1男 2女 3未知
	GivenName     string         `json:"givenName"`     // 花名
	Email         string         `json:"email"`         // 邮箱
	Mobile        string         `json:"mobile"`        // 手机号
	PostalAddress string         `json:"postalAddress"` // 地址
	JobNumber     string         `json:"jobNumber"`     // 工号
	Position      string         `json:"position"`      //  职位
	Introduction  string         `json:"introduction"`  // 个人简介
	Status        uint           `json:"status"`        // 状态
	CreatedAt     string         `json:"createdAt"`     // 创建时间
	Dept          Dept           `json:"dept"`
	Roles         []*system.Role `json:"roles"` // 角色列表
}

type Dept struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
