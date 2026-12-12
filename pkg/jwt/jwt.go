package jwt

import (
	"errors"
	"sync"
	"time"

	"github.com/andrewbytecoder/nmq/interfaces"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/sync/singleflight"
)

// JWT 结构体用于处理JWT相关的操作
type JWT struct {
	SigningKey []byte // 签名密钥，用于签名和验证JWT
}

// 定义JWT相关的错误类型
var (
	TokenValid            = errors.New("token is invalid")           // token无效
	TokenExpired          = errors.New("token is expired")           // token已过期
	TokenNotValidYet      = errors.New("token not active yet")       // token尚未生效
	TokenMalformed        = errors.New("that's not even a token")    // token格式不正确
	TokenInvalid          = errors.New("couldn't handle this token") // 无法处理的token
	TokenSignatureInvalid = errors.New("signature is invalid")       // 签名无效
)

// NewJWT 创建一个新的JWT实例 k3hF9sLmN8vQxZpR2tYwA4bC6dE7fG1jK0lM5nO3iU9yV
func NewJWT(signingKey string) *JWT {
	return &JWT{
		[]byte(signingKey), // 使用默认签名密钥
	}
}

// defaultJwt 是全局默认的 JWT 实例，用于提供单例访问
var (
	defaultJwt *JWT
	once       sync.Once // once 确保 defaultJwt 只被初始化一次
)

// DefaultJWT 返回全局默认的 JWT 实例
// 使用 sync.Once 确保在并发环境下只创建一次实例
// 默认使用硬编码的签名密钥 "k3hF9sLmN8vQxZpR2tYwA4bC6dE7fG1jK0lM5nO3iU9yV"
func DefaultJWT() *JWT {
	once.Do(func() {
		defaultJwt = NewJWT("k3hF9sLmN8vQxZpR2tYwA4bC6dE7fG1jK0lM5nO3iU9yV")
	})
	return defaultJwt
}

// CreateClaims 根据基础声明创建自定义声明
func (j *JWT) CreateClaims(baseClaims BaseClaims) (CustomClaims, error) {
	if baseClaims.Source == "" {
		baseClaims.Source = TokenSourceNCP // 默认标记为NCP签发
	}
	claims := CustomClaims{
		BaseClaims: baseClaims,
		BufferTime: int64(1 * 60 * 60 * 24), // 缓冲时间为1天，用于token刷新机制
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{"ncp"},                                    // 受众为ncp
			NotBefore: jwt.NewNumericDate(time.Now().Add(-1000)),                  // 签名生效时间（稍微提前一点避免时钟偏差）
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(1 * time.Hour * 24 * 7)), // 过期时间设置为7天
			Issuer:    interfaces.DpProxyComponentName,                            // 签发者
			Subject:   baseClaims.Sub,
		},
	}
	return claims, nil
}

// CreateToken 根据声明创建JWT token字符串
func (j *JWT) CreateToken(claims CustomClaims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) // 使用HS256算法创建token
	return token.SignedString(j.SigningKey)                    // 使用签名密钥签名token
}

func (j *JWT) CreateTokenByOldToken(oldToken string, claims CustomClaims, g *singleflight.Group) (string, error) {
	if g != nil {
		v, err, _ := g.Do("JWT:"+oldToken, func() (interface{}, error) {
			return j.CreateToken(claims)
		})
		return v.(string), err
	}
	// 如果不指定 singleflight不能保证归并回源并发问题，并发情况下可能界面拿到的token是有问题的
	return j.CreateToken(claims)
}

// ParseToken 解析并验证token字符串
func (j *JWT) ParseToken(tokenString string) (*CustomClaims, error) {
	// 解析token并验证签名
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return j.SigningKey, nil // 返回签名密钥用于验证
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())

	// 处理解析过程中的各种错误
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, TokenExpired
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, TokenMalformed
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, TokenSignatureInvalid
		case errors.Is(err, jwt.ErrTokenNotValidYet):
			return nil, TokenNotValidYet
		default:
			return nil, TokenInvalid
		}
	}

	// 验证token有效性并返回声明信息
	if token != nil {
		if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
			return claims, nil
		}
	}
	return nil, TokenValid
}
