package request

import (
	"www.offcn.com/caiji/model/common/request"
	"www.offcn.com/caiji/model/system"
)

type SysDictionaryDetailSearch struct {
	system.SysDictionaryDetail
	request.PageInfo
}
