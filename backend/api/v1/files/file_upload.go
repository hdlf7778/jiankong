package files

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/common/response"
)

type FileUploadApi struct{}

func (f *FileUploadApi) FileUpload(c *gin.Context) {
	_, header, err := c.Request.FormFile("file")
	if err != nil {
		global.GVA_LOG.Error("接收文件失败!", zap.Error(err))
		response.FailWithMessage("接收文件失败", c)
		return
	}
	fmt.Println(header)
}
