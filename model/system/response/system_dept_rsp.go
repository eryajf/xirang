package response

import "github.com/eryajf/xirang/model/system"

type DeptListRsp struct {
	Depts []system.Dept `json:"depts"`
}
