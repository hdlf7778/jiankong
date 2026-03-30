/*
@Time : 2023/4/8 09:48
@Author : yhb
@File : sys_cat
@Software: GoLand
*/
package system

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
)

type CatApi struct{}

// Hide 栏目弃用
func (cat *CatApi) Hide(c *gin.Context) {
	idStr := c.Query("id")
	id, _ := strconv.Atoi(idStr)
	if id == 0 {
		response.FailWithMessage("参数错误！", c)
		return
	}

	info := catService.GetCatInfoById(id)
	if info.Id > 0 {
		if err := catService.HideCat(id); err != nil {
			response.FailWithMessage(err.Error(), c)
			return
		}
	} else {
		response.FailWithMessage("找不到该栏目", c)
		return
	}

	response.Ok(c)
}

// GetParentCat 获取父级栏目信息
func (cat *CatApi) GetParentCat(c *gin.Context) {
	catidStr := c.Query("catid")
	catid, _ := strconv.Atoi(catidStr)
	if catid == 0 {
		response.FailWithMessage("参数错误！", c)
		return
	}

	parents := catService.GetParentCat(catid)
	response.OkWithData(parents, c)
}

// GetCatList 获取列表
func (cat *CatApi) GetCatList(c *gin.Context) {
	pid := c.Query("pid")
	pidInt, _ := strconv.Atoi(pid)

	list, err := catService.GetCatListByPid(pidInt)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(list, c)
}

// GetCatTree 获取栏目树 用于展示树列表
func (cat *CatApi) GetCatTree(c *gin.Context) {
	pro := c.Query("pro")
	tree, err := catService.GetCatTree(pro)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(tree, c)
}

// SaveCat 添加栏目
func (cat *CatApi) SaveCat(c *gin.Context) {
	var catParam system.Cat
	c.ShouldBindJSON(&catParam)

	err := catService.SaveCat(catParam)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("添加成功", c)
}

// GetCatExist 检测栏目是否存在
func (cat *CatApi) GetCatExist(c *gin.Context) {
	idstr := c.Query("id")
	name := c.Query("name")
	id, _ := strconv.Atoi(idstr)

	exist, err := catService.GetCatExist(id, name)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithData(exist, c)
}

func (cat *CatApi) DeleteCat(c *gin.Context) {
	idstr := c.Query("id")
	id, _ := strconv.Atoi(idstr)

	if id == 0 {
		response.FailWithMessage("参数错误", c)
		return
	}

	list, err := catService.GetCatListByPid(id)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if len(list) > 0 {
		response.FailWithMessage("请先删除子栏目", c)
		return
	}
	err = catService.DeleteCat(id)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功", c)
}

// GetCatTree 获取栏目树 用于展示树列表
func (cat *CatApi) GetCatTreeLevel(c *gin.Context) {

	condition := map[string]interface{}{
		"pid":     0,
		"display": 1,
	}
	tree, err := catService.GetCatTreeNew(condition)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	// 创建"全部"项并添加到列表开头
	allItem := system.Cat{
		Id:   0,
		Name: "全部",
	}

	// 将"全部"项和原有树结构合并
	result := []system.Cat{allItem}
	result = append(result, tree...)
	data := map[string]interface{}{
		"list": result,
	}
	response.OkWithData(data, c)
}
