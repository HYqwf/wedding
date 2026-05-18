package wechat

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	code2SessionURL = "https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code"
	accessTokenURL  = "https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s"
	getPhoneURL     = "https://api.weixin.qq.com/wxa/business/getuserphonenumber?access_token=%s"
)

// Code2SessionResponse code2session 返回
type Code2SessionResponse struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// AccessTokenResponse access_token 返回
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

// PhoneNumberResponse 手机号返回
type PhoneNumberResponse struct {
	ErrCode   int    `json:"errcode"`
	ErrMsg    string `json:"errmsg"`
	PhoneNumber string `json:"phone_number"`
}

// Client 微信 API 客户端
type Client struct {
	AppID     string
	AppSecret string
	hc        *http.Client
}

// NewClient 创建微信客户端
func NewClient(appID, appSecret string) *Client {
	return &Client{
		AppID:     appID,
		AppSecret: appSecret,
		hc: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Code2Session 微信登录凭证校验
func (c *Client) Code2Session(ctx context.Context, code string) (*Code2SessionResponse, error) {
	url := fmt.Sprintf(code2SessionURL, c.AppID, c.AppSecret, code)

	resp, err := c.hc.Get(url)
	if err != nil {
		return nil, fmt.Errorf("请求微信API失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result Code2SessionResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信API错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}

// GetAccessToken 获取接口调用凭证
func (c *Client) GetAccessToken(ctx context.Context) (string, error) {
	url := fmt.Sprintf(accessTokenURL, c.AppID, c.AppSecret)

	resp, err := c.hc.Get(url)
	if err != nil {
		return "", fmt.Errorf("请求微信API失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}

	var result AccessTokenResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return "", fmt.Errorf("微信API错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return result.AccessToken, nil
}

// GetPhoneNumber 获取手机号 (通过 code 换取)
func (c *Client) GetPhoneNumber(ctx context.Context, code string) (*PhoneNumberResponse, error) {
	token, err := c.GetAccessToken(ctx)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf(getPhoneURL, token)
	reqBody := `{"code":"` + code + `"}`

	resp, err := http.Post(url, "application/json", strings.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("请求微信API失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var result PhoneNumberResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if result.ErrCode != 0 {
		return nil, fmt.Errorf("微信API错误: [%d] %s", result.ErrCode, result.ErrMsg)
	}

	return &result, nil
}
