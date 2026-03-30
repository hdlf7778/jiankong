package request

import (
	"www.offcn.com/caiji/model/common/request"
	"www.offcn.com/caiji/model/system"
)

type SysOperationRecordSearch struct {
	system.SysOperationRecord
	request.PageInfo
}
