package dao

import (
	"strings"

	"github.com/madeinheaven91/sohra_bot/internal/entities"
	"gorm.io/gorm"
)

type MemeDAO struct {
	db *gorm.DB
}

func NewMemeDAO(db *gorm.DB) *MemeDAO {
	return &MemeDAO{db: db}
}

func (d *MemeDAO) Create(meme *entities.Meme) error {
	return d.db.Create(meme).Error
}

func (d *MemeDAO) GetByID(id uint) (*entities.Meme, error) {
	var meme entities.Meme
	err := d.db.First(&meme, id).Error
	if err != nil {
		return nil, err
	}
	return &meme, nil
}

func (d *MemeDAO) GetByOwnerAndFileID(ownerID int64, fileID string) (*entities.Meme, error) {
	var meme entities.Meme
	err := d.db.Where("owner_id = ? AND file_id = ?", ownerID, fileID).First(&meme).Error
	if err != nil {
		return nil, err
	}
	return &meme, nil
}

func (d *MemeDAO) GetByOwner(ownerID int64) ([]entities.Meme, error) {
	var memes []entities.Meme
	err := d.db.Where("owner_id = ?", ownerID).Find(&memes).Error
	return memes, err
}

func (d *MemeDAO) FuzzySearch(ownerID int64, searchTerm string) ([]entities.Meme, error) {
	var memes []entities.Meme
	err := d.db.Where("owner_id = ? and lower(keywords) like ?", ownerID, "%"+strings.ToLower(searchTerm)+"%").Order("created_at desc").Find(&memes).Error
	return memes, err
}

func (d *MemeDAO) GetByOwnerPaginated(ownerID int64, offset, limit int) ([]entities.Meme, int64, error) {
	var memes []entities.Meme
	var total int64
	d.db.Model(&entities.Meme{}).Where("owner_id = ?", ownerID).Count(&total)
	err := d.db.Where("owner_id = ?", ownerID).Order("created_at desc").Offset(offset).Limit(limit).Find(&memes).Error
	return memes, total, err
}

func (d *MemeDAO) GetAll() ([]entities.Meme, error) {
	var memes []entities.Meme
	err := d.db.Order("created_at desc").Find(&memes).Error
	return memes, err
}

func (d *MemeDAO) Update(meme *entities.Meme) error {
	return d.db.Save(meme).Error
}

func (d *MemeDAO) Delete(id uint) error {
	return d.db.Delete(&entities.Meme{}, id).Error
}
