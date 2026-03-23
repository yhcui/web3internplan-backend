package handler

import (
	"net/http"
	"strconv"

	"github.com/example/gin-gorm-app/internal/database"
	"github.com/example/gin-gorm-app/internal/middleware"
	"github.com/example/gin-gorm-app/internal/model"

	"github.com/gin-gonic/gin"
)

// GetItems 获取所有物品
// @Summary 获取所有物品
// @Description 获取物品列表（需要认证）
// @Tags items
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} model.Item
// @Router /api/v1/items [get]
func GetItems(c *gin.Context) {
	var items []model.Item
	if err := database.GetDB().Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// GetItem 获取单个物品
// @Summary 获取单个物品
// @Description 根据 ID 获取物品详情（需要认证）
// @Tags items
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "物品 ID"
// @Success 200 {object} model.Item
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/items/{id} [get]
func GetItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var item model.Item
	if err := database.GetDB().First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "物品不存在"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// CreateItem 创建物品
// @Summary 创建物品
// @Description 创建新的物品（需要认证）
// @Tags items
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param item body model.Item true "物品信息"
// @Success 201 {object} model.Item
// @Router /api/v1/items [post]
func CreateItem(c *gin.Context) {
	var item model.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文中获取用户 ID（由认证中间件设置）
	// 示例：item.UserID = userID
	userID, _ := middleware.GetUserID(c)
	_ = userID // 暂时不使用，避免未使用变量警告

	if err := database.GetDB().Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

// UpdateItem 更新物品
// @Summary 更新物品
// @Description 更新指定的物品（需要认证）
// @Tags items
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "物品 ID"
// @Param item body model.Item true "物品信息"
// @Success 200 {object} model.Item
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/items/{id} [put]
func UpdateItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var item model.Item
	if err := database.GetDB().First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "物品不存在"})
		return
	}

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item.ID = uint(id)
	if err := database.GetDB().Save(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

// DeleteItem 删除物品
// @Summary 删除物品
// @Description 删除指定的物品（需要认证）
// @Tags items
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "物品 ID"
// @Success 204
// @Failure 404 {object} map[string]interface{}
// @Router /api/v1/items/{id} [delete]
func DeleteItem(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var item model.Item
	if err := database.GetDB().First(&item, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "物品不存在"})
		return
	}

	if err := database.GetDB().Delete(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
