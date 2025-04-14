package response

import "github.com/eryajf/xirang/model/system"

type RoleListRsp struct {
	Total int64         `json:"total"`
	List  []system.Role `json:"list"`
}
