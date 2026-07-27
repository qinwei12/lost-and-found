package controller

import "github.com/gin-gonic/gin"

// LostCollection 失物收藏
// @Summary      收藏物品
// @Description  收藏指定的失物/招领物品
// @Tags         收藏
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object  true  "收藏信息 {item_id: int}"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      401   {object}  map[string]interface{}
// @Router       /favorites/ [post]
func LostCollection(context *gin.Context) {

}

// DeleteLostCollection 取消收藏
// @Summary      取消收藏
// @Description  取消对指定物品的收藏
// @Tags         收藏
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        item_id  path      int  true  "物品ID"
// @Success      200      {object}  map[string]interface{}
// @Failure      404      {object}  map[string]interface{}
// @Router       /favorites/{item_id} [delete]
func DeleteLostCollection(context *gin.Context) {

}

// GetMyCollectionLists 获取我的收藏列表
// @Summary      获取我的收藏列表
// @Description  获取当前用户收藏的所有物品
// @Tags         收藏
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   object
// @Failure      401  {object}  map[string]interface{}
// @Router       /favorites/ [get]
func GetMyCollectionLists(context *gin.Context) {

}