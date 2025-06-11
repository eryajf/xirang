package request

// UserAddReq 创建资源结构体
type UserAddReq struct {
	// Username      string `json:"username" validate:"required,min=2,max=20"`
	// Password      string `json:"password"`
	// Nickname      string `json:"nickname" validate:"required,min=0,max=20"`
	// GivenName     string `json:"givenName" validate:"min=0,max=20"`
	// Email         string `json:"email" validate:"required,min=0,max=100"`
	// Gender        uint   `json:"gender" validate:"required,oneof=1 2 3"`
	// JobNumber     string `json:"jobNumber" validate:"required,min=0,max=20"`
	// PostalAddress string `json:"postalAddress" validate:"min=0,max=255"`
	// Position      string `json:"position" validate:"min=0,max=255"`
	// Mobile        string `json:"mobile" validate:"required,checkMobile"`
	// Avatar        string `json:"avatar"`
	// Introduction  string `json:"introduction" validate:"min=0,max=255"`
	// Status        uint   `json:"status" validate:"oneof=1 0"`
	// DeptID        uint   `json:"deptID" validate:"required"`
	// RoleIds       []uint `json:"roleIds" validate:"required"`
	Username      string `json:"username" validate:"required,min=2,max=20"`
	Password      string `json:"password" validate:"required"`
	Nickname      string `json:"nickname" validate:"required,min=0,max=20"`
	GivenName     string `json:"givenName" `
	Email         string `json:"email" `
	Gender        uint   `json:"gender" `
	JobNumber     string `json:"jobNumber"`
	PostalAddress string `json:"postalAddress"`
	Position      string `json:"position"`
	Mobile        string `json:"mobile"`
	Avatar        string `json:"avatar"`
	Introduction  string `json:"introduction"`
	Status        uint   `json:"status" validate:"oneof=1 0"`
	DeptID        uint   `json:"deptId" validate:"required,min=1"`
	RoleIds       []uint `json:"roleIds"`
}

// UserUpdateReq 更新资源结构体
type UserUpdateReq struct {
	ID            uint   `json:"id" validate:"required"`
	Username      string `json:"username" validate:"required,min=2,max=20"`
	Password      string `json:"password"`
	Nickname      string `json:"nickname" validate:"required,min=0,max=20"`
	GivenName     string `json:"givenName" validate:"min=0,max=20"`
	Email         string `json:"email" validate:"required,min=0,max=100"`
	Gender        uint   `json:"gender" validate:"required,oneof=1 2 3"`
	JobNumber     string `json:"jobNumber" validate:"required,min=0,max=20"`
	PostalAddress string `json:"postalAddress" validate:"min=0,max=255"`
	Departments   string `json:"departments" validate:"min=0,max=255"`
	Position      string `json:"position" validate:"min=0,max=255"`
	Mobile        string `json:"mobile" validate:"required,checkMobile"`
	Avatar        string `json:"avatar"`
	Introduction  string `json:"introduction" validate:"min=0,max=255"`
	Status        uint   `json:"status" validate:"oneof=1 0"`
	Source        string `json:"source" validate:"min=0,max=20"`
	RoleIds       []uint `json:"roleIds" validate:"required"`
	DeptID        uint   `json:"deptId" validate:"required,min=1"`
}

// UserDeleteReq 批量删除资源结构体
type UserDeleteReq struct {
	Ids []uint `json:"ids" validate:"required"`
}

// UserChangePwdReq 修改密码结构体
type UserChangePwdReq struct {
	OldPassword string `json:"oldPassword" validate:"required"`
	NewPassword string `json:"newPassword" validate:"required"`
}

// UserChangeUserStatusReq 修改用户状态结构体
type UserChangeUserStatusReq struct {
	ID     uint `json:"id" validate:"required"`
	Status uint `json:"status" validate:"oneof=1 2"`
}

// UserGetUserInfoReq 获取用户信息结构体
type UserGetUserInfoReq struct {
}

// UserListReq 获取用户列表结构体
type UserListReq struct {
	Username  string `json:"username" form:"username"`
	Phone     string `json:"phone" form:"phone" `
	Nickname  string `json:"nickname" form:"nickname"`
	GivenName string `json:"givenName" form:"givenName"`
	DeptId    uint   `json:"deptId" form:"deptId"`
	JobNumber uint   `json:"jobNumber" form:"jobNumber"`
	Status    uint   `json:"status" form:"status" `
	PageNum   int    `json:"pageNum" form:"pageNum"`
	PageSize  int    `json:"pageSize" form:"pageSize"`
}

// GetUserRoleIdsReq 获取用户所属角色的ID列表
type GetUserRoleIdsReq struct {
	ID uint `json:"id" form:"id" validate:"required"`
}

// RegisterAndLoginReq 用户登录结构体
type RegisterAndLoginReq struct {
	Username string `form:"username" json:"username" binding:"required"`
	Password string `form:"password" json:"password" binding:"required"`
}
