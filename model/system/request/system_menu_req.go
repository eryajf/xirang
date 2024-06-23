package request

// MenuAddReq 添加资源结构体
type MenuAddReq struct {
	Name            string `json:"name" validate:"required,min=1,max=50"`
	Title           string `json:"title" validate:"required,min=1,max=50"`
	Icon            string `json:"icon" validate:"min=0,max=50"`
	Path            string `json:"path" validate:"required,min=1,max=100"`
	Redirect        string `json:"redirect" validate:"min=0,max=100"`
	Component       string `json:"component" validate:"required,min=1,max=100"`
	ParentId        uint   `json:"parentId"`
	MenuType        uint   `json:"menuType" validate:"oneof=0 1 2 3"`
	Rank            uint   `json:"rank" validate:"gte=1,lte=999"`
	ExtraIcon       string `json:"extraIcon"`
	EnterTransition string `json:"enterTransition"`
	LeaveTransition string `json:"leaveTransition"`
	ActivePath      string `json:"activePath"`
	Auths           string `json:"auths"`
	FrameSrc        string `json:"frameSrc"`
	FrameLoading    bool   `json:"frameLoading"`
	KeepAlive       bool   `json:"keepAlive"`
	HiddenTag       bool   `json:"hiddenTag"`
	ShowLink        bool   `json:"showLink"`
	ShowParent      bool   `json:"showParent"`
}

// MenuUpdateReq 更新资源结构体
type MenuUpdateReq struct {
	ID              uint   `json:"id" validate:"required"`
	Name            string `json:"name" validate:"required,min=1,max=50"`
	Title           string `json:"title" validate:"required,min=1,max=50"`
	Icon            string `json:"icon" validate:"min=0,max=50"`
	Path            string `json:"path" validate:"required,min=1,max=100"`
	Redirect        string `json:"redirect" validate:"min=0,max=100"`
	Component       string `json:"component" validate:"required,min=1,max=100"`
	ParentId        uint   `json:"parentId"`
	MenuType        uint   `json:"menuType" validate:"oneof=0 1 2 3"`
	Rank            uint   `json:"rank" validate:"gte=1,lte=999"`
	ExtraIcon       string `json:"extraIcon"`
	EnterTransition string `json:"enterTransition"`
	LeaveTransition string `json:"leaveTransition"`
	ActivePath      string `json:"activePath"`
	Auths           string `json:"auths"`
	FrameSrc        string `json:"frameSrc"`
	FrameLoading    bool   `json:"frameLoading"`
	KeepAlive       bool   `json:"keepAlive"`
	HiddenTag       bool   `json:"hiddenTag"`
	ShowLink        bool   `json:"showLink"`
	ShowParent      bool   `json:"showParent"`
}

// MenuListReq 列表结构体
type MenuListReq struct {
}

// MenuDeleteReq 删除资源结构体
type MenuDeleteReq struct {
	MenuIds []uint `json:"menuIds" validate:"required"`
}

// MenuGetTreeReq 获取菜单树结构体
type MenuGetTreeReq struct {
}

// MenuGetAccessTreeReq 获取用户菜单树
type MenuGetAccessTreeReq struct {
	ID uint `json:"id" form:"id"`
}
