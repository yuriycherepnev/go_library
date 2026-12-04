package book

import (
	"database/sql"
	"errors"
	dbmodels "go-library/internal/adapters/db/models"
	"go-library/internal/domain/book"
	"go-library/internal/mapper"

	"gorm.io/gorm"
)

type bookStorage struct {
	db *gorm.DB
}

type bookModel = dbmodels.Book

func NewStorage(db *gorm.DB) book.Repository {
	return &bookStorage{db: db}
}

func (bs *bookStorage) GetOne(id int) (*book.Book, error) {
	var model bookModel
	err := bs.db.Preload("Authors").Preload("Reader").First(&model, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result := mapper.BookModelToDomain(model)
	return &result, nil
}

func (bs *bookStorage) GetAll() ([]book.Book, error) {
	var models []bookModel
	if err := bs.db.Preload("Authors").Preload("Reader").Order("book.id").Find(&models).Error; err != nil {
		return nil, err
	}
	books := make([]book.Book, 0, len(models))
	for _, model := range models {
		books = append(books, mapper.BookModelToDomain(model))
	}
	return books, nil
}

func (bs *bookStorage) Create(title string, authorIDs []int) (*book.Book, error) {
	model := bookModel{Title: title}
	err := bs.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&model).Error; err != nil {
			return err
		}
		if len(authorIDs) == 0 {
			return nil
		}
		return tx.Model(&model).Association("Authors").Append(mapper.AuthorModels(authorIDs))
	})
	if err != nil {
		return nil, err
	}
	return bs.GetOne(model.ID)
}

func (bs *bookStorage) Update(id int, title string, authorIDs *[]int) error {
	return bs.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&bookModel{}).Where("id = ?", id).Update("title", title)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sql.ErrNoRows
		}
		if authorIDs != nil {
			model := bookModel{ID: id}
			if err := tx.Model(&model).Association("Authors").Replace(mapper.AuthorModels(*authorIDs)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (bs *bookStorage) Delete(id int) error {
	return bs.db.Transaction(func(tx *gorm.DB) error {
		model := bookModel{ID: id}
		if err := tx.Model(&model).Association("Authors").Clear(); err != nil {
			return err
		}
		result := tx.Delete(&bookModel{}, id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sql.ErrNoRows
		}
		return nil
	})
}

func (bs *bookStorage) Borrow(bookID int, readerID int) error {
	return bs.updateReader(bookID, &readerID)
}

func (bs *bookStorage) Return(bookID int) error {
	return bs.updateReader(bookID, nil)
}

func (bs *bookStorage) updateReader(bookID int, readerID *int) error {
	result := bs.db.Model(&bookModel{}).Where("id = ?", bookID).Update("reader_id", readerID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
