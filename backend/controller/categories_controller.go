package controller

import (
	"lost-and-found/global"
	"lost-and-found/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChildrenCategories struct {
	Id       uint   `json:"id"`
	Name     string `json:"name"`
	ParentID uint   `json:"parent_id"`
	Icon     string `json:"icon"`
}

type RespCategories struct {
	Id       uint                 `json:"id"`
	Name     string               `json:"name"`
	Icon     string               `json:"icon"`
	Children []ChildrenCategories `json:"children"`
}

// GetCategories 获取所有分类列表
// @Summary      获取所有分类列表
// @Description  返回所有物品分类（一级+二级树形结构）
// @Tags         分类
// @Accept       json
// @Produce      json
// @Success      200  {array}   object
// @Router       /categories/ [get]
func GetCategories(context *gin.Context) {
	var categories []models.Categories

	// 按 sort_order 排序，一级在前
	if err := global.Db.Order("sort_order ASC").Find(&categories).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 第一次遍历：分离一级和二级
	var parents []RespCategories
	childrenMap := make(map[uint][]ChildrenCategories)

	for _, c := range categories {
		if c.ParentID == 0 {
			// 一级分类
			parents = append(parents, RespCategories{
				Id:   c.ID,
				Name: c.Name,
				Icon: c.Icon,
			})
		} else {
			// 二级分类，按父 ID 分组
			childrenMap[c.ParentID] = append(childrenMap[c.ParentID], ChildrenCategories{
				Id:       c.ID,
				Name:     c.Name,
				ParentID: c.ParentID,
				Icon:     c.Icon,
			})
		}
	}

	// 第二次遍历：把二级挂到对应的一级下
	for i := range parents {
		if children, ok := childrenMap[parents[i].Id]; ok {
			parents[i].Children = children
		} else {
			parents[i].Children = []ChildrenCategories{} // 空数组，不是 null
		}
	}

	context.JSON(http.StatusOK, gin.H{
		"code": http.StatusOK,
		"data": parents,
	})
}

// GetCategoriesInfoByID  根据ID获取分类详情
// @Summary      根据ID获取分类详情
// @Description  获取指定分类的详细信息
// @Tags         分类
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "分类ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /categories/{id} [get]
func GetCategoriesInfoByID(context *gin.Context) {

}
