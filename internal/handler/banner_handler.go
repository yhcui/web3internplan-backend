package handler

import (
	"net/http"
	"strconv"

	"github.com/example/gin-gorm-app/internal/database"
	"github.com/example/gin-gorm-app/internal/model"

	"github.com/gin-gonic/gin"
)

// BannerListResponse 分页列表响应
type BannerListResponse struct {
	List    []model.Banner `json:"list"`
	Total   int64          `json:"total"`
	Page    int            `json:"page"`
	PageSize int           `json:"page_size"`
}

// GetBanners 获取 banners 列表（分页）
// @Summary 获取 banners 列表
// @Description 分页获取 banners 列表，支持按 status 和 tag 筛选
// @Tags banners
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(10)
// @Param status query string false "状态：active/draft"
// @Param tag query string false "标签分类"
// @Success 200 {object} BannerListResponse
// @Router /api/v1/banners [get]
func GetBanners(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 限制 page_size 范围
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 构建查询
	query := database.GetDB().Model(&model.Banner{})

	// 按状态筛选
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// 按标签筛选
	if tag := c.Query("tag"); tag != "" {
		query = query.Where("tag = ?", tag)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取列表（按创建时间倒序）
	var list []model.Banner
	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, BannerListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

// GetBanner 获取单个 banner
// @Summary 获取单个 banner
// @Description 根据 ID 获取 banner 详情
// @Tags banners
// @Accept json
// @Produce json
// @Param id path int true "Banner ID"
// @Success 200 {object} model.Banner
// @Failure 404 {object} map[string]string
// @Router /api/v1/banners/{id} [get]
func GetBanner(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var banner model.Banner
	if err := database.GetDB().First(&banner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "banner 不存在"})
		return
	}

	c.JSON(http.StatusOK, banner)
}

// CreateBanner 创建 banner
// @Summary 创建 banner
// @Description 创建新的 banner
// @Tags banners
// @Accept json
// @Produce json
// @Param banner body model.Banner true "Banner 信息"
// @Success 201 {object} model.Banner
// @Failure 400 {object} map[string]string
// @Router /api/v1/banners [post]
func CreateBanner(c *gin.Context) {
	var banner model.Banner
	if err := c.ShouldBindJSON(&banner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认状态
	if banner.Status == "" {
		banner.Status = "active"
	}

	if err := database.GetDB().Create(&banner).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, banner)
}

// UpdateBanner 更新 banner
// @Summary 更新 banner
// @Description 更新指定的 banner
// @Tags banners
// @Accept json
// @Produce json
// @Param id path int true "Banner ID"
// @Param banner body model.Banner true "Banner 信息"
// @Success 200 {object} model.Banner
// @Failure 404 {object} map[string]string
// @Router /api/v1/banners/{id} [put]
func UpdateBanner(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var banner model.Banner
	if err := database.GetDB().First(&banner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "banner 不存在"})
		return
	}

	if err := c.ShouldBindJSON(&banner); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	banner.ID = uint(id)
	if err := database.GetDB().Save(&banner).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, banner)
}

// DeleteBanner 删除 banner
// @Summary 删除 banner
// @Description 删除指定的 banner
// @Tags banners
// @Accept json
// @Produce json
// @Param id path int true "Banner ID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /api/v1/banners/{id} [delete]
func DeleteBanner(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return
	}

	var banner model.Banner
	if err := database.GetDB().First(&banner, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "banner 不存在"})
		return
	}

	if err := database.GetDB().Delete(&banner).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
