package router

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"io/ioutil"
	"net/http"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/router/announcement_detail"
	"www.offcn.com/caiji/router/articles"
	"www.offcn.com/caiji/router/attachment"
	"www.offcn.com/caiji/router/example"
	"www.offcn.com/caiji/router/prompt"
	"www.offcn.com/caiji/router/system"
	"www.offcn.com/caiji/router/taskmonitor"
)

type RouterGroup struct {
	System             system.RouterGroup
	Example            example.RouterGroup
	Article            articles.RouterGroup
	Attachment         attachment.RouterGroup
	Prompt             prompt.PromptRouter
	AnnouncementDetail announcement_detail.RouterGroup
	TaskMonitor        taskmonitor.RouterGroup
}

var RouterGroupApp = new(RouterGroup)

// ForwardERPRequest 将请求转发到指定的ERP接口，并返回结果
func ForwardERPRequest(c *gin.Context, path string) {
	// 获取配置中的ERP请求地址
	domain := global.GVA_CONFIG.Erp.GetErpRequestConfig()
	erpURL := domain + path

	// 解析请求参数
	var requestParams interface{}
	if err := c.ShouldBindJSON(&requestParams); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 将请求参数转换为JSON字符串
	requestBytes, err := json.Marshal(requestParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求参数序列化失败"})
		return
	}

	// 创建一个新的HTTP请求
	req, err := http.NewRequest("POST", erpURL, bytes.NewBuffer(requestBytes))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建请求失败"})
		return
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")

	// 使用默认的HTTP客户端发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "请求失败"})
		return
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取响应失败"})
		return
	}

	// 直接将响应返回给客户端
	c.Data(resp.StatusCode, "application/json", body)
}
