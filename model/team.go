package model

import (
	"errors"
	"time"
)

// TeamStatus 团队状态枚举
type TeamStatus string

const (
	TeamStatusActive   TeamStatus = "active"
	TeamStatusArchived TeamStatus = "archived"
	TeamStatusDeleted  TeamStatus = "deleted"
)

// Team 团队表
type Team struct {
	Id          string    `json:"id" gorm:"type:varchar(255);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description string    `json:"description" gorm:"type:text"`
	Avatar      string    `json:"avatar" gorm:"type:text"`
	OwnerId     string    `json:"owner_id" gorm:"type:varchar(255);not null;index"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	Status      int       `json:"status" gorm:"type:tinyint;default:0"` // 0: active, 1: archived, -1: deleted
}

// TeamMember 团队成员表
type TeamMember struct {
	Id        string    `json:"id" gorm:"type:varchar(255);primaryKey"`
	TeamId    string    `json:"team_id" gorm:"type:varchar(255);not null;index"`
	UserId    string    `json:"user_id" gorm:"type:varchar(255);not null;index"`
	Role      string    `json:"role" gorm:"type:varchar(50);"` //
	JoinedAt  time.Time `json:"joined_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	CreatedAt time.Time `json:"created_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time `json:"updated_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	Status    int       `json:"status" gorm:"type:tinyint;default:0"` // 0: active, 1: archived, -1: deleted
}

// Insert 创建新团队
func (t *Team) Insert() error {
	return DB.Create(t).Error
}

// Update 更新团队信息
func (t *Team) Update() error {
	return DB.Save(t).Error
}

// Delete 软删除团队
func (t *Team) Delete() error {
	return DB.Delete(t).Error
}

// HardDelete 硬删除团队
func (t *Team) HardDelete() error {
	return DB.Unscoped().Delete(t).Error
}

// GetAllTeams 获取所有团队（分页）
func GetAllTeams(offset int, limit int) ([]*Team, error) {
	var teams []*Team
	err := DB.Where("status != ?", TeamStatusDeleted).Order("created_at DESC").Offset(offset).Limit(limit).Find(&teams).Error
	return teams, err
}

// GetTeamsByOwner 获取指定用户拥有的团队
func GetTeamsByOwner(ownerId string, offset int, limit int) ([]*Team, error) {
	var teams []*Team
	err := DB.Where("owner_id = ? AND status != ?", ownerId, TeamStatusDeleted).Order("created_at DESC").Offset(offset).Limit(limit).Find(&teams).Error
	return teams, err
}

// GetTeamById 根据ID获取团队
func GetTeamById(id string) (*Team, error) {
	if id == "" {
		return nil, errors.New("团队ID不能为空")
	}
	var team Team
	err := DB.Where("id = ? AND status != ?", id, TeamStatusDeleted).First(&team).Error
	if err != nil {
		return nil, err
	}
	return &team, nil
}

// SearchTeams 搜索团队
func SearchTeams(keyword string, offset int, limit int) ([]*Team, int64, error) {
	var teams []*Team
	var total int64

	query := DB.Model(&Team{}).Where("status != ?", TeamStatusDeleted)

	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&teams).Error; err != nil {
		return nil, 0, err
	}

	return teams, total, nil
}

// UpdateTeamStatus 更新团队状态
func UpdateTeamStatus(id string, status TeamStatus) error {
	return DB.Model(&Team{}).Where("id = ?", id).Update("status", status).Error
}

// GetTeamStats 获取团队统计信息
func GetTeamStats() (map[string]interface{}, error) {
	var stats struct {
		TotalTeams    int64 `json:"total_teams"`
		ActiveTeams   int64 `json:"active_teams"`
		ArchivedTeams int64 `json:"archived_teams"`
	}

	// 总团队数
	if err := DB.Model(&Team{}).Where("status != ?", TeamStatusDeleted).Count(&stats.TotalTeams).Error; err != nil {
		return nil, err
	}

	// 活跃团队数
	if err := DB.Model(&Team{}).Where("status = ?", TeamStatusActive).Count(&stats.ActiveTeams).Error; err != nil {
		return nil, err
	}

	// 归档团队数
	if err := DB.Model(&Team{}).Where("status = ?", TeamStatusArchived).Count(&stats.ArchivedTeams).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_teams":    stats.TotalTeams,
		"active_teams":   stats.ActiveTeams,
		"archived_teams": stats.ArchivedTeams,
	}, nil
}

// TeamMember 相关方法

// Insert 添加团队成员
func (tm *TeamMember) Insert() error {
	return DB.Create(tm).Error
}

// Update 更新团队成员信息
func (tm *TeamMember) Update() error {
	return DB.Save(tm).Error
}

// Delete 移除团队成员
func (tm *TeamMember) Delete() error {
	return DB.Delete(tm).Error
}

// GetTeamMembers 获取团队成员列表
func GetTeamMembers(teamId string, offset int, limit int) ([]*TeamMember, error) {
	var members []*TeamMember
	err := DB.Where("team_id = ?", teamId).Order("joined_at ASC").Offset(offset).Limit(limit).Find(&members).Error
	return members, err
}

// GetUserTeams 获取用户加入的团队
func GetUserTeams(userId string, offset int, limit int) ([]*Team, error) {
	var teams []*Team
	err := DB.Table("teams").
		Joins("JOIN team_members ON teams.id = team_members.team_id").
		Where("team_members.user_id = ? AND teams.status != ?", userId, TeamStatusDeleted).
		Order("teams.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&teams).Error
	return teams, err
}

// GetTeamMember 获取团队成员信息
func GetTeamMember(teamId string, userId string) (*TeamMember, error) {
	var member TeamMember
	err := DB.Where("team_id = ? AND user_id = ?", teamId, userId).First(&member).Error
	if err != nil {
		return nil, err
	}
	return &member, nil
}

// IsTeamMember 检查用户是否为团队成员
func IsTeamMember(teamId string, userId string) bool {
	var count int64
	DB.Model(&TeamMember{}).Where("team_id = ? AND user_id = ?", teamId, userId).Count(&count)
	return count > 0
}

// IsTeamOwner 检查用户是否为团队所有者
func IsTeamOwner(teamId string, userId string) bool {
	var count int64
	DB.Model(&Team{}).Where("id = ? AND owner_id = ?", teamId, userId).Count(&count)
	return count > 0
}

// IsTeamAdmin 检查用户是否为团队管理员
func IsTeamAdmin(teamId string, userId string) bool {
	var count int64
	DB.Model(&TeamMember{}).Where("team_id = ? AND user_id = ? AND role IN ?", teamId, userId, []string{"owner", "admin"}).Count(&count)
	return count > 0
}

// AddTeamMember 添加团队成员
func AddTeamMember(teamId string, userId string, role string) error {
	// 检查是否已经是团队成员
	if IsTeamMember(teamId, userId) {
		return errors.New("用户已经是团队成员")
	}

	member := &TeamMember{
		TeamId: teamId,
		UserId: userId,
		Role:   role,
		Status: 0,
	}
	return member.Insert()
}

// RemoveTeamMember 移除团队成员
func RemoveTeamMember(teamId string, userId string) error {
	// 检查是否为团队所有者
	if IsTeamOwner(teamId, userId) {
		return errors.New("不能移除团队所有者")
	}

	return DB.Where("team_id = ? AND user_id = ?", teamId, userId).Delete(&TeamMember{}).Error
}

// UpdateTeamMemberRole 更新团队成员角色
func UpdateTeamMemberRole(teamId string, userId string, role string) error {
	// 检查是否为团队所有者
	if IsTeamOwner(teamId, userId) {
		return errors.New("不能修改团队所有者的角色")
	}

	return DB.Model(&TeamMember{}).Where("team_id = ? AND user_id = ?", teamId, userId).Update("role", role).Error
}

// GetTeamMemberCount 获取团队成员数量
func GetTeamMemberCount(teamId string) (int64, error) {
	var count int64
	err := DB.Model(&TeamMember{}).Where("team_id = ?", teamId).Count(&count).Error
	return count, err
}

// BatchAddTeamMembers 批量添加团队成员
func BatchAddTeamMembers(teamId string, userIds []string, role string) error {
	if len(userIds) == 0 {
		return errors.New("用户ID列表不能为空")
	}

	var members []TeamMember
	for _, userId := range userIds {
		// 检查是否已经是团队成员
		if !IsTeamMember(teamId, userId) {
			members = append(members, TeamMember{
				TeamId: teamId,
				UserId: userId,
				Role:   role,
				Status: 0,
			})
		}
	}

	if len(members) == 0 {
		return errors.New("没有新成员需要添加")
	}

	return DB.Create(&members).Error
}

// BatchRemoveTeamMembers 批量移除团队成员
func BatchRemoveTeamMembers(teamId string, userIds []string) error {
	if len(userIds) == 0 {
		return errors.New("用户ID列表不能为空")
	}

	// 检查是否包含团队所有者
	var ownerCount int64
	DB.Model(&Team{}).Where("id = ? AND owner_id IN ?", teamId, userIds).Count(&ownerCount)
	if ownerCount > 0 {
		return errors.New("不能移除团队所有者")
	}

	return DB.Where("team_id = ? AND user_id IN ?", teamId, userIds).Delete(&TeamMember{}).Error
}
