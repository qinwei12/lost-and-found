package controller

import "github.com/gin-gonic/gin"

// InitiateClaim 发起认领
// @Summary      发起认领
// @Description  用户对失物发起认领申请
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        claim  body      object  true  "认领信息 (item_id, proof 等)"
// @Success      201    {object}  map[string]interface{}
// @Failure      400    {object}  map[string]interface{}
// @Failure      401    {object}  map[string]interface{}
// @Router       /claims/ [post]
func InitiateClaim(context *gin.Context) {

}

// ApproveClaim 认领通过
// @Summary      通过认领
// @Description  管理员/物主通过认领申请
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "认领ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /claims/{id}/approve [put]
func ApproveClaim(context *gin.Context) {

}

// RejectClaim 拒绝认领
// @Summary      拒绝认领
// @Description  管理员/物主拒绝认领申请
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "认领ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /claims/{id}/reject [put]
func RejectClaim(context *gin.Context) {

}

// CompleteClaim 确认认领
// @Summary      完成认领
// @Description  确认认领完成，物品正式归还
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        id   path      int  true  "认领ID"
// @Success      200  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]interface{}
// @Router       /claims/{id}/complete [put]
func CompleteClaim(context *gin.Context) {

}

// GetMyClaimLists 获取我申请的认领列表
// @Summary      我申请的认领列表
// @Description  获取当前用户发起的所有认领申请
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   object
// @Failure      401  {object}  map[string]interface{}
// @Router       /claims/my-claims [get]
func GetMyClaimLists(context *gin.Context) {

}

// GetMyReceivedClaimLists 我收到的认领列表
// @Summary      我收到的认领列表
// @Description  获取其他用户对我发布的物品发起的认领申请列表
// @Tags         认领
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {array}   object
// @Failure      401  {object}  map[string]interface{}
// @Router       /claims/my-received [get]
func GetMyReceivedClaimLists(context *gin.Context) {

}
