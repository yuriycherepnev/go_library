// adapter - реализация репозитория

package book

import (
	"database/sql"
	"go-library/internal/domain/author"
	"go-library/internal/domain/book"
	"go-library/internal/domain/reader"
)

type bookStorage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) book.Repository {
	return &bookStorage{db: db}
}

const selectBooks = `
	SELECT b.id, b.title, b.reader_id,
	       a.id, a.name,
	       r.name
	FROM book b
	LEFT JOIN book_author ba ON ba.book_id = b.id
	LEFT JOIN author a ON a.id = ba.author_id
	LEFT JOIN reader r ON r.id = b.reader_id
`

func (bs *bookStorage) GetOne(id int) (*book.Book, error) {
	books, err := bs.getBooks(selectBooks+" WHERE b.id = $1 ORDER BY a.id", id)
	if err != nil {
		return nil, err
	}
	if len(books) == 0 {
		return nil, nil
	}
	return &books[0], nil
}

func (bs *bookStorage) GetAll() ([]book.Book, error) {
	return bs.getBooks(selectBooks + " ORDER BY b.id, a.id")
}

func (bs *bookStorage) getBooks(query string, args ...any) ([]book.Book, error) {
	rows, err := bs.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := make([]book.Book, 0)
	bookIndexes := make(map[int]int)
	for rows.Next() {
		var id int
		var title string
		var readerID, authorID sql.NullInt64
		var authorName, readerName sql.NullString
		if err := rows.Scan(&id, &title, &readerID, &authorID, &authorName, &readerName); err != nil {
			return nil, err
		}

		index, exists := bookIndexes[id]
		if !exists {
			b := book.Book{Id: id, Title: &title}
			if readerID.Valid {
				id := int(readerID.Int64)
				b.IdReader = &id
				b.Reader = &reader.Reader{Id: id, Name: readerName.String}
			}
			books = append(books, b)
			index = len(books) - 1
			bookIndexes[id] = index
		}

		if authorID.Valid {
			a := author.Author{Id: int(authorID.Int64), Name: authorName.String}
			books[index].Authors = append(books[index].Authors, a)
			if books[index].Author == nil {
				books[index].Author = &a
				id := a.Id
				books[index].IdAuthor = &id
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, nil
}

func (bs *bookStorage) Create(title string, idAuthor int) (*book.Book, error) {
	tx, err := bs.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var id int
	if err := tx.QueryRow("INSERT INTO book (title) VALUES ($1) RETURNING id", title).Scan(&id); err != nil {
		return nil, err
	}
	if _, err := tx.Exec("INSERT INTO book_author (book_id, author_id) VALUES ($1, $2)", id, idAuthor); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return bs.GetOne(id)
}

func (bs *bookStorage) Update(id int, title string, idAuthor *int) error {
	tx, err := bs.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	result, err := tx.Exec("UPDATE book SET title = $1 WHERE id = $2", title, id)
	if err != nil {
		return err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return err
	} else if affected == 0 {
		return sql.ErrNoRows
	}

	if idAuthor != nil {
		if _, err := tx.Exec("DELETE FROM book_author WHERE book_id = $1", id); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO book_author (book_id, author_id) VALUES ($1, $2)", id, *idAuthor); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (bs *bookStorage) Delete(id int) error {
	tx, err := bs.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM book_author WHERE book_id = $1", id); err != nil {
		return err
	}
	result, err := tx.Exec("DELETE FROM book WHERE id = $1", id)
	if err != nil {
		return err
	}
	if affected, err := result.RowsAffected(); err != nil {
		return err
	} else if affected == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

func (bs *bookStorage) Borrow(bookID int, readerID int) error {
	result, err := bs.db.Exec("UPDATE book SET reader_id = $1 WHERE id = $2", readerID, bookID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (bs *bookStorage) Return(bookID int) error {
	result, err := bs.db.Exec("UPDATE book SET reader_id = NULL WHERE id = $1", bookID)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
