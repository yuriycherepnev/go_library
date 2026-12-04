package author

import (
	"database/sql"
	"errors"
	dbmodels "go-library/internal/adapters/db/models"
	"go-library/internal/domain"
	"go-library/internal/domain/author"
	"go-library/internal/mapper"

	"gorm.io/gorm"
)

type authorStorage struct {
	db *gorm.DB
}

type authorModel = dbmodels.Author

func NewStorage(db *gorm.DB) author.Repository {
	return &authorStorage{db: db}
}

func (as *authorStorage) GetOne(id int) (*author.Author, error) {
	var model authorModel
	err := as.db.Preload("Books").First(&model, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := mapper.AuthorModelToDomain(model)
	return &result, nil
}

func (as *authorStorage) GetAll() ([]author.Author, error) {
	var models []authorModel
	if err := as.db.Preload("Books").Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	authors := make([]author.Author, 0, len(models))
	for _, model := range models {
		authors = append(authors, mapper.AuthorModelToDomain(model))
	}
	return authors, nil
}

func (as *authorStorage) Create(name string) (*author.Author, error) {
	model := authorModel{Name: name}
	if err := as.db.Create(&model).Error; err != nil {
		return nil, err
	}
	return &author.Author{Id: model.ID, Name: model.Name}, nil
}

func (as *authorStorage) Update(id int, name string) error {
	result := as.db.Model(&authorModel{}).Where("id = ?", id).Update("name", name)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (as *authorStorage) Delete(id int) error {
	return as.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Table("book_author").Where("author_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return domain.ErrAuthorHasBooks
		}
		result := tx.Delete(&authorModel{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
}
