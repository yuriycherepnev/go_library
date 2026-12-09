package reader

import (
	"database/sql"
	dbmodels "go-library/internal/adapters/db"
	"go-library/internal/domain/reader"

	"gorm.io/gorm"
)

type readerStorage struct {
	db *gorm.DB
}

func NewStorage(db *gorm.DB) reader.Repository {
	return &readerStorage{db: db}
}

func (s *readerStorage) GetOne(id int) (*reader.Reader, error) {
	var model dbmodels.Reader
	err := s.db.First(&model, id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &reader.Reader{Id: model.ID, Name: model.Name}, nil
}

func (s *readerStorage) GetAll() ([]reader.Reader, error) {
	var models []dbmodels.Reader
	if err := s.db.Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	readers := make([]reader.Reader, 0, len(models))
	for _, model := range models {
		readers = append(readers, reader.Reader{Id: model.ID, Name: model.Name})
	}
	return readers, nil
}

func (s *readerStorage) Create(name string) (*reader.Reader, error) {
	model := dbmodels.Reader{Name: name}
	if err := s.db.Create(&model).Error; err != nil {
		return nil, err
	}
	return &reader.Reader{Id: model.ID, Name: model.Name}, nil
}

func (s *readerStorage) Update(id int, name string) error {
	result := s.db.Model(&dbmodels.Reader{}).Where("id = ?", id).Update("name", name)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *readerStorage) Delete(id int) error {
	result := s.db.Delete(&dbmodels.Reader{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
