package attachment

import (
	"github.com/gin-gonic/gin"
	v1 "www.offcn.com/caiji/api/v1"
	"www.offcn.com/caiji/middleware"
)

type Router struct{}

func (a *Router) InitAttachmentRouter(Router *gin.RouterGroup) {
	attachmentRouter := Router.Group("attachment").Use(middleware.OperationRecord())
	attachmentApi := v1.ApiGroupApp.AttachmentApiGroup.AttachmentApi

	{
		attachmentRouter.POST("list", attachmentApi.List)                 // 附件列表
		attachmentRouter.POST("upload", attachmentApi.UploadFile)         // 上传附件
		attachmentRouter.POST("uploadData", attachmentApi.SaveUploadData) // 保存上传文件数据
		attachmentRouter.POST("editFileInfo", attachmentApi.EditFileInfo) // 修改附件备注
		attachmentRouter.POST("deleteFile", attachmentApi.DeleteFile)     // 删除附件
	}
}
