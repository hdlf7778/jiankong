package config

import "strings"

type Attachment struct {
	AllowExt      string `mapstructure:"allow-ext" json:"allow-ext" yaml:"allow-ext"`
	FilePath      string `mapstructure:"file-path" json:"file-path" yaml:"file-path"`
	FileStorePath string `mapstructure:"file-store-path" json:"file-store-path" yaml:"file-store-path"`
	PicPath       string `mapstructure:"pic-path" json:"pic-path" yaml:"pic-path"`
	PicStorePath  string `mapstructure:"pic-store-path" json:"pic-store-path" yaml:"pic-store-path"`
	FtpHost       string `mapstructure:"ftp-host" json:"ftp-host" yaml:"ftp-host"`
	FtpPort       int    `mapstructure:"ftp-port" json:"ftp-port" yaml:"ftp-port"`
	FtpUser       string `mapstructure:"ftp-username" json:"ftp-username" yaml:"ftp-username"`
	FtpPass       string `mapstructure:"ftp-password" json:"ftp-password" yaml:"ftp-password"`
}

func (a *Attachment) GetAllowExt() map[string]struct{} {
	allowExt := make(map[string]struct{})
	allowArr := strings.Split(a.AllowExt, "|")
	for _, v := range allowArr {
		allowExt[v] = struct{}{}
	}
	return allowExt
}
