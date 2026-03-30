package request

import (
	"www.offcn.com/caiji/model/common/request"
	"www.offcn.com/caiji/model/system"
)

type SysDictionarySearch struct {
	system.SysDictionary
	request.PageInfo
}
