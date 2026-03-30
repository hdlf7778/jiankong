package attachment

import (
	"errors"
	"go.uber.org/zap"
	"io"
	"mime/multipart"
	"os"
	"time"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/attachment"
	"www.offcn.com/caiji/model/attachment/request"
)

type Service struct{}

// DelFilePath 兼容旧采集 删除fujianpath表数据
func (s *Service) DelFilePath(id int) error {
	err := global.GVA_DB.Delete(&attachment.Path{}, id).Error
	return err
}

// GetFilePath 兼容旧采集系统 文件路径在单独的数据表
func (s *Service) GetFilePath(aid int) ([]attachment.Path, error) {
	var paths []attachment.Path
	err := global.GVA_DB.Where("aid = ?", aid).Find(&paths).Error
	return paths, err
}

// DelFile 删除文件
func (s *Service) DelFile(aid int) error {
	info, err := s.GetFileInfo(aid)
	if err != nil {
		return err
	}

	if err := s.DeleteFile(info.Filepath); err != nil {
		return err
	}

	if err := s.DelFileData(aid); err != nil {
		return err
	}

	return nil
}

// SaveUploadData 保存上传数据
func (s *Service) SaveUploadData(info request.UploadData) error {
	var saveData []attachment.Attachment
	for _, item := range info.FileData {
		saveData = append(saveData, attachment.Attachment{Filename: item.Filename, Filepath: item.Filepath, Filenote: item.Filepath, Username: info.Username, Biaoqian: info.Biaoqian, Addtime: info.Addtime, Downtime: info.Downtime, Isdel: info.Isdel})
	}

	err := global.GVA_DB.Create(&saveData).Error
	return err
}

// UpdateFileInfo 更新文件备注
func (s *Service) UpdateFileInfo(info attachment.Attachment) error {
	err := global.GVA_DB.Model(attachment.Attachment{}).Where("aid = ?", info.Aid).Update("filenote", info.Filenote).Error
	return err
}

// GetList 附件管理列表
func (s *Service) GetList(info request.ListRequest) (list []attachment.Attachment, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	db := global.GVA_DB.Model(&attachment.Attachment{})

	if info.Filename != "" {
		db.Where("filename like ?", "%"+info.Filename+"%")
	}

	if info.Filenote != "" {
		db.Where("filenote like ?", "%"+info.Filenote+"%")
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}
	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&list).Error
	return
}

// UploadFile 文件上传
func (s *Service) UploadFile(file *multipart.FileHeader) (filepath string, filename string, err error) {
	// 读取文件后缀
	//ext := path.Ext(file.Filename)

	// 读取文件名
	//filename := strings.TrimSuffix(file.Filename, ext)
	filename = file.Filename

	// 尝试创建此路径
	urlPath := time.Now().Format("2006/0102")
	filepathLocal := global.GVA_CONFIG.Attachment.FileStorePath + "/" + urlPath
	mkdirErr := os.MkdirAll(filepathLocal, os.ModePerm)
	if mkdirErr != nil {
		global.GVA_LOG.Error("function os.MkdirAll() Filed", zap.Any("err", mkdirErr.Error()))
		return "", "", errors.New("function os.MkdirAll() Filed, err:" + mkdirErr.Error())
	}

	// 拼接新文件名
	// 拼接路径和文件名
	p := filepathLocal + "/" + filename
	filepath = "/" + urlPath + "/" + filename

	f, openError := file.Open() // 读取文件
	if openError != nil {
		global.GVA_LOG.Error("function file.Open() Filed", zap.Any("err", openError.Error()))
		return "", "", errors.New("function file.Open() Filed, err:" + openError.Error())
	}
	defer f.Close() // 创建文件 defer 关闭

	out, createErr := os.Create(p)
	if createErr != nil {
		global.GVA_LOG.Error("function os.Create() Filed", zap.Any("err", createErr.Error()))

		return "", "", errors.New("function os.Create() Filed, err:" + createErr.Error())
	}
	defer out.Close() // 创建文件 defer 关闭

	_, copyErr := io.Copy(out, f) // 传输（拷贝）文件
	if copyErr != nil {
		global.GVA_LOG.Error("function io.Copy() Filed", zap.Any("err", copyErr.Error()))
		return "", "", errors.New("function io.Copy() Filed, err:" + copyErr.Error())
	}
	return
}

func (s *Service) DeleteFile(key string) error {
	p := global.GVA_CONFIG.Attachment.FileStorePath + "/" + key
	if err := os.Remove(p); err != nil {
		return errors.New("本地文件删除失败, err:" + err.Error())
	}
	return nil
}

// GetFileInfo 获取附件信息
func (s *Service) GetFileInfo(aid int) (attachment.Attachment, error) {
	var fileInfo attachment.Attachment
	err := global.GVA_DB.First(&fileInfo, aid).Error
	return fileInfo, err
}

// DelFileData 删除附件表数据
func (s *Service) DelFileData(aid int) error {
	err := global.GVA_DB.Delete(&attachment.Attachment{}, aid).Error
	return err
}
