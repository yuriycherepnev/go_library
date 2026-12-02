// adapter - реализация репозитория

package author

import (
	"database/sql"
	"errors"
	"go-library/internal/domain"
	"go-library/internal/domain/author"
)

type authorStorage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) author.Repository {
	return &authorStorage{
		db: db,
	}
}

func (as *authorStorage) GetOne(id int) (*author.Author, error) {
	var a author.Author
	err := as.db.QueryRow("SELECT id, name FROM author WHERE id = $1", id).Scan(&a.Id, &a.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (as *authorStorage) GetAll() (authors []author.Author, err error) {
	rows, err := as.db.Query("SELECT id, name FROM author ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer func() {
		closeErr := rows.Close()
		if closeErr != nil {
			err = closeErr
		}
	}()
	for rows.Next() {
		var a author.Author
		if err = rows.Scan(&a.Id, &a.Name); err != nil {
			return nil, err
		}
		authors = append(authors, a)
	}
	return authors, nil
}

func (as *authorStorage) Create(name string) (*author.Author, error) {
	var id int
	err := as.db.QueryRow("INSERT INTO author(name) VALUES($1) RETURNING id", name).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &author.Author{Id: id, Name: name}, nil
}

func (as *authorStorage) Update(id int, name string) error {
	_, err := as.db.Exec("UPDATE author SET name = $1 WHERE id = $2", name, id)
	if err != nil {
		return err
	}
	return nil
}

func (as *authorStorage) Delete(id int) error {
	var count int
	if err := as.db.QueryRow("SELECT COUNT(*) FROM book_author WHERE author_id = $1", id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return domain.ErrAuthorHasBooks
	}
	result, err := as.db.Exec("DELETE FROM author WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
