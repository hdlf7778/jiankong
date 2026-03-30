package utils

import (
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"net/http"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/prompt/request"
)

type Erp struct{}

type Re struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data"`
}

func GetPositionList(listDetail request.ListDetail) (data Re, err error) {
	domain := global.GVA_CONFIG.Erp.GetErpRequestConfig()
	url := domain + "/api/caiJi/position/list"
	fmt.Print(url)
	erpHeader := make(http.Header)
	erpHeader.Set("Content-Type", "application/json")
	listDetailByte, _ := json.Marshal(listDetail)
	erpRequest := NewRequest(url, "POST", string(listDetailByte), erpHeader)
	erpResponse, err := SendRequest(erpRequest)
	fmt.Print(erpResponse)
	if err != nil {
		global.GVA_LOG.Error("获取职位失败", zap.String("response", erpResponse), zap.Error(err))
	}
	err = json.Unmarshal([]byte(erpResponse), &data)
	if err != nil {
		err = fmt.Errorf("erpResponse 解析失败")
		return
	}
	return
}
