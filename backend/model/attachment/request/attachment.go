package request

import "www.offcn.com/caiji/model/system/request"

type ListRequest struct {
	request.SearchApiParams
	Filename string `json:"filename"`
	Filenote string `json:"filenote"`
}

type UploadData struct {
	Isdel    int        `json:"isdel"`
	Addtime  int        `json:"addtime"`
	Downtime int        `json:"downtime"`
	Username string     `json:"username"`
	Biaoqian string     `json:"biaoqian"`
	FileData []FileInfo `json:"file_data"`
}

type FileInfo struct {
	Filepath string `json:"filepath"`
	Filename string `json:"filename"`
}
