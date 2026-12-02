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
