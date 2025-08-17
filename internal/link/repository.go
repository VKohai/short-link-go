package link

import (
	"github.com/vkohai/short-link/pkg/db"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type LinkRepository struct {
	database *db.Db
}

func NewLinkRepos(database *db.Db) *LinkRepository {
	return &LinkRepository{database}
}

func (repos *LinkRepository) Create(link *Link) (*Link, error) {
	res := repos.database.DB.Create(link)
	if res.Error != nil {
		return nil, res.Error
	}
	return link, nil
}

func (repos *LinkRepository) GetByHash(hash string) (*Link, error) {
	var link Link
	res := repos.database.DB.First(&link, "hash = ?", hash)
	if res.Error != nil {
		return nil, res.Error
	}
	return &link, nil
}

func (repos *LinkRepository) Update(link *Link) (*Link, error) {
	res := repos.database.DB.Clauses(clause.Returning{}).Updates(link)
	if res.Error != nil {
		return nil, res.Error
	}
	return link, nil
}

func (repos *LinkRepository) Delete(id uint) (*Link, error) {
	entity, err := repos.GetById(uint(id))
	if err != nil {
		return nil, err
	}

	res := repos.database.DB.Delete(entity)
	if res.Error != nil {
		return nil, res.Error
	}

	return entity, nil
}

func (repos *LinkRepository) GetById(id uint) (*Link, error) {
	var link Link
	res := repos.database.DB.First(&link, id)
	if res.Error != nil {
		return nil, res.Error
	}
	return &link, nil
}

func (repos *LinkRepository) GetAll(limit, offset int) (links []Link, count int64) {
	query := repos.database.
		Table("links").
		Where("deleted_at is null").
		Session(&gorm.Session{})

	query.Count(&count)
	query.
		Order("id asc").
		Limit(limit).
		Offset(offset).
		Scan(&links)
	return
}
