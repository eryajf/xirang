package system

import (
	"fmt"

	"github.com/eryajf/xirang/global"
	"github.com/eryajf/xirang/model/system"
	systemReq "github.com/eryajf/xirang/model/system/request"
	"github.com/eryajf/xirang/model/system/response"

	"github.com/eryajf/xirang/public/tools"

	"github.com/gin-gonic/gin"
)

type MenuLogic struct{}

// Add 添加数据
func (l MenuLogic) Add(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	r, ok := req.(*systemReq.MenuAddReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	if menuService.Exist(tools.H{"name": r.Name}) {
		return nil, tools.NewMySqlError(fmt.Errorf("菜单名称已存在"))

	}

	// 获取当前用户
	// ctxUser, err := userService.GetCurrentLoginUser(c)
	// if err != nil {
	// 	return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户信息失败"))
	// }
	// TODO: 暂时写死，目前没有开jwt认证
	ctxUser := &system.User{
		Username: "admin",
	}

	menu := system.Menu{
		BaseOperator: global.BaseOperator{
			Creator: ctxUser.Username,
		},
		ParentId:        r.ParentId,
		MenuType:        r.MenuType,
		Title:           r.Title,
		Name:            r.Name,
		Path:            r.Path,
		Component:       r.Component,
		Rank:            r.Rank,
		Redirect:        r.Redirect,
		Icon:            r.Icon,
		ExtraIcon:       r.ExtraIcon,
		EnterTransition: r.EnterTransition,
		LeaveTransition: r.LeaveTransition,
		ActivePath:      r.ActivePath,
		Auths:           r.Auths,
		FrameSrc:        r.FrameSrc,
		FrameLoading:    r.FrameLoading,
		KeepAlive:       r.KeepAlive,
		HiddenTag:       r.HiddenTag,
		ShowLink:        r.ShowLink,
		ShowParent:      r.ShowParent,
	}

	err := menuService.Add(&menu)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("创建记录失败: %s", err.Error()))
	}

	return nil, nil
}

// List 数据列表
func (l MenuLogic) List(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	_, ok := req.(*systemReq.MenuListReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	menus, err := menuService.List()
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取资源列表失败: %s", err.Error()))
	}

	rets := make([]system.Menu, 0)
	for _, menu := range menus {
		rets = append(rets, *menu)
	}
	count, err := menuService.Count()
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取资源总数失败"))
	}

	return response.MenuListRsp{
		Total: count,
		Menus: rets,
	}, nil
}

// Update 更新数据
func (l MenuLogic) Update(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	r, ok := req.(*systemReq.MenuUpdateReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	filter := tools.H{"id": int(r.ID)}
	if !menuService.Exist(filter) {
		return nil, tools.NewMySqlError(fmt.Errorf("该ID对应的记录不存在"))
	}

	// 获取当前登陆用户
	// ctxUser, err := userService.GetCurrentLoginUser(c)
	// if err != nil {
	// 	return nil, tools.NewMySqlError(fmt.Errorf("获取当前登陆用户失败"))
	// }
	// TODO: 暂时写死，目前没有开jwt认证
	ctxUser := &system.User{
		Username: "admin",
	}

	oldData := new(system.Menu)
	err := menuService.Find(filter, oldData)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取记录失败: %s", err.Error()))
	}

	menu := system.Menu{
		BaseModel: oldData.BaseModel,
		BaseOperator: global.BaseOperator{
			Creator: oldData.Creator,
			Updater: ctxUser.Username,
		},
		ParentId:        r.ParentId,
		MenuType:        r.MenuType,
		Title:           r.Title,
		Name:            r.Name,
		Path:            r.Path,
		Component:       r.Component,
		Rank:            r.Rank,
		Redirect:        r.Redirect,
		Icon:            r.Icon,
		ExtraIcon:       r.ExtraIcon,
		EnterTransition: r.EnterTransition,
		LeaveTransition: r.LeaveTransition,
		ActivePath:      r.ActivePath,
		Auths:           r.Auths,
		FrameSrc:        r.FrameSrc,
		FrameLoading:    r.FrameLoading,
		KeepAlive:       r.KeepAlive,
		HiddenTag:       r.HiddenTag,
		ShowLink:        r.ShowLink,
		ShowParent:      r.ShowParent,
	}

	err = menuService.Update(&menu)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("更新记录失败: %s", err.Error()))
	}

	return nil, nil
}

// Delete 删除数据
func (l MenuLogic) Delete(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	r, ok := req.(*systemReq.MenuDeleteReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	filter := tools.H{"id": int(r.ID)}
	if !menuService.Exist(filter) {
		return nil, tools.NewMySqlError(fmt.Errorf("该ID对应的记录不存在"))
	}
	// 删除接口
	err := menuService.Delete([]uint{r.ID})
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("删除接口失败: %s", err.Error()))
	}
	return nil, nil
}

// GetTree 数据树
func (l MenuLogic) GetTree(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	_, ok := req.(*systemReq.MenuGetTreeReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c

	menus, err := menuService.List()
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取资源列表失败: " + err.Error()))
	}

	tree := genMenuTree(0, menus)

	return tree, nil
}

// GetAccessTree 获取用户菜单树
func (l MenuLogic) GetAccessTree(c *gin.Context, req interface{}) (data interface{}, rspError interface{}) {
	r, ok := req.(*systemReq.MenuGetAccessTreeReq)
	if !ok {
		return nil, tools.ReqAssertErr
	}
	_ = c
	// 校验
	filter := tools.H{"id": r.ID}
	if !userService.Exist(filter) {
		return nil, tools.NewValidatorError(fmt.Errorf("该用户不存在"))
	}
	user := new(system.User)
	err := userService.Find(filter, user)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("在MySQL查询用户失败: " + err.Error()))
	}
	var roleIds []uint
	for _, role := range user.Roles {
		roleIds = append(roleIds, role.ID)
	}
	menus, err := menuService.ListUserMenus(roleIds)
	if err != nil {
		return nil, tools.NewMySqlError(fmt.Errorf("获取资源列表失败: " + err.Error()))
	}

	tree := genMenuTree(0, menus)

	return tree, nil
}
