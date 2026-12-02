package logic

import (
	"errors"
	"regexp"
	"server/model/system"
	"server/plugin/common/util"
	"strings"
	"unicode/utf8"
)

type UserLogic struct {
}

var UL *UserLogic

// UserLogin 用户登录, requireAdmin 为 true 时只允许管理员账户登录(后台登录入口)
func (ul *UserLogic) UserLogin(account, password string, requireAdmin bool) (token string, info system.UserInfoVo, err error) {
	// 根据 username 或 email 查询用户信息
	var u *system.User = system.GetUserByNameOrEmail(account)
	// 用户信息不存在则返回提示信息
	// 账号不存在与密码错误使用同一提示, 避免暴露账号是否存在
	if u == nil || util.PasswordEncrypt(password, u.Salt) != u.Password {
		return "", info, errors.New("账号或密码错误")
	}
	if u.Status != system.UserEnabled {
		return "", info, errors.New("账号已被禁用，请联系管理员")
	}
	if requireAdmin && u.Role != system.RoleAdmin {
		return "", info, errors.New("该账号没有后台管理权限")
	}
	// 密码校验成功后下发token
	if token, err = system.GenToken(u.ID, u.UserName); err != nil {
		return "", info, err
	}
	if err = system.SaveUserToken(token, u.ID); err != nil {
		return "", info, err
	}
	return token, toUserInfoVo(u), nil
}

var (
	userNameReg = regexp.MustCompile(`^[\p{Han}A-Za-z0-9_]{3,20}$`)
	emailReg    = regexp.MustCompile(`^[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}$`)
)

// Register 前台用户注册, 成功后直接登录并返回 token
func (ul *UserLogic) Register(userName, email, password string) (string, system.UserInfoVo, error) {
	var info system.UserInfoVo
	userName = strings.TrimSpace(userName)
	email = strings.TrimSpace(email)
	if !userNameReg.MatchString(userName) {
		return "", info, errors.New("用户名需为 3-20 位中文、字母、数字或下划线")
	}
	if strings.Contains(userName, "@") {
		return "", info, errors.New("用户名不能包含 @")
	}
	if email != "" && !emailReg.MatchString(email) {
		return "", info, errors.New("邮箱格式不正确")
	}
	if n := utf8.RuneCountInString(password); n < 6 || n > 32 {
		return "", info, errors.New("密码长度需为 6-32 位")
	}
	if system.ExistUserAccount(userName) {
		return "", info, errors.New("用户名已被注册")
	}
	if email != "" && system.ExistUserAccount(email) {
		return "", info, errors.New("邮箱已被注册")
	}
	u, err := system.CreateMember(userName, email, password)
	if err != nil {
		return "", info, errors.New("注册失败, 请稍后重试")
	}
	token, err := system.GenToken(u.ID, u.UserName)
	if err != nil {
		return "", info, err
	}
	if err = system.SaveUserToken(token, u.ID); err != nil {
		return "", info, err
	}
	return token, toUserInfoVo(u), nil
}

func toUserInfoVo(u *system.User) system.UserInfoVo {
	return system.UserInfoVo{Id: u.ID, UserName: u.UserName, Email: u.Email, Gender: u.Gender, NickName: u.NickName, Avatar: u.Avatar, Status: u.Status, Role: u.Role}
}

// UserLogout 用户退出登录 注销
func (ul *UserLogic) UserLogout() {
	// 通过用户ID删除 user_tokens 表中的 token

}

// ChangePassword 修改密码
func (ul *UserLogic) ChangePassword(account, password, newPassword string) error {
	// 根据 username 或 email 查询用户信息
	var u *system.User = system.GetUserByNameOrEmail(account)
	// 用户信息不存在则返回提示信息
	if u == nil {
		return errors.New(" 用户信息不存在!!!")
	}
	// 首先校验用户的旧密码是否正确
	if util.PasswordEncrypt(password, u.Salt) != u.Password {
		return errors.New("原密码校验失败")
	}
	// 密码校验正确则生成新的用户信息
	newUser := system.User{}
	newUser.ID = u.ID
	// 将新密码进行加密
	newUser.Password = util.PasswordEncrypt(newPassword, u.Salt)
	// 更新用户信息
	system.UpdateUserInfo(newUser)
	return nil
}

// GetUserInfo 获取用户基本信息
func (ul *UserLogic) GetUserInfo(id uint) system.UserInfoVo {
	// 通过用户ID查询对应的用户信息
	u := system.GetUserById(id)
	// 去除user信息中的不必要信息
	return toUserInfoVo(&u)
}

// VerifyUserPassword 校验密码
func (ul *UserLogic) VerifyUserPassword(id uint, password string) bool {
	// 获取当前登录的用户全部信息
	u := system.GetUserById(id)
	// 校验密码是否正确
	return util.PasswordEncrypt(password, u.Salt) == u.Password
}
