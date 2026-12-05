package logic

import (
	"errors"
	"server/model/system"
	"server/plugin/db"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 独立响应结构保证管理员列表也不会序列化密码、盐值或预留字段。
type ManagedUser struct {
	ID        uint      `json:"id"`
	UserName  string    `json:"userName"`
	NickName  string    `json:"nickName"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type UserManageFilter struct {
	Keyword string `form:"keyword"`
	Role    string `form:"role"`
	Status  *int   `form:"status"`
}

type CommentManageFilter struct {
	Keyword string `form:"keyword"`
	UserID  uint   `form:"userId"`
	Mid     int64  `form:"mid"`
	Episode *int   `form:"episode"`
}

type ManagedComment struct {
	system.Comment
	UserName  string `json:"userName"`
	NickName  string `json:"nickName"`
	MovieName string `json:"movieName"`
}

func managementPage(current, pageSize int) (system.Page, error) {
	page, err := NormalizeActivityPage(current, pageSize)
	if err != nil {
		return page, err
	}
	if current > int(^uint(0)>>1)/pageSize {
		return page, errors.New("页码超出范围")
	}
	return page, nil
}

func finishManagementPage(page *system.Page, total int64) {
	page.Total = int(total)
	page.PageCount = page.Total / page.PageSize
	if page.Total%page.PageSize != 0 {
		page.PageCount++
	}
}

func ListManagedUsers(filter UserManageFilter, current, pageSize int) ([]ManagedUser, system.Page, error) {
	page, err := managementPage(current, pageSize)
	if err != nil {
		return nil, page, err
	}
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	if utf8.RuneCountInString(filter.Keyword) > 100 || (filter.Role != "" && filter.Role != system.RoleAdmin && filter.Role != system.RoleMember) ||
		(filter.Status != nil && *filter.Status != system.UserEnabled && *filter.Status != system.UserDisabled) {
		return nil, page, errors.New("用户筛选参数异常")
	}
	query := db.Mdb.Model(&system.User{})
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		query = query.Where("user_name LIKE ? OR nick_name LIKE ? OR email LIKE ?", like, like, like)
	}
	if filter.Role != "" {
		query = query.Where("role = ?", filter.Role)
	}
	if filter.Status != nil {
		query = query.Where("status = ?", *filter.Status)
	}
	var total int64
	if err = query.Count(&total).Error; err != nil {
		return nil, page, err
	}
	finishManagementPage(&page, total)
	list := make([]ManagedUser, 0)
	err = query.Select("id, user_name, nick_name, email, role, status, created_at").Order("id DESC").
		Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Scan(&list).Error
	return list, page, err
}

// ChangeManagedUserStatus 在同一事务中更新状态和撤销凭证，失败时整体回滚。
func ChangeManagedUserStatus(actorID, userID uint, status int) error {
	if userID == 0 || (status != system.UserEnabled && status != system.UserDisabled) {
		return errors.New("用户或状态参数异常")
	}
	if actorID == userID && status == system.UserDisabled {
		return errors.New("不能禁用当前登录的管理员")
	}
	return db.Mdb.Transaction(func(tx *gorm.DB) error {
		// 按固定顺序锁定管理员行，串行化管理员状态变更。SQLite 不支持
		// FOR UPDATE，先获取写锁，避免并发读后写导致最后管理员校验失效。
		if tx.Dialector.Name() == "sqlite" {
			if err := tx.Model(&system.User{}).Where("id = ?", actorID).UpdateColumn("status", gorm.Expr("status")).Error; err != nil {
				return err
			}
		}
		var admins []system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("role = ?", system.RoleAdmin).Order("id").Find(&admins).Error; err != nil {
			return err
		}
		actorValid, activeAdmins := false, 0
		for _, admin := range admins {
			if admin.Status == system.UserEnabled {
				activeAdmins++
				actorValid = actorValid || admin.ID == actorID
			}
		}
		if !actorValid {
			return errors.New("无后台管理权限")
		}
		var user system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}
		if status == system.UserDisabled && user.Role == system.RoleAdmin && user.Status == system.UserEnabled && activeAdmins <= 1 {
			return errors.New("不能禁用最后一个可用管理员")
		}
		if err := tx.Model(&user).Update("status", status).Error; err != nil {
			return err
		}
		if status == system.UserDisabled {
			return tx.Where("user_id = ?", userID).Delete(&system.UserToken{}).Error
		}
		return nil
	})
}

// DeleteManagedUser 删除账号并在同一事务中撤销凭证、清理用户关联数据。
func DeleteManagedUser(actorID, userID uint) error {
	if userID == 0 {
		return errors.New("用户参数异常")
	}
	if actorID == userID {
		return errors.New("不能删除当前登录的管理员")
	}
	return db.Mdb.Transaction(func(tx *gorm.DB) error {
		// 与禁用、角色修改使用相同的锁顺序，保护最后一个可用管理员。
		if tx.Dialector.Name() == "sqlite" {
			if err := tx.Model(&system.User{}).Where("id = ?", actorID).UpdateColumn("status", gorm.Expr("status")).Error; err != nil {
				return err
			}
		}
		var admins []system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("role = ?", system.RoleAdmin).Order("id").Find(&admins).Error; err != nil {
			return err
		}
		actorValid, activeAdmins := false, 0
		for _, admin := range admins {
			if admin.Status == system.UserEnabled {
				activeAdmins++
				actorValid = actorValid || admin.ID == actorID
			}
		}
		if !actorValid {
			return errors.New("无后台管理权限")
		}
		var user system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在或已删除")
			}
			return err
		}
		if user.Role == system.RoleAdmin && user.Status == system.UserEnabled && activeAdmins <= 1 {
			return errors.New("不能删除最后一个可用管理员")
		}
		for _, model := range []any{&system.UserToken{}, &system.Comment{}, &system.Favorite{}, &system.WatchHistory{}} {
			if err := tx.Where("user_id = ?", userID).Delete(model).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&user).Error
	})
}

// ManagedUserUpdate 后台修改用户资料的参数
type ManagedUserUpdate struct {
	ID       uint   `json:"id"`
	NickName string `json:"nickName"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

// UpdateManagedUser 后台修改昵称、邮箱与角色。角色变更沿用状态变更的事务与行锁，
// 保证"最后一个可用管理员"不会被降级；邮箱与用户名共用登录入口，需要保持全局唯一。
func UpdateManagedUser(actorID uint, req ManagedUserUpdate) error {
	if req.ID == 0 {
		return errors.New("用户参数异常")
	}
	req.NickName = strings.TrimSpace(req.NickName)
	req.Email = strings.TrimSpace(req.Email)
	if utf8.RuneCountInString(req.NickName) > 20 {
		return errors.New("昵称不能超过 20 个字符")
	}
	if req.Email != "" && !emailReg.MatchString(req.Email) {
		return errors.New("邮箱格式不正确")
	}
	if req.Role != system.RoleAdmin && req.Role != system.RoleMember {
		return errors.New("角色参数异常")
	}
	if actorID == req.ID && req.Role != system.RoleAdmin {
		return errors.New("不能修改当前登录账号的角色")
	}
	return db.Mdb.Transaction(func(tx *gorm.DB) error {
		// 按固定顺序锁定管理员行，串行化管理员变更。SQLite 不支持 FOR UPDATE，
		// 先获取写锁，避免并发读后写导致最后管理员校验失效。
		if tx.Dialector.Name() == "sqlite" {
			if err := tx.Model(&system.User{}).Where("id = ?", actorID).UpdateColumn("status", gorm.Expr("status")).Error; err != nil {
				return err
			}
		}
		var admins []system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("role = ?", system.RoleAdmin).Order("id").Find(&admins).Error; err != nil {
			return err
		}
		actorValid, activeAdmins := false, 0
		for _, admin := range admins {
			if admin.Status == system.UserEnabled {
				activeAdmins++
				actorValid = actorValid || admin.ID == actorID
			}
		}
		if !actorValid {
			return errors.New("无后台管理权限")
		}
		var user system.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, req.ID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("用户不存在")
			}
			return err
		}
		if user.Role == system.RoleAdmin && req.Role != system.RoleAdmin && user.Status == system.UserEnabled && activeAdmins <= 1 {
			return errors.New("不能降级最后一个可用管理员")
		}
		// 邮箱与用户名共用登录入口，不能与其它账号的两列冲突
		if req.Email != "" {
			var count int64
			if err := tx.Model(&system.User{}).Where("id <> ? AND (user_name = ? OR email = ?)", req.ID, req.Email, req.Email).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return errors.New("邮箱已被其它账号使用")
			}
		}
		// 昵称留空时回落到用户名，与注册时的默认值保持一致
		nickName := req.NickName
		if nickName == "" {
			nickName = user.UserName
		}
		return tx.Model(&user).Updates(map[string]any{"nick_name": nickName, "email": req.Email, "role": req.Role}).Error
	})
}

func ListManagedComments(filter CommentManageFilter, current, pageSize int) ([]ManagedComment, system.Page, error) {
	page, err := managementPage(current, pageSize)
	if err != nil {
		return nil, page, err
	}
	filter.Keyword = strings.TrimSpace(filter.Keyword)
	if utf8.RuneCountInString(filter.Keyword) > 100 || filter.Mid < 0 || (filter.Episode != nil && *filter.Episode < 0) {
		return nil, page, errors.New("评论筛选参数异常")
	}
	query := db.Mdb.Model(&system.Comment{})
	if filter.Keyword != "" {
		query = query.Where("comments.content LIKE ?", "%"+filter.Keyword+"%")
	}
	if filter.UserID != 0 {
		query = query.Where("comments.user_id = ?", filter.UserID)
	}
	if filter.Mid != 0 {
		query = query.Where("comments.mid = ?", filter.Mid)
	}
	if filter.Episode != nil {
		query = query.Where("comments.episode = ?", *filter.Episode)
	}
	var total int64
	if err = query.Count(&total).Error; err != nil {
		return nil, page, err
	}
	finishManagementPage(&page, total)
	list := make([]ManagedComment, 0)
	movieTable := (&system.MovieDetail{}).TableName()
	err = query.Select("comments.*, users.user_name, users.nick_name, movie.name AS movie_name").
		Joins("LEFT JOIN users ON users.id = comments.user_id AND users.deleted_at IS NULL").
		Joins("LEFT JOIN " + movieTable + " AS movie ON movie.mid = comments.mid").
		Order("comments.created_at DESC, comments.id DESC").Limit(page.PageSize).Offset((page.Current - 1) * page.PageSize).Scan(&list).Error
	return list, page, err
}

func DeleteManagedComment(id uint) error {
	if id == 0 {
		return errors.New("评论参数异常")
	}
	result := db.Mdb.Delete(&system.Comment{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("评论不存在或已删除")
	}
	return nil
}
