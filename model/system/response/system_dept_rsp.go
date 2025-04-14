package response

import "github.com/eryajf/xirang/model/system"

type DeptListRsp struct {
	List []system.Dept `json:"list"`
}
