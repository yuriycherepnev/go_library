package book

import (
	"database/sql"
	"errors"
	dbmodels "go-library/internal/adapters/db"
	authorDomain "go-library/internal/domain/author"
	"go-library/internal/domain/book"
	readerDomain "go-library/internal/domain/reader"

	"gorm.io/gorm"
)

type bookStorage struct {
	db *gorm.DB
}

func NewStorage(db *gorm.DB) book.Repository {
	return &bookStorage{db: db}
}

func (bs *bookStorage) GetOne(id int) (*book.Book, error) {
	var model dbmodels.Book
	err := bs.db.Preload("Authors").Preload("Reader").First(&model, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return new(mapBook(model)), nil
}

func (bs *bookStorage) GetAll() ([]book.Book, error) {
	var models []dbmodels.Book
	if err := bs.db.Preload("Authors").Preload("Reader").Order("book.id").Find(&models).Error; err != nil {
		return nil, err
	}
	books := make([]book.Book, 0, len(models))
	for _, model := range models {
		books = append(books, mapBook(model))
	}
	return books, nil
}

func (bs *bookStorage) Create(title string, authorIDs []int) (*book.Book, error) {
	model := dbmodels.Book{Title: title}
	err := bs.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&model).Error; err != nil {
			return err
		}
		if len(authorIDs) == 0 {
			return nil
		}
		return tx.Model(&model).Association("Authors").Append(mapAuthors(authorIDs))
	})
	if err != nil {
		return nil, err
	}
	return bs.GetOne(model.ID)
}

func (bs *bookStorage) Update(id int, title string, authorIDs *[]int) error {
	return bs.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&dbmodels.Book{}).Where("id = ?", id).Update("title", title)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sql.ErrNoRows
		}
		if authorIDs != nil {
			model := dbmodels.Book{ID: id}
			if err := tx.Model(&model).Association("Authors").Replace(mapAuthors(*authorIDs)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (bs *bookStorage) Delete(id int) error {
	return bs.db.Transaction(func(tx *gorm.DB) error {
		model := dbmodels.Book{ID: id}
		if err := tx.Model(&model).Association("Authors").Clear(); err != nil {
			return err
		}
		result := tx.Delete(&dbmodels.Book{}, id)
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
	result := bs.db.Model(&dbmodels.Book{}).Where("id = ?", bookID).Update("reader_id", readerID)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func mapBook(model dbmodels.Book) book.Book {
	result := book.Book{
		Id:       model.ID,
		Title:    model.Title,
		IdReader: model.ReaderID,
		Authors:  make([]authorDomain.Author, 0, len(model.Authors)),
	}
	if model.Reader != nil {
		result.Reader = &readerDomain.Reader{Id: model.Reader.ID, Name: model.Reader.Name}
	}
	for _, author := range model.Authors {
		result.Authors = append(result.Authors, authorDomain.Author{Id: author.ID, Name: author.Name})
	}
	return result
}

func mapAuthors(ids []int) []dbmodels.Author {
	models := make([]dbmodels.Author, 0, len(ids))
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, dbmodels.Author{ID: id})
	}
	return models
}
