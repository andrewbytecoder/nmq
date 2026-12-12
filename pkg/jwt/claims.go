package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

// TokenSourceNCP 标识令牌由 NCP 自身签发
const TokenSourceNCP = "ncp"

// BaseClaims 定义了基础的JWT声明信息
type BaseClaims struct {
	ID  uint   `json:"id"` // 用户ID
	Sub string `json:"-"`  // 用户名，序列化为标准JWT subject声明
	// Source 标识令牌由谁签发，NCP 自身签发的令牌为 "ncp"；
	// 由对端系统自行签发并透传给 NCP 的令牌为空
	Source string `json:"src,omitempty"`
}

// IsNCPIssued 判断该令牌是否由 NCP 自身签发
func (c CustomClaims) IsNCPIssued() bool {
	return c.BaseClaims.Source == TokenSourceNCP
}

// CustomClaims 自定义JWT声明结构体，扩展了基础声明并包含标准JWT声明
// 用于在JWT token中存储用户信息和令牌相关元数据
type CustomClaims struct {
	BaseClaims                  // 嵌入基础声明信息
	BufferTime           int64  // 缓冲时间，用于令牌刷新机制，单位秒
	SessionID            string `json:"session_id,omitempty"` // NCP界面登录会话标识；对端自行签发的令牌不设置
	jwt.RegisteredClaims        // 嵌入标准JWT声明，如过期时间、签发者等
}
