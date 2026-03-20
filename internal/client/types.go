package client

// LoginResponse 外部认证服务响应
type LoginResponse struct {
	Code int        `json:"code"`
	Data LoginData  `json:"data"`
	Msg  string     `json:"msg"`
}

// LoginData 登录响应数据
type LoginData struct {
	ID          string        `json:"id"`
	Address     string        `json:"address"`
	Avatar      string        `json:"avatar"`
	Name        string        `json:"name"`
	Intro       string        `json:"intro"`
	Email       EmailEntity   `json:"email"`
	CreateDate  string        `json:"createDate"`
	UpdateDate  string        `json:"updateDate"`
	AccessToken string        `json:"accessToken"`
	RefreshToken string       `json:"refreshToken"`
}

// EmailEntity 邮箱实体
type EmailEntity struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	Verified bool   `json:"verified"`
}
