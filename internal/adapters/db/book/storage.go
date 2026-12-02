package book

import (
	"database/sql"
	"errors"
	"go-library/internal/domain/author"
	"go-library/internal/domain/book"
	"go-library/internal/domain/reader"

	"gorm.io/gorm"
)

type bookStorage struct {
	db *gorm.DB
}

type bookModel struct {
	ID       int           `gorm:"column:id;primaryKey"`
	Title    string        `gorm:"column:title"`
	ReaderID *int          `gorm:"column:reader_id"`
	Reader   *readerModel  `gorm:"foreignKey:ReaderID;references:ID"`
	Authors  []authorModel `gorm:"many2many:book_author;foreignKey:ID;joinForeignKey:BookID;references:ID;joinReferences:AuthorID"`
}

func (bookModel) TableName() string { return "book" }

type authorModel struct {
	ID   int    `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (authorModel) TableName() string { return "author" }

type readerModel struct {
	ID   int    `gorm:"column:id;primaryKey"`
	Name string `gorm:"column:name"`
}

func (readerModel) TableName() string { return "reader" }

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
	result := toDomain(model)
	return &result, nil
}

func (bs *bookStorage) GetAll() ([]book.Book, error) {
	var models []bookModel
	if err := bs.db.Preload("Authors").Preload("Reader").Order("book.id").Find(&models).Error; err != nil {
		return nil, err
	}
	books := make([]book.Book, 0, len(models))
	for _, model := range models {
		books = append(books, toDomain(model))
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
		return tx.Model(&model).Association("Authors").Append(authorModels(authorIDs))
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
			if err := tx.Model(&model).Association("Authors").Replace(authorModels(*authorIDs)); err != nil {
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

func toDomain(model bookModel) book.Book {
	title := model.Title
	result := book.Book{
		Id:       model.ID,
		Title:    &title,
		IdReader: model.ReaderID,
		Authors:  make([]author.Author, 0, len(model.Authors)),
	}
	if model.Reader != nil {
		result.Reader = &reader.Reader{Id: model.Reader.ID, Name: model.Reader.Name}
	}
	for _, modelAuthor := range model.Authors {
		a := author.Author{Id: modelAuthor.ID, Name: modelAuthor.Name}
		result.Authors = append(result.Authors, a)
	}
	return result
}

func authorModels(ids []int) []authorModel {
	models := make([]authorModel, 0, len(ids))
	seen := make(map[int]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, authorModel{ID: id})
	}
	return models
}
