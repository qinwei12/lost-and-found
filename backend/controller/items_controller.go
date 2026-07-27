package controller

import "github.com/gin-gonic/gin"

// GetAllItems 获取失物列表
// @Summary      获取失物列表
// @Description  分页查询所有已发布的失物/招领物品，支持按分类、关键词筛选
// @Tags         失物
// @Accept       json
// @Produce      json
// @Param        page       query     int     false  "页码"        default(1)
// @Param        page_size  query     int     false  "每页条数"    default(10)
// @Param        keyword    query     string  false  "搜索关键词"
// @Param        category   query     int     false  "分类ID"
// @Success      200        {object}  map[string]interface{}
// @Router       /items/ [get]
func GetAllItems(context *gin.Context) {

}

// GetItemsByID 获取失物详情
// @Summary      获取失物详情
// @Description  根据物品 ID 获取物品详细信息
// @Tags         失物
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "物品ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /items/{id} [get]
func GetItemsByID(context *gin.Context) {

}

// CreateItems 发布失物
// @Summary      发布失物
// @Description  发布新的失物/招领物品
// @Tags         失物
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        item  body      object  true  "物品信息 (title, description, category_id, location 等)"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      401   {object}  map[string]interface{}
// @Router       /items/ [post]
func CreateItems(context *gin.Context) {

	/**
		Request:
	{
	    "category_id": 7,
	    "title": "黑色钱包",
	    "description": "在食堂二楼丢失，内有身份证、银行卡",
	    "item_type": "lost",
	    "address": "XX大学第二食堂",
	    "contact_info": "13800138000",
	    "contact_person": "张三",
	    "lost_time": "2026-07-25T12:00:00+08:00",
	    "latitude": 30.123456,
	    "longitude": 120.123456,
	    "image_urls": ["https://img.example.com/1.jpg", "https://img.example.com/2.jpg"]
	}


	Response:
	{
	    "code": 0,
	    "message": "发布成功",
	    "data": { "id": 1 }
	}
	*/

}

// UpdateItemsByID 更新商品详情
// @Summary      更新物品信息
// @Description  根据物品 ID 更新物品的信息（仅发布者可操作）
// @Tags         失物
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id    path      int     true  "物品ID"
// @Param        item  body      object  true  "要更新的字段"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      403   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]interface{}
// @Router       /items/{id} [put]
func UpdateItemsByID(context *gin.Context) {

}

// DeleteItemsByID 删除发布物品
// @Summary      删除物品
// @Description  根据物品 ID 删除发布的物品（仅发布者可操作）
// @Tags         失物
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "物品ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /items/{id} [delete]
func DeleteItemsByID(context *gin.Context) {

}

// UpdateItemsStatusByID 更新当前物品状态
// @Summary      更新物品状态
// @Description  更新物品的状态（如：寻找中 → 已找到）
// @Tags         失物
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id      path      int     true  "物品ID"
// @Param        status  body      object  true  "状态信息 {status: string}"
// @Success      200     {object}  map[string]interface{}
// @Failure      400     {object}  map[string]interface{}
// @Failure      403     {object}  map[string]interface{}
// @Router       /items/{id}/status [put]
func UpdateItemsStatusByID(context *gin.Context) {

}
