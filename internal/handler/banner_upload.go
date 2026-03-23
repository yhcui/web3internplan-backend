package handler

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// 上传配置
const (
	UploadMaxSize   = 5 << 20 // 5MB
	UploadDir       = "./uploads/banners"
	UploadURLPrefix = "/uploads/banners"
)

// 允许的文件扩展名
var allowedExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

// UploadBannerImageResponse 上传响应
type UploadBannerImageResponse struct {
	URL      string `json:"url"`       // 图片访问 URL
	Filename string `json:"filename"`  // 保存的文件名
	Size     int64  `json:"size"`      // 文件大小
}

// UploadBannerImage 上传 banner 图片
// @Summary 上传 banner 图片
// @Description 上传 banner 图片到本地存储
// @Tags banners
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "图片文件"
// @Success 200 {object} UploadBannerImageResponse
// @Failure 400 {object} map[string]string
// @Router /api/v1/banners/upload [post]
func UploadBannerImage(c *gin.Context) {
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未找到上传文件"})
		return
	}

	// 检查文件大小
	if file.Size > UploadMaxSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件大小超过限制 (5MB)"})
		return
	}

	// 检查文件扩展名
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的文件格式，仅支持 jpg/jpeg/png/gif/webp"})
		return
	}

	// 生成唯一文件名
	filename := generateFilename(ext)
	filePath := filepath.Join(UploadDir, filename)

	// 确保上传目录存在
	if err := os.MkdirAll(UploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建目录失败：" + err.Error()})
		return
	}

	// 保存文件
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存文件失败：" + err.Error()})
		return
	}

	// 返回访问 URL
	url := fmt.Sprintf("%s/%s", UploadURLPrefix, filename)

	c.JSON(http.StatusOK, UploadBannerImageResponse{
		URL:      url,
		Filename: filename,
		Size:     file.Size,
	})
}

// generateFilename 生成唯一文件名
func generateFilename(ext string) string {
	timestamp := time.Now().Unix()
	random := rand.Intn(10000)
	return fmt.Sprintf("banner_%d_%d%s", timestamp, random, ext)
}
