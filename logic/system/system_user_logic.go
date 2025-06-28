package system

import (
	"fmt"

	"github.com/eryajf/xirang/config"
	"github.com/eryajf/xirang/global"
	"github.com/eryajf/xirang/model/system"
	systemReq "github.com/eryajf/xirang/model/system/request"
	systemRsp "github.com/eryajf/xirang/model/system/response"
	"github.com/eryajf/xirang/public/tools"

	"github.com/gin-gonic/gin"
	"github.com/thoas/go-funk"
)

type UserLogic struct{}

// Add 添加数据
func (l UserLogic) Add(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserAddReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	if userService.Exist(tools.H{"username": r.Username}) {
		return nil, tools.NewValidatorError(fmt.Errorf("用户名已存在,请勿重复添加"))
	}

	// TODO: 创建的时候没有传递角色信息，这个需要加上。
	roles, err := roleService.GetRolesByIds(r.RoleIds)
	if err != nil {
		return nil, tools.NewValidatorError(fmt.Errorf("根据角色ID获取角色信息失败"))
	}

	// 获取当前登陆用户
	ctxUser, err := userService.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户失败"))
	}

	user := system.User{
		Username:      r.Username,
		Nickname:      r.Nickname,
		GivenName:     r.GivenName,
		Email:         r.Email,
		JobNumber:     r.JobNumber,
		Mobile:        r.Mobile,
		Avatar:        r.Avatar,
		PostalAddress: r.PostalAddress,
		Position:      r.Position,
		Introduction:  r.Introduction,
		Status:        r.Status,
		DeptID:        r.DeptID,
		Gender:        r.Gender,
		Roles:         roles,
		BaseOperator: global.BaseOperator{
			Creator: ctxUser.Username,
		},
	}

	err = userService.Add(&user)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("向MySQL创建用户失败：%s", err.Error()))
	}
	return nil, nil
}

// List 数据列表
func (l UserLogic) List(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserListReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	users, err := userService.List(r)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取用户列表失败：%s", err.Error()))
	}
	rests := make([]systemRsp.UserList, 0)
	if len(users) == 0 {
		return systemRsp.UserListRsp{
			Total: 0,
			List:  rests,
		}, nil
	}
	count, err := userService.ListCount(r)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取用户总数失败：%s", err.Error()))
	}
	for _, u := range users {
		deptTmp := new(system.Dept)
		err := deptService.Find(tools.H{"id": u.DeptID}, deptTmp)
		if err != nil {
			return nil, tools.NewMySqlError(fmt.Errorf("在MySQL查询部门失败：%s", err.Error()))
		}
		rests = append(rests, systemRsp.UserList{
			ID:            u.ID,
			Username:      u.Username,
			Nickname:      u.Nickname,
			Gender:        u.Gender,
			GivenName:     u.GivenName,
			Email:         u.Email,
			Mobile:        u.Mobile,
			PostalAddress: u.PostalAddress,
			JobNumber:     u.JobNumber,
			Position:      u.Position,
			Introduction:  u.Introduction,
			Status:        u.Status,
			Roles:         u.Roles,
			CreatedAt:     u.CreatedAt.Format("2006-01-02 15:04:05"),
			Dept: systemRsp.Dept{
				ID:   deptTmp.ID,
				Name: deptTmp.Name,
			}})
	}

	return systemRsp.UserListRsp{
		Total: int(count),
		List:  rests,
	}, nil
}

// Update 更新数据
func (l UserLogic) Update(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserUpdateReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	if !userService.Exist(tools.H{"id": r.ID}) {
		return nil, tools.NewMySqlError(fmt.Errorf("该记录不存在"))
	}

	// 获取当前登陆用户
	ctxUser, err := userService.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户失败"))
	}

	roles, _ := roleService.GetRolesByIds(r.RoleIds)
	if len(roles) == 0 {
		return nil, tools.NewValidatorError(fmt.Errorf("根据角色ID获取角色信息失败"))
	}

	// 先获取用户信息
	oldData := new(system.User)
	err = userService.Find(tools.H{"id": r.ID}, oldData)
	if err != nil {
		return nil, tools.NewMySqlError(err)
	}

	// 拼装新的用户信息
	user := system.User{
		BaseModel:     oldData.BaseModel,
		Status:        oldData.Status,
		Username:      r.Username,
		Nickname:      r.Nickname,
		GivenName:     r.GivenName,
		Email:         r.Email,
		JobNumber:     r.JobNumber,
		Mobile:        r.Mobile,
		Avatar:        r.Avatar,
		Gender:        r.Gender,
		PostalAddress: r.PostalAddress,
		Position:      r.Position,
		Introduction:  r.Introduction,
		BaseOperator: global.BaseOperator{
			Creator: oldData.Creator,
			Updater: ctxUser.Username,
		},
		Roles:  roles,
		DeptID: r.DeptID,
	}

	err = userService.Update(&user)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL更新用户失败：%s", err.Error()))
	}

	return nil, nil
}

// Delete 删除数据
func (l UserLogic) Delete(c *gin.Context, req any) (data any, rspError any) {
	// TODO: 这里的前端传参字段对应有些问题
	r, ok := req.(*systemReq.UserDeleteReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	if len(r.Ids) == 0 {
		return nil, tools.NewValidatorError(fmt.Errorf("没有选择要删除的用户"))
	}

	for _, id := range r.Ids {
		filter := tools.H{"id": int(id)}
		if !userService.Exist(filter) {
			return nil, tools.NewMySqlError(fmt.Errorf("有用户不存在"))
		}
	}

	ctxUser, err := userService.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户失败"))
	}

	if funk.Contains(r.Ids, ctxUser.ID) {
		return nil, tools.NewValidatorError(fmt.Errorf("用户不能删除自己"))
	}

	err = userService.Delete(r.Ids)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL删除用户失败: %s", err.Error()))
	}

	return nil, nil
}

// ChangePwd 修改密码
func (l UserLogic) ChangePwd(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserChangePwdReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c
	// 前端传来的密码是rsa加密的,先解密
	// 密码通过RSA解密
	decodeOldPassword, err := tools.RSADecrypt([]byte(r.OldPassword), config.Conf.System.RSAPrivateBytes)
	if err != nil {
		return nil, tools.NewValidatorError(fmt.Errorf("原密码解析失败"))
	}
	decodeNewPassword, err := tools.RSADecrypt([]byte(r.NewPassword), config.Conf.System.RSAPrivateBytes)
	if err != nil {
		return nil, tools.NewValidatorError(fmt.Errorf("新密码解析失败"))
	}
	r.OldPassword = string(decodeOldPassword)
	r.NewPassword = string(decodeNewPassword)
	// 获取当前用户
	user, err := userService.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户失败"))
	}
	if tools.NewParPasswd(user.Password) != r.OldPassword {
		return nil, tools.NewValidatorError(fmt.Errorf("原密码错误"))
	}

	// 更新密码
	err = userService.ChangePwd(user.Username, tools.NewGenPasswd(r.NewPassword))
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL更新密码失败: %s", err.Error()))
	}

	return nil, nil
}

// ChangeUserStatus 修改用户状态
func (l UserLogic) ChangeUserStatus(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserChangeUserStatusReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c
	// 校验工作
	filter := tools.H{"id": r.ID}
	if !userService.Exist(filter) {
		return nil, tools.NewValidatorError(fmt.Errorf("该用户不存在"))
	}
	user := new(system.User)
	err := userService.Find(filter, user)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL查询用户失败: %s", err.Error()))
	}

	if r.Status == 1 && r.Status == user.Status {
		return nil, tools.NewValidatorError(fmt.Errorf("用户已经是在职状态"))
	}
	if r.Status == 2 && r.Status == user.Status {
		return nil, tools.NewValidatorError(fmt.Errorf("用户已经是离职状态"))
	}

	// 获取当前登录用户，只有管理员才能够将用户状态改变
	// 获取当前登陆用户角色排序最小值（最高等级角色）以及当前用户
	minSort, _, err := userService.GetCurrentUserMinRoleSort(c)
	if err != nil {
		return nil, tools.NewValidatorError(fmt.Errorf("获取当前登陆用户角色排序最小值失败"))
	}

	if int(minSort) != 1 {
		return nil, tools.NewValidatorError(fmt.Errorf("只有管理员才能更改用户状态"))
	}

	err = userService.ChangeStatus(int(r.ID), int(r.Status))
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL更新用户状态失败: %s", err.Error()))
	}
	return nil, nil
}

// GetUserRoleIds 获取用户所属角色ID列表
func (l UserLogic) GetUserRoleIds(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.GetUserRoleIdsReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	// 校验工作
	filter := tools.H{"id": r.ID}
	if !userService.Exist(filter) {
		return nil, tools.NewValidatorError(fmt.Errorf("该用户不存在"))
	}

	user := new(system.User)
	err := userService.Find(filter, user)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL查询用户失败: %s", err.Error()))
	}

	roleIds := make([]uint, 0)
	for _, role := range user.Roles {
		roleIds = append(roleIds, role.ID)
	}

	return roleIds, nil
}

// GetUserInfo 获取用户信息
func (l UserLogic) GetUserInfo(c *gin.Context, req any) (data any, rspError any) {
	r, ok := req.(*systemReq.UserGetUserInfoReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}

	_ = c
	_ = r

	user, err := userService.GetCurrentLoginUser(c)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取当前用户信息失败: %s", err.Error()))
	}
	return user, nil
}

// ============ user logic ============

// CommonAddDept 标准创建分组
func CommonAddDept(dept *system.Dept) error {
	// 在数据库中创建组
	err := deptService.Add(dept)
	if err != nil {
		return err
	}

	// 默认创建分组之后，需要将admin添加到分组中
	adminInfo := new(system.User)
	err = userService.Find(tools.H{"id": 1}, adminInfo)
	if err != nil {
		return err
	}

	err = deptService.AddUserToDept(dept, []system.User{*adminInfo})
	if err != nil {
		return err
	}

	return nil
}

// CommonUpdateDept 标准更新分组
func CommonUpdateDept(oldDept, newDept *system.Dept) error {
	err := deptService.Update(newDept)
	if err != nil {
		return err
	}
	return nil
}

// CommonAddUser 标准创建用户
func CommonAddUser(user *system.User, depts []*system.Dept) error {
	// 用户信息的预置处理
	if user.Nickname == "" {
		user.Nickname = "佚名"
	}

	// 先将用户添加到MySQL
	err := userService.Add(user)
	if err != nil {
		return tools.NewMySqlError(fmt.Errorf("向MySQL创建用户失败：%s", err.Error()))
	}

	// 处理用户归属的组
	// for _, dept := range depts {
	// 	// 先将用户和部门信息维护到MySQL
	// 	err := deptService.AddUserToDept(dept, []system.User{*user})
	// 	if err != nil {
	// 		return tools.NewMySqlError(fmt.Errorf("向MySQL添加用户到分组关系失败：%s", err.Error()))
	// 	}
	// }
	return nil
}

// CommonUpdateUser 标准更新用户
func CommonUpdateUser(oldUser, newUser *system.User, deptId []uint) error {
	err := userService.Update(newUser)
	if err != nil {
		return tools.NewMySqlError(fmt.Errorf("在MySQL更新用户失败：%s", err.Error()))
	}

	// //判断部门信息是否有变化有变化则更新相应的数据库
	// oldDeptIds := tools.StringToSlice(oldUser.DepartmentId, ",")
	// addDeptIds, removeDeptIds := tools.ArrUintCmp(oldDeptIds, deptId)

	// // 先处理添加的部门
	// adddepts, err := deptService.GetDeptByIds(addDeptIds)
	// if err != nil {
	// 	return tools.NewMySqlError(fmt.Errorf("根据部门ID获取部门信息失败%s", err.Error()))
	// }
	// for _, dept := range adddepts {
	// 	// 先将用户和部门信息维护到MySQL
	// 	err := deptService.AddUserToDept(dept, []system.User{*newUser})
	// 	if err != nil {
	// 		return tools.NewMySqlError(fmt.Errorf("向MySQL添加用户到分组关系失败：%s", err.Error()))
	// 	}
	// }

	// // 再处理删除的部门
	// removedepts, err := deptService.GetDeptByIds(removeDeptIds)
	// if err != nil {
	// 	return tools.NewMySqlError(fmt.Errorf("根据部门ID获取部门信息失败%s", err.Error()))
	// }
	// for _, dept := range removedepts {
	// 	err := deptService.RemoveUserFromDept(dept, []system.User{*newUser})
	// 	if err != nil {
	// 		return tools.NewMySqlError(fmt.Errorf("在MySQL将用户从分组移除失败：%s", err.Error()))
	// 	}
	// }
	return nil
}
