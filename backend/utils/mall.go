package utils

import (
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"net/http"
	"strings"
	"time"
	"www.offcn.com/caiji/global"
)

type Mall struct {
}

type GetOssUploadResult struct {
	Code    int        `json:"code"`
	Message string     `json:"msg"`
	Data    *TokenInfo `json:"data"`
}

type UploadToken struct {
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`
	Expiration      string `json:"expiration"`
	SecurityToken   string `json:"securityToken"`
	Cache           int    `json:"cache"`
}

type TokenInfo struct {
	UploadToken `json:"tokenInfo"`
}

func GetOssUploadToken() (data *UploadToken, err error) {
	ak, sk, domain := global.GVA_CONFIG.Mall.GetMallOpenRequestConfig()
	url := domain + "/open/goodsPoster/getOssUploadToken"
	mallHeader := make(http.Header)
	mallHeader.Set("Content-Type", "application/json")
	mallHeader.Set("Authorization", "Basic "+global.GVA_CONFIG.Mall.GetSign(ak, sk))
	mallRequest := NewRequest(url, "POST", "", mallHeader)
	mallResponse, err := SendRequest(mallRequest)
	if err != nil {
		global.GVA_LOG.Error("获取oss token失败", zap.String("response", mallResponse), zap.Error(err))
	}
	var result GetOssUploadResult
	err = json.Unmarshal([]byte(mallResponse), &result)
	if err != nil {
		return nil, err
	}
	if result.Code != 0 {
		return nil, err
	}
	return &result.Data.UploadToken, nil
}

// 根据离散的月份列表生成分表名列表
func GenerateTableNames(months []string) ([]string, error) {
	var tables []string
	for _, month := range months {
		// 校验月份格式是否正确
		_, err := time.Parse("2006-01", month)
		if err != nil {
			return nil, fmt.Errorf("无效的月份格式: %s", month)
		}
		// 将连字符替换为下划线，并生成表名
		formattedMonth := strings.Replace(month, "-", "_", 1)
		tableName := fmt.Sprintf("`coll_news_%s`", formattedMonth)
		tables = append(tables, tableName)
	}
	return tables, nil
}
