package attachment

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jlaffaye/ftp"
	"go.uber.org/zap"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/attachment"
	"www.offcn.com/caiji/model/attachment/request"
	"www.offcn.com/caiji/model/common/response"
)

type AttachmentApi struct{}

// DeleteFile 删除文件
func (a *AttachmentApi) DeleteFile(c *gin.Context) {
	var ids []int
	c.ShouldBindJSON(&ids)
	if len(ids) == 0 {
		response.FailWithMessage("附件ID不能为空！", c)
		return
	}

	// 链接ftp
	client, err := ftp.Dial(fmt.Sprintf("%s:%d", global.GVA_CONFIG.Attachment.FtpHost, global.GVA_CONFIG.Attachment.FtpPort))
	if err != nil {
		global.GVA_LOG.Error("ftp链接失败!" + err.Error())
		response.FailWithMessage("文件删除失败"+err.Error(), c)
		return
	}
	defer client.Quit()

	// 登录到 FTP 服务器
	err = client.Login(global.GVA_CONFIG.Attachment.FtpUser, global.GVA_CONFIG.Attachment.FtpPass)
	if err != nil {
		global.GVA_LOG.Error("ftp登陆失败!" + err.Error())
		response.FailWithMessage("文件删除失败"+err.Error(), c)
		return
	}

	for _, aid := range ids {
		// 查询附件信息
		fileData, _ := attachmentService.GetFileInfo(aid)
		if fileData.Aid > 0 {
			if fileData.Filenote == "" {
				// 删除旧采集附件 走旧逻辑
				attachmentPaths, _ := attachmentService.GetFilePath(fileData.Aid)
				for _, p := range attachmentPaths {

					if err := a.delFtp(client, p.Filepath); err != nil {
						global.GVA_LOG.Error("ftp删除文件失败！"+p.Filepath, zap.Error(err))
						continue
					}

					if err := attachmentService.DelFilePath(p.Id); err != nil {
						global.GVA_LOG.Error("fujianpath数据删除失败！"+p.Filepath, zap.Error(err))
					}
				}

				if err := attachmentService.DelFileData(fileData.Aid); err != nil {
					global.GVA_LOG.Error("fujian数据删除失败！"+fileData.Filepath, zap.Error(err))
				}
			} else {
				// 新采集附件
				if err := a.delFtp(client, fileData.Filepath); err != nil {
					global.GVA_LOG.Error("ftp删除文件失败！"+fileData.Filepath, zap.Error(err))
					continue
				}
			}

			if err := attachmentService.DelFile(aid); err != nil {
				global.GVA_LOG.Error("删除附件错误!", zap.Any("aid", aid), zap.Error(err))
			}
		}
	}

	response.Ok(c)
}

func (a *AttachmentApi) List(c *gin.Context) {
	var params request.ListRequest
	c.ShouldBindJSON(&params)

	list, total, err := attachmentService.GetList(params)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithDetailed(response.PageResult{
		List:     list,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, "获取成功", c)
}

// SaveUploadData 保存上传文件数据
func (a *AttachmentApi) SaveUploadData(c *gin.Context) {
	var fileData request.UploadData
	c.ShouldBindJSON(&fileData)
	if len(fileData.FileData) == 0 {
		response.FailWithMessage("附件不能为空！", c)
		return
	}

	if err := attachmentService.SaveUploadData(fileData); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

// EditFileInfo 修改附件备注
func (a *AttachmentApi) EditFileInfo(c *gin.Context) {
	var file attachment.Attachment
	c.ShouldBindJSON(&file)

	if file.Aid == 0 || file.Filenote == "" {
		response.FailWithMessage("参数错误！", c)
		return
	}

	if err := attachmentService.UpdateFileInfo(file); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.Ok(c)
}

// UploadFile 附件上传
func (a *AttachmentApi) UploadFile(c *gin.Context) {
	_, header, err := c.Request.FormFile("file")
	if err != nil {
		global.GVA_LOG.Error("接收文件失败!")
		response.FailWithMessage("接收文件失败", c)
		return
	}

	filepath, filename, err := attachmentService.UploadFile(header)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	//ftp文件上传
	client, err := ftp.Dial(fmt.Sprintf("%s:%d", global.GVA_CONFIG.Attachment.FtpHost, global.GVA_CONFIG.Attachment.FtpPort))
	if err != nil {
		global.GVA_LOG.Error("ftp链接失败!" + err.Error())
		response.FailWithMessage("文件上传失败"+err.Error(), c)
		return
	}
	defer client.Quit()

	// 登录到 FTP 服务器
	err = client.Login(global.GVA_CONFIG.Attachment.FtpUser, global.GVA_CONFIG.Attachment.FtpPass)
	if err != nil {
		global.GVA_LOG.Error("ftp登陆失败!" + err.Error())
		response.FailWithMessage("文件上传失败"+err.Error(), c)
		return
	}

	localPath := global.GVA_CONFIG.Attachment.FileStorePath + filepath
	// 打开文件
	file, err := os.Open(localPath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	ext := path.Ext(filename)

	url, remote := "", ""
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".bmp" {
		url = "http://pics.offcn.com" + filepath
		remote = "/pics" + filepath
	} else {
		url = "http://files.offcn.com" + filepath
		remote = "/files" + filepath
	}

	//创建目录
	remotePath := strings.Replace(remote, filename, "", 1)
	if err := client.MakeDir(remotePath); err != nil {
		global.GVA_LOG.Error(err.Error() + " remotePath:" + remotePath)
	}

	// 上传文件
	err = client.Stor(remote, file)
	if err != nil {
		global.GVA_LOG.Error("文件上传失败!" + err.Error() + " filepath:" + filepath + " filename:" + filename + " remote:" + remote)
		response.FailWithMessage("文件上传失败"+err.Error(), c)
		return
	}

	response.OkWithData(map[string]string{"filepath": filepath, "filename": filename, "url": url}, c)
}

// delFtp 从ftp删除远程文件
func (a *AttachmentApi) delFtp(client *ftp.ServerConn, filepath string) error {
	ext := path.Ext(filepath)

	remote := ""
	if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".bmp" {
		remote = "/pics" + filepath
	} else {
		remote = "/files" + filepath
	}

	if !strings.Contains(remote, ".") {
		return errors.New("这不是一个文件")
	}

	err := client.Delete(remote)
	return err
}
