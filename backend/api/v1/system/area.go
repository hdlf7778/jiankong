package system

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"www.offcn.com/caiji/model/common/response"
	"www.offcn.com/caiji/model/system"
)

type AreaApi struct{}

type AreaTree struct {
	Name     string     `json:"name"`
	Areaid   int        `json:"areaid"`
	Children []AreaTree `json:"children"`
}

// EditArea 修改一个地区
func (a *AreaApi) EditArea(c *gin.Context) {
	var area system.Area
	err := c.ShouldBindJSON(&area)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = AreaService.EditArea(&area)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功!", c)
}

// DelArea 删除一个地区
func (a *AreaApi) DelArea(c *gin.Context) {
	id := c.Query("areaid")
	areaid, _ := strconv.Atoi(id)
	if areaid == 0 {
		response.FailWithMessage("参数错误!", c)
		return
	}

	err := AreaService.DelArea(areaid)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("删除成功!", c)
}

// AddArea 增加一个地区
func (a *AreaApi) AddArea(c *gin.Context) {
	var area system.Area
	err := c.ShouldBindJSON(&area)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	err = AreaService.AddArea(&area)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	response.OkWithMessage("操作成功!", c)
}

// GetAll 获取格式化的地区树
func (a *AreaApi) GetAll(c *gin.Context) {
	areas, err := AreaService.GetAll()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}

	tree := a.listToTree(areas, 0)
	response.OkWithData(tree, c)
}

// GetProvince 获取省份列表
func (a *AreaApi) GetProvince(c *gin.Context) {
	areas := AreaService.GetProvinceList()
	response.OkWithData(areas, c)
}

// GetCity 获取省份对应城市列表
func (a *AreaApi) GetCity(c *gin.Context) {
	pid := c.Query("areaid")
	pidInt, _ := strconv.Atoi(pid)

	areas := AreaService.GetCityListByPid(pidInt)
	response.OkWithData(areas, c)
}

// listToTree 生成地区树
func (a *AreaApi) listToTree(areas []system.Area, pid int) []AreaTree {
	tree := make([]AreaTree, 0)
	for _, area := range areas {
		if area.Parentid == pid {
			t := AreaTree{
				Name:   area.Name,
				Areaid: area.Areaid,
			}
			t.Children = a.listToTree(areas, area.Areaid)
			tree = append(tree, t)
		}
	}
	return tree
}
