package controller

import (
	"lost-and-found/global"
	"lost-and-found/models"
	"lost-and-found/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
}

// UserRegister 注册
// @Summary      用户注册
// @Description  创建新用户账号
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        user  body      RegisterRequest  true  "用户注册信息"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      422   {object}  map[string]interface{}
// @Failure      500   {object}  map[string]interface{}
// @Router       /users/register [post]
func UserRegister(context *gin.Context) {
	var req RegisterRequest

	if err := context.ShouldBind(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 判断数据库是否已经存在这个存在
	var count int64
	if err := global.Db.Model(&models.User{}).Where("username = ?", req.Username).Count(&count).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if count > 0 {
		context.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "该用户已存在！",
		})
		return
	}

	if err := global.Db.AutoMigrate(&req); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	user := models.User{
		Username:     req.Username,
		PasswordHash: utils.PasswordHash(req.Password),
		Nickname:     req.Nickname,
		Phone:        req.Phone,
		Email:        req.Email,
	}

	if err := global.Db.Create(&user).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 注册成功，生成 Token
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Token 生成失败"})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "注册成功",
		"data": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"token":    token,
		},
	})
}

// UserLogin 用户登录
// @Summary      用户登录
// @Description  使用用户名和密码登录，返回 JWT Token
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        credentials  body      object  true  "登录凭证 {username, password}"
// @Success      200          {object}  map[string]interface{}
// @Failure      401          {object}  map[string]interface{}
// @Router       /users/login [post]
func UserLogin(context *gin.Context) {
	var req RegisterRequest

	if err := context.ShouldBind(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 判断数据库是否有该账户，密码是否正确
	if req.Username == "" || req.Password == "" {
		context.JSON(http.StatusUnprocessableEntity, gin.H{
			"error": "账号或者密码不能空！",
		})
		return
	}
	var user models.User
	if err := global.Db.Where(&models.User{Username: req.Username}).First(&user).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "账号未注册！"})
		return
	}
	if err := utils.CheckPassword(user.PasswordHash, req.Password); err != nil {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "密码错误，请重试……"})
		return
	}
	token, err := utils.GenerateToken(user.ID, user.Username)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "登录成功",
		"data": gin.H{
			"access_token": token,
			"expires_in":   86400,
			"user":         gin.H{"id": user.ID, "username": user.Username, "role": user.Role},
		},
	})

}

// GetUserInfo 获取当前用户信息
// @Summary      获取当前用户信息
// @Description  获取当前登录用户的详细信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Success      200  {object}  models.User
// @Failure      401  {object}  map[string]interface{}
// @Router       /users/me [get]
func GetUserInfo(context *gin.Context) {

}

// UpdateUserInfo 修改当前用户信息
// @Summary      修改当前用户信息
// @Description  修改当前登录用户的昵称、手机号、邮箱等信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Security     ApiKeyAuth
// @Param        body  body      object  true  "用户信息 (nickname, phone, email 等)"
// @Success      200   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]interface{}
// @Failure      401   {object}  map[string]interface{}
// @Router       /users/me [put]
func UpdateUserInfo(context *gin.Context) {

}

// GetUserPublishInfo 获取用户公开信息
// @Summary      获取用户公开信息
// @Description  根据用户 ID 获取用户的公开信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "用户ID"
// @Success      200  {object}  models.User
// @Failure      404  {object}  map[string]interface{}
// @Router       /users/{id} [get]
func GetUserPublishInfo(context *gin.Context) {

}

// GetUserPublishItems 获取用户发布物品
// @Summary      获取用户发布的物品列表
// @Description  根据用户 ID 获取该用户发布的失物/招领物品
// @Tags         用户
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "用户ID"
// @Success      200  {array}   object
// @Failure      404  {object}  map[string]interface{}
// @Router       /users/{id}/items [get]
func GetUserPublishItems(context *gin.Context) {

}
