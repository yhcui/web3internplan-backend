package model

import "time"

// Banner 横幅模型
type Banner struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Tag        string    `gorm:"type:varchar(100);not null" json:"tag"`                     // 横幅分类/标签
	MainTitle  string    `gorm:"type:varchar(255);not null" json:"main_title"`              // 主标题
	SubTitle   string    `gorm:"type:varchar(255)" json:"sub_title"`                        // 副标题
	ButtonText string    `gorm:"type:varchar(50)" json:"button_text"`                       // 按钮文字
	BannerImage string   `gorm:"type:varchar(500);not null" json:"banner_image"`            // 图片 URL 或路径
	Status     string    `gorm:"type:enum('active','draft');default:'active';not null" json:"status"` // 状态
	CreatedAt  time.Time `gorm:"autoCreateTime;readOnly" json:"created_at"`  // 创建时间（只读）
	UpdatedAt  time.Time `gorm:"autoUpdateTime;readOnly" json:"updated_at"`  // 最后更新时间（只读）
}

// TableName 指定表名
func (Banner) TableName() string {
	return "banners"
}
