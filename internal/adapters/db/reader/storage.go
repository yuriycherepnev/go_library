// adapter - реализация репозитория

package reader

import (
	"database/sql"
	"errors"
	"go-library/internal/domain"
	"go-library/internal/domain/reader"
)

type readerStorage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) reader.Repository {
	return &readerStorage{
		db: db,
	}
}

func (s *readerStorage) GetOne(id int) (*reader.Reader, error) {
	var r reader.Reader
	err := s.db.QueryRow("SELECT id, name FROM reader WHERE id = $1", id).Scan(&r.Id, &r.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *readerStorage) GetAll() ([]reader.Reader, error) {
	rows, err := s.db.Query("SELECT id, name FROM reader ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readers []reader.Reader
	for rows.Next() {
		var r reader.Reader
		if err := rows.Scan(&r.Id, &r.Name); err != nil {
			return nil, err
		}
		readers = append(readers, r)
	}
	return readers, nil
}

func (s *readerStorage) Create(name string) (*reader.Reader, error) {
	var id int
	err := s.db.QueryRow("INSERT INTO reader(name) VALUES($1) RETURNING id", name).Scan(&id)
	if err != nil {
		return nil, err
	}
	r := &reader.Reader{Id: id, Name: name}
	return r, nil
}

func (s *readerStorage) Update(id int, name string) error {
	result, err := s.db.Exec("UPDATE reader SET name = $1 WHERE id = $2", name, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *readerStorage) Delete(id int) error {
	var count int
	s.db.QueryRow("SELECT COUNT(*) FROM book WHERE id_reader = $1", id).Scan(&count)
	if count > 0 {
		return domain.ErrReaderHasBooks
	}
	result, err := s.db.Exec("DELETE FROM reader WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
