package files

import (
	"mime/multipart"
)

type FileUploadService struct{}

func (f *FileUploadService) FileUpload(header *multipart.FileHeader) {
	//oss := upload.NewOss()
	//filePath, key, uploadErr := oss.UploadFile(header)
	//if uploadErr != nil {
	//	panic(err)
	//}
}
