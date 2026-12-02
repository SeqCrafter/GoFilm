package system

import (
	"errors"
	"log"
	"server/config"
	"server/plugin/common/util"
	"server/plugin/db"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserClaims struct {
	UserID   uint   `json:"userID"`
	UserName string `json:"userName"`
	jwt.RegisteredClaims
}

// GenToken 生成token
func GenToken(userId uint, userName string) (string, error) {
	uc := UserClaims{
		UserID:   userId,
		UserName: userName,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    config.Issuer,
			Subject:   userName,
			Audience:  jwt.ClaimStrings{"Auth_All"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(config.AuthTokenExpires * time.Hour)),
			NotBefore: jwt.NewNumericDate(time.Now().Add(-10 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ID:        util.GenerateSalt(),
		},
	}
	priKey, err := util.ParsePriKeyBytes([]byte(config.PrivateKey))
	token, err := jwt.NewWithClaims(jwt.SigningMethodRS256, uc).SignedString(priKey)
	return token, err
}

// ParseToken 解析token
func ParseToken(tokenStr string) (*UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		pub, err := util.ParsePubKeyBytes([]byte(config.PublicKey))
		if err != nil {
			return nil, err
		}
		return pub, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			claims, _ := token.Claims.(*UserClaims)
			return claims, err
		}
		return nil, err
	}
	// 验证token是否有效
	if !token.Valid {
		return nil, errors.New("token is invalid")
	}
	// 解析token中的claims内容
	claims, ok := token.Claims.(*UserClaims)
	if !ok {
		return nil, errors.New("invalid claim type error")
	}
	return claims, err
}

// RefreshToken 刷新 token

// UserToken 用户登录token, 用于实现同账号单点登录校验
type UserToken struct {
	UserId    uint   `gorm:"primaryKey" json:"userId"` // 用户ID
	Token     string `gorm:"type:text" json:"token"`   // 登录凭证
	ExpiresAt int64  `json:"expiresAt"`                // 过期时间戳
}

// TableName 设置表名
func (ut *UserToken) TableName() string {
	return config.UserTokenTableName
}

// CreateUserTokenTable 创建用户登录信息表
func CreateUserTokenTable() {
	if !db.Mdb.Migrator().HasTable(&UserToken{}) {
		if err := db.Mdb.AutoMigrate(&UserToken{}); err != nil {
			log.Println("Create Table UserToken Failed: ", err)
		}
	}
}

// SaveUserToken 将用户登录成功后的token字符串存放到数据库中
func SaveUserToken(token string, userId uint) error {
	// 设置 token 的过期时间为 token过期时间后的7天
	ut := UserToken{UserId: userId, Token: token,
		ExpiresAt: time.Now().Add((config.AuthTokenExpires + 7*24) * time.Hour).Unix()}
	return db.Mdb.Save(&ut).Error
}

// GetUserTokenById 获取指定userId对应的token
func GetUserTokenById(userId uint) string {
	var ut UserToken
	if err := db.Mdb.Where("user_id = ?", userId).First(&ut).Error; err != nil {
		return ""
	}
	// token 已过期则直接清理
	if ut.ExpiresAt > 0 && ut.ExpiresAt < time.Now().Unix() {
		_ = ClearUserToken(userId)
		return ""
	}
	return ut.Token
}

// ClearUserToken 清除指定id的用户的登录信息
func ClearUserToken(userId uint) error {
	return db.Mdb.Where("user_id = ?", userId).Delete(&UserToken{}).Error
}
