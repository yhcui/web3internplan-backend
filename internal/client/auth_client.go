package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/example/gin-gorm-app/internal/model"
)

// AuthClient 认证服务客户端
type AuthClient struct {
	apiURL  string
	timeout time.Duration
	client  *http.Client
}

// NewAuthClient 创建认证客户端
func NewAuthClient(apiURL string, timeout time.Duration) *AuthClient {
	return &AuthClient{
		apiURL: apiURL,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Login 调用外部认证服务进行登录
func (c *AuthClient) Login(req *model.LoginRequest) (*LoginResponse, error) {
	// 构建请求体
	requestBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败：%w", err)
	}

	// 创建 HTTP 请求
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.apiURL, bytes.NewReader(requestBody))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败：%w", err)
	}

	// 设置请求头
	httpReq.Header.Set("Content-Type", "application/json")

	// 发送请求
	resp, err := c.client.Do(httpReq)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("请求超时")
		}
		return nil, fmt.Errorf("请求失败：%w", err)
	}
	defer resp.Body.Close()

	// 解析响应
	var loginResp LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		return nil, fmt.Errorf("解析响应失败：%w", err)
	}

	return &loginResp, nil
}
