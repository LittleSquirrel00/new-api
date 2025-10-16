package model

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/QuantumNous/new-api/common"
)

// AssetType 资产类型枚举
type AssetType string

const (
	AssetTypeProject    AssetType = "project"
	AssetTypeScript     AssetType = "script"
	AssetTypeStoryboard AssetType = "storyboard"
	AssetTypeCharacter  AssetType = "character"
	AssetTypeScene      AssetType = "scene"
	AssetTypeAction     AssetType = "action"
	AssetTypeEffect     AssetType = "effect"
)

// Asset 资产表
type Asset struct {
	Id          string    `json:"id" gorm:"type:varchar(255);primaryKey"`
	Name        string    `json:"name" gorm:"type:varchar(255);not null"`
	Description string    `json:"description" gorm:"type:text"`
	Type        AssetType `json:"type" gorm:"type:varchar(50);not null"`
	Owner       string    `json:"owner" gorm:"type:varchar(255);not null;index"`
	Thumbnail   string    `json:"thumbnail" gorm:"type:text"`
	IsFavorite  bool      `json:"is_favorite" gorm:"default:false;index"`
	Tags        string    `json:"tags" gorm:"type:json"`
	Size        int64     `json:"size" gorm:"type:bigint"`
	Format      string    `json:"format" gorm:"type:varchar(50)"`
	Category    string    `json:"category" gorm:"type:varchar(100)"`
	Version     int       `json:"version" gorm:"default:1"`
	CreatedAt   time.Time `json:"created_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	Status      int       `json:"status" gorm:"type:tinyint;default:0"` // 0: active, 1: archived, -1: deleted
}

// GetTags 获取标签列表
func (a *Asset) GetTags() []string {
	if a.Tags == "" {
		return []string{}
	}
	var tags []string
	err := json.Unmarshal([]byte(a.Tags), &tags)
	if err != nil {
		common.SysLog("failed to unmarshal asset tags: " + err.Error())
		return []string{}
	}
	return tags
}

// SetTags 设置标签列表
func (a *Asset) SetTags(tags []string) {
	if len(tags) == 0 {
		a.Tags = ""
		return
	}
	tagsBytes, err := json.Marshal(tags)
	if err != nil {
		common.SysLog("failed to marshal asset tags: " + err.Error())
		return
	}
	a.Tags = string(tagsBytes)
}

// Insert 创建新资产
func (a *Asset) Insert() error {
	return DB.Create(a).Error
}

// Update 更新资产信息
func (a *Asset) Update() error {
	return DB.Save(a).Error
}

// Delete 软删除资产
func (a *Asset) Delete() error {
	return DB.Delete(a).Error
}

// HardDelete 硬删除资产
func (a *Asset) HardDelete() error {
	return DB.Unscoped().Delete(a).Error
}

// GetAllAssets 获取所有资产（分页）
func GetAllAssets(offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// GetAssetsByOwner 获取指定用户的所有资产
func GetAssetsByOwner(owner string, offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Where("owner = ?", owner).Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// GetAssetsByType 按类型获取资产
func GetAssetsByType(assetType AssetType, offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Where("type = ?", assetType).Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// GetAssetsByOwnerAndType 按用户和类型获取资产
func GetAssetsByOwnerAndType(owner string, assetType AssetType, offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Where("owner = ? AND type = ?", owner, assetType).Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// GetFavoriteAssets 获取收藏的资产
func GetFavoriteAssets(owner string, offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Where("owner = ? AND is_favorite = ?", owner, true).Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// SearchAssets 搜索资产
func SearchAssets(keyword string, owner string, assetType AssetType, offset int, limit int) ([]*Asset, int64, error) {
	var assets []*Asset
	var total int64

	query := DB.Model(&Asset{})

	// 添加搜索条件
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR description LIKE ?", like, like)
	}

	if owner != "" {
		query = query.Where("owner = ?", owner)
	}

	if assetType != "" {
		query = query.Where("type = ?", assetType)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	if err := query.Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}

// GetAssetById 根据ID获取资产
func GetAssetById(id string) (*Asset, error) {
	if id == "" {
		return nil, errors.New("资产ID不能为空")
	}
	var asset Asset
	err := DB.Where("id = ?", id).First(&asset).Error
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

// UpdateAssetFavorite 更新资产收藏状态
func UpdateAssetFavorite(id string, isFavorite bool) error {
	return DB.Model(&Asset{}).Where("id = ?", id).Update("is_favorite", isFavorite).Error
}

// GetAssetStats 获取资产统计信息
func GetAssetStats(owner string) (map[string]interface{}, error) {
	var stats struct {
		TotalAssets    int64 `json:"total_assets"`
		FavoriteAssets int64 `json:"favorite_assets"`
		AiGenerated    int64 `json:"ai_generated"`
		TotalSize      int64 `json:"total_size"`
	}

	query := DB.Model(&Asset{})
	if owner != "" {
		query = query.Where("owner = ?", owner)
	}

	// 总资产数
	if err := query.Count(&stats.TotalAssets).Error; err != nil {
		return nil, err
	}

	// 收藏资产数
	if err := query.Where("is_favorite = ?", true).Count(&stats.FavoriteAssets).Error; err != nil {
		return nil, err
	}

	// AI生成资产数
	if err := query.Where("ai_generated = ?", true).Count(&stats.AiGenerated).Error; err != nil {
		return nil, err
	}

	// 总大小
	if err := query.Select("COALESCE(SUM(size), 0)").Scan(&stats.TotalSize).Error; err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_assets":    stats.TotalAssets,
		"favorite_assets": stats.FavoriteAssets,
		"ai_generated":    stats.AiGenerated,
		"total_size":      stats.TotalSize,
	}, nil
}

// GetAssetsByCategory 按分类获取资产
func GetAssetsByCategory(category string, offset int, limit int) ([]*Asset, error) {
	var assets []*Asset
	err := DB.Where("category = ?", category).Order("created_at DESC").Offset(offset).Limit(limit).Find(&assets).Error
	return assets, err
}

// BatchDeleteAssets 批量删除资产
func BatchDeleteAssets(ids []string) error {
	if len(ids) == 0 {
		return errors.New("资产ID列表不能为空")
	}
	return DB.Where("id IN ?", ids).Delete(&Asset{}).Error
}

// BatchUpdateAssetFavorite 批量更新收藏状态
func BatchUpdateAssetFavorite(ids []string, isFavorite bool) error {
	if len(ids) == 0 {
		return errors.New("资产ID列表不能为空")
	}
	return DB.Model(&Asset{}).Where("id IN ?", ids).Update("is_favorite", isFavorite).Error
}
