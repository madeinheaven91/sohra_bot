package usecases

import (
	"errors"
	"fmt"
	"time"

	"github.com/madeinheaven91/sohra_bot/internal/dao"
	"github.com/madeinheaven91/sohra_bot/internal/entities"
	"gorm.io/gorm"
)

type ErrDuplicateMeme struct {
	Keywords string
}

func (e *ErrDuplicateMeme) Error() string {
	return fmt.Sprintf("meme already exists with keywords: %s", e.Keywords)
}

type MemeUsecase struct {
	dao *dao.MemeDAO
}

func NewMemeUsecase(dao *dao.MemeDAO) *MemeUsecase {
	return &MemeUsecase{dao: dao}
}

// SearchMemes returns memes owned by userID whose keywords fuzzy-match the search term.
func (u *MemeUsecase) SearchMemes(userID int64, term string) ([]entities.Meme, error) {
	memes, err := u.dao.FuzzySearch(userID, term)
	return memes, err
}

// AddMeme creates and persists a new meme for the given user.
func (u *MemeUsecase) AddMeme(userID int64, fileID, mediaType, keywords string) (*entities.Meme, error) {
	existing, err := u.dao.GetByOwnerAndFileID(userID, fileID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, &ErrDuplicateMeme{Keywords: existing.Keywords}
	}

	meme := &entities.Meme{
		OwnerID:   userID,
		FileID:    fileID,
		MediaType: mediaType,
		Keywords:  keywords,
		CreatedAt: time.Now(),
	}
	if err := u.dao.Create(meme); err != nil {
		return nil, err
	}
	return meme, nil
}

func (u *MemeUsecase) GetMeme(memeID uint) (*entities.Meme, error) {
	return u.dao.GetByID(memeID)
}

func (u *MemeUsecase) ListMemes(userID int64, page, pageSize int) ([]entities.Meme, int64, error) {
	return u.dao.GetByOwnerPaginated(userID, page*pageSize, pageSize)
}

// CopyMeme saves a meme from another user's entry (same file/keywords) for userID.
func (u *MemeUsecase) CopyMeme(userID int64, sourceMemeID uint) error {
	src, err := u.dao.GetByID(sourceMemeID)
	if err != nil {
		return err
	}
	_, err = u.AddMeme(userID, src.FileID, src.MediaType, src.Keywords)
	return err
}

// UpdateMemeKeywords updates the keywords of a meme, verifying it belongs to userID.
func (u *MemeUsecase) UpdateMemeKeywords(userID int64, memeID uint, keywords string) error {
	meme, err := u.dao.GetByID(memeID)
	if err != nil {
		return err
	}
	if meme.OwnerID != userID {
		return errors.New("meme does not belong to user")
	}
	meme.Keywords = keywords
	return u.dao.Update(meme)
}

// DeleteMeme deletes a meme by ID, verifying it belongs to userID.
func (u *MemeUsecase) DeleteMeme(userID int64, memeID uint) error {
	meme, err := u.dao.GetByID(memeID)
	if err != nil {
		return err
	}
	if meme.OwnerID != userID {
		return errors.New("meme does not belong to user")
	}
	return u.dao.Delete(memeID)
}
