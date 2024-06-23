package system

import "github.com/eryajf/xirang/global"

type Menu struct {
	global.BaseModel
	global.BaseOperator
	ParentId        uint   `gorm:"default:0;comment:'父菜单编号(编号为0时表示根菜单)'" json:"parentId"`
	MenuType        uint   `json:"menuType" gorm:"size:1;comment:菜单类型 0:菜单 1:按钮 2:iframe 3:外链"` //菜单类型
	Title           string `gorm:"type:varchar(50);comment:'菜单标题(中文名)'" json:"title"`
	Name            string `gorm:"type:varchar(50);comment:'菜单名f称(英文名, 可用于国际化)'" json:"name"`
	Path            string `gorm:"type:varchar(100);comment:'菜单访问路径'" json:"path"`
	Component       string `gorm:"type:varchar(100);comment:'前端组件路径'" json:"component"`
	Rank            uint   `gorm:"type:int(3);default:999;comment:'菜单顺序(1-999)'" json:"rank"`
	Redirect        string `gorm:"type:varchar(100);comment:'重定向路径'" json:"redirect"`
	Icon            string `gorm:"type:varchar(50);comment:'菜单图标'" json:"icon"`
	ExtraIcon       string `gorm:"type:varchar(50);comment:'菜单名称右侧的额外图标'" json:"extraIcon"`
	EnterTransition string `gorm:"type:varchar(50);comment:'当前页面进场动画'" json:"enterTransition"`
	LeaveTransition string `gorm:"type:varchar(50);comment:'当前页面离场动画'" json:"leaveTransition"`
	ActivePath      string `gorm:"type:varchar(100);comment:'将某个菜单激活'" json:"activePath"`
	Auths           string `gorm:"type:varchar(100);comment:'按钮级别权限设置'" json:"auths"`
	FrameSrc        string `gorm:"type:varchar(100);comment:'需要内嵌的iframe链接地址'" json:"frameSrc"`
	FrameLoading    bool   `gorm:"size:1;comment:'内嵌的iframe页面是否开启首次加载动画'" json:"frameLoading"`
	KeepAlive       bool   `gorm:"size:1;;comment:'是否缓存该路由页面'" json:"keepAlive"`
	HiddenTag       bool   `gorm:"size:1;;comment:'当前菜单名称或自定义信息禁止添加到标签页'" json:"hiddenTag"`
	ShowLink        bool   `gorm:"size:1;;comment:'是否展示链接'" json:"showLink"`
	ShowParent      bool   `gorm:"size:1;;comment:'是否展示父级菜单'" json:"showParent"`
	FixedTag        bool   `gorm:"size:1;;comment:'是否固定在标签页'" json:"fixedTag"`

	// Status     uint    `gorm:"type:tinyint(1);default:1;comment:'菜单状态(正常/禁用, 默认正常)'" json:"status"`
	// Hidden     uint    `gorm:"type:tinyint(1);default:2;comment:'菜单在侧边栏隐藏(1隐藏，2显示)'" json:"hidden"`
	// AlwaysShow uint    `gorm:"type:tinyint(1);default:2;comment:'忽略之前定义的规则，一直显示根路由(1忽略，2不忽略)'" json:"alwaysShow"`
	// Breadcrumb uint    `gorm:"type:tinyint(1);default:1;comment:'面包屑可见性(可见/隐藏, 默认可见)'" json:"breadcrumb"`
	// Creator    string  `gorm:"type:varchar(20);comment:'创建人'" json:"creator"`
	// Children []*Menu `gorm:"-" json:"children"`                  // 子菜单集合
	Roles []*Role `gorm:"many2many:role_menus;" json:"roles"` // 角色菜单多对多关系
}
