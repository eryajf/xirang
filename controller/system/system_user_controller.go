package system

import (
	"fmt"

	systemReq "github.com/eryajf/xirang/model/system/request"
	"github.com/eryajf/xirang/public/tools"

	"github.com/gin-gonic/gin"
)

type UserController struct{}

// Add 添加记录
func (m *UserController) Add(c *gin.Context) {
	req := new(systemReq.UserAddReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.Add(c, req)
	})
}

// Update 更新记录
func (m *UserController) Update(c *gin.Context) {
	req := new(systemReq.UserUpdateReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.Update(c, req)
	})
}

// List 记录列表
func (m *UserController) List(c *gin.Context) {
	req := new(systemReq.UserListReq)
	fmt.Println("abc", c.Query("deptId"))
	fmt.Println("abcd", c.Query("username"))
	tools.Run(c, req, func() (any, any) {
		return UserLogic.List(c, req)
	})
}

// Delete 删除记录
func (m UserController) Delete(c *gin.Context) {
	req := new(systemReq.UserDeleteReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.Delete(c, req)
	})
}

// ChangePwd 更新密码
func (m UserController) ChangePwd(c *gin.Context) {
	req := new(systemReq.UserChangePwdReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.ChangePwd(c, req)
	})
}

// ChangeUserStatus 更改用户状态
func (m UserController) ChangeUserStatus(c *gin.Context) {
	req := new(systemReq.UserChangeUserStatusReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.ChangeUserStatus(c, req)
	})
}

// GetUserRoleIds 获取用户所属角色的ID列表
func (m UserController) GetUserRoleIds(c *gin.Context) {
	req := new(systemReq.GetUserRoleIdsReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.GetUserRoleIds(c, req)
	})
}

// GetUserInfo 获取当前登录用户信息
func (uc UserController) GetUserInfo(c *gin.Context) {
	req := new(systemReq.UserGetUserInfoReq)
	tools.Run(c, req, func() (any, any) {
		return UserLogic.GetUserInfo(c, req)
	})
}
