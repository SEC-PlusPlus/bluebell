package jwt

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/spf13/viper"
)

const TokenExpireDuration = time.Hour*2

var mySercet =[]byte("夏天夏天悄悄过去")


// MyClaims 自定义声明结构体并内嵌jwt.StandardClaims
// jwt包自带的jwt.StandardClaims只包含了官方字段
// 我们这里需要额外记录一个username字段，所以要自定义结构体
// 如果想要保存更多信息，都可以添加到这个结构体中
type MyClaims struct{
	UserID int64 `json:"user_id"`
	Username string `json:"username"`
	jwt.StandardClaims
}

//生成jwt
// GenToken 生成JWT Token
// 流程：构建自定义Claims(含userID+username) → 选择签名算法 → 用密钥签名生成Token字符串
func GenToken(userID int64, username string) (string, error) {
	// 1. 组装Claims：官方字段(过期时间/签发人) + 自定义字段(userID/username)
	c := MyClaims{
		UserID:   userID,
		Username: username,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(
				time.Duration(viper.GetInt("auth.jwt_expire")) * time.Hour).Unix(), // 从配置读取过期时长
			Issuer: "bluebell",
		},
	}
	// 2. 创建Token对象，指定签名算法为ES256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	// 3. 用密钥签名，生成最终Token字符串
	return token.SignedString(mySercet)
}

// ParseToken 解析并验证JWT Token
// 流程：提取Token字符串 → 用密钥解析+校验签名 → 验证有效性 → 返回Claims
func ParseToken(tokenString string) (*MyClaims, error) {
	// 1. 解析Token，传入自定义Claims结构体接收载荷数据
	var mc = new(MyClaims)
	token, err := jwt.ParseWithClaims(tokenString, mc, func(token *jwt.Token) (i interface{}, err error) {
		// 2. 回调函数返回密钥，用于验证签名
		return mySercet, nil
	})
	if err != nil {
		return nil, err
	}
	// 3. 校验Token有效性（签名+过期时间）
	if token.Valid {
		return mc, nil
	}
	return nil, errors.New("invalid token")
}

/*
┌─ 生成 Token ──────────────────────────────────────┐
│                                                    │
│  ① 组装 Claims（官方字段 + 自定义字段）              │
│     - 过期时间、签发人、userID、username            │
│            ↓                                       │
│  ② jwt.NewWithClaims(算法, Claims)                  │
│     - 将 Header(Payload 用 ES256 算法               │
│            ↓                                       │
│  ③ token.SignedString(密钥)                        │
│     - 对 Base64(Header).Base64(Payload) 签名        │
│     - 返回 xx.xx.xx 格式的字符串                    │
│                                                    │
└────────────────────────────────────────────────────┘

┌─ 解析/验证 Token ──────────────────────────────────┐
│                                                    │
│  ① jwt.ParseWithClaims(token串, &MyClaims{}, 回调) │
│     - 按 . 分割为三部分                             │
│     - Base64 解码 Header + Payload                  │
│            ↓                                       │
│  ② 回调函数返回密钥，重新计算签名                    │
│     - 将计算结果与 Token 中的 Signature 比对         │
│     - 不一致 → 报错（数据被篡改）                    │
│            ↓                                       │
│  ③ token.Valid 校验                                │
│     - 签名正确 + 未过期 → 返回 Claims（含用户信息）   │
│     - 失败 → "invalid token"                        │
│                                                    │
└────────────────────────────────────────────────────┘

*/