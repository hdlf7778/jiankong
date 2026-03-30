package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
)

type CatService struct {
}

// HideCat 弃用栏目
func (c *CatService) HideCat(id int) error {
	if err := global.GVA_DB.Model(&system.Cat{}).Where("id = ?", id).Update("display", "0").Error; err != nil {
		return err
	}
	return nil
}

// GetCatInfoById 根据ID获取栏目信息
func (c *CatService) GetCatInfoById(id int) system.Cat {
	var catInfo system.Cat
	global.GVA_DB.Where("id = ?", id).First(&catInfo)
	return catInfo
}

// GetParentCat 根据栏目ID获取对应父级栏目信息
func (c *CatService) GetParentCat(id int) (parents []system.Cat) {
	var catInfo system.Cat
	global.GVA_DB.Model(&system.Cat{}).Where("id = ?", id).First(&catInfo)
	pid := catInfo.Pid
	parents = append([]system.Cat{catInfo}, parents...)
	for pid > 0 {
		var tmp system.Cat
		global.GVA_DB.Model(&system.Cat{}).Where("id = ?", pid).First(&tmp)
		if tmp.Id > 0 {
			parents = append([]system.Cat{tmp}, parents...)
		}
		pid = tmp.Pid
	}
	return
}

// GetCatListByPid 获取栏目列表
func (c *CatService) GetCatListByPid(pid int) (list []system.Cat, err error) {
	db := global.GVA_DB.Model(&system.Cat{})
	err = db.Where("pid = ?", pid).Where("display = 1").Find(&list).Error
	return list, err
}

func (c *CatService) getCatTreeMap(pro string) (catTree map[int][]system.CatTree, err error) {
	var CatList []system.Cat
	catTree = make(map[int][]system.CatTree)
	db := global.GVA_DB.Model(&system.Cat{})
	if pro == "1" {
		db.Where("pro = ?", pro)
	}
	err = db.Where("display = 1").Find(&CatList).Error
	if err != nil {
		return
	}

	for _, v := range CatList {
		catTree[v.Pid] = append(catTree[v.Pid], system.CatTree{v, []system.CatTree{}})
	}
	return
}

func (c *CatService) GetCatTree(pro string) (cats []system.CatTree, err error) {
	treeMap, err := c.getCatTreeMap(pro)
	if err != nil {
		return
	}

	cats = treeMap[0]
	for i := 0; i < len(cats); i++ {
		c.getChildrenList(&cats[i], treeMap)
	}

	return
}

func (c *CatService) getChildrenList(cats *system.CatTree, treeMap map[int][]system.CatTree) {
	cats.Children = treeMap[cats.Id]
	for i := 0; i < len(cats.Children); i++ {
		c.getChildrenList(&cats.Children[i], treeMap)
	}
}

// SaveCat 保存栏目信息
func (c *CatService) SaveCat(cat system.Cat) error {
	if cat.Pro != "1" && cat.Pro != "0" {
		cat.Pro = "0" // 设置默认值
	}
	db := global.GVA_DB.Model(&system.Cat{})
	err := db.Where("id = ?", cat.Id).Save(&cat).Error
	return err
}

func (c *CatService) GetCatExist(id int, name string) (bool, error) {
	db := global.GVA_DB.Model(&system.Cat{})
	db.Where("name = ?", name)
	if id > 0 {
		db.Where("id = ?", id)
	}
	var cat system.Cat
	err := db.Find(&cat).Error
	if err != nil {
		return false, err
	}

	if id > 0 && cat.Id > 0 && cat.Id != id || id == 0 && cat.Id > 0 {
		return false, nil
	}
	return true, nil
}

// DeleteCat 删除栏目
func (c *CatService) DeleteCat(id int) error {
	db := global.GVA_DB.Model(&system.Cat{})
	err := db.Where("id = ?", id).Delete(&system.Cat{}).Error
	return err
}

func (c *CatService) GetCatTreeNew(condition map[string]interface{}) (cats []system.Cat, err error) {
	db := global.GVA_DB.Model(&system.Cat{})
	err = db.Where(condition).Find(&cats).Error
	if err != nil {
		return
	}
	return

}

func (c *CatService) GetCatTreeMapPublic(pro string) (map[int][]system.CatTree, error) {
	return c.getCatTreeMap(pro)
}
