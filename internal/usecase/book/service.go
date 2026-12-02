// Service - useCase

package book

import (
	"go-library/internal/domain"
	authorDomain "go-library/internal/domain/author"
	bookDomain "go-library/internal/domain/book"
	readerDomain "go-library/internal/domain/reader"
)

type service struct {
	bookStorage   bookDomain.Repository
	authorStorage authorDomain.Repository
	readerStorage readerDomain.Repository
}

func NewService(
	authorStorage authorDomain.Repository,
	bookStorage bookDomain.Repository,
	readerStorage readerDomain.Repository,
) Service {
	return &service{
		bookStorage:   bookStorage,
		authorStorage: authorStorage,
		readerStorage: readerStorage,
	}
}

func (s *service) GetById(id int) (*bookDomain.Book, error) {
	book, err := s.bookStorage.GetOne(id)
	if err != nil {
		return nil, err
	}
	return book, nil
}

func (s *service) GetAll() ([]bookDomain.Book, error) {
	books, err := s.bookStorage.GetAll()
	if err != nil {
		return nil, err
	}
	return books, nil
}

func (s *service) Create(request CreateBookDTO) (*bookDomain.Book, error) {
	if err := s.ensureAuthorsExist(request.AuthorIDs); err != nil {
		return nil, err
	}

	b, err := s.bookStorage.Create(request.Title, request.AuthorIDs)
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (s *service) Update(request UpdateBookDTO) (*bookDomain.Book, error) {
	if request.AuthorIDs != nil {
		if err := s.ensureAuthorsExist(*request.AuthorIDs); err != nil {
			return nil, err
		}
	}

	b, err := s.bookStorage.GetOne(request.Id)
	if err != nil {
		return nil, err
	}

	if b == nil {
		return nil, domain.ErrBookNotFound
	}

	err = s.bookStorage.Update(request.Id, request.Title, request.AuthorIDs)
	if err != nil {
		return nil, err
	}

	return s.bookStorage.GetOne(request.Id)
}

func (s *service) ensureAuthorsExist(authorIDs []int) error {
	for _, id := range authorIDs {
		if id <= 0 {
			return domain.ErrAuthorNotFound
		}
		a, err := s.authorStorage.GetOne(id)
		if err != nil {
			return err
		}
		if a == nil {
			return domain.ErrAuthorNotFound
		}
	}
	return nil
}

func (s *service) Delete(request DeleteBookDTO) (*bookDomain.Book, error) {
	b, err := s.bookStorage.GetOne(request.Id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.ErrBookNotFound
	}

	err = s.bookStorage.Delete(request.Id)
	if err != nil {
		return nil, err
	}

	return b, nil
}

func (s *service) Borrow(request BorrowBookDTO) (*bookDomain.Book, error) {
	reader, err := s.readerStorage.GetOne(request.ReaderId)
	if err != nil {
		return nil, err
	}
	if reader == nil {
		return nil, domain.ErrReaderNotFound
	}

	b, err := s.bookStorage.GetOne(request.BookId)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.ErrBookNotFound
	}

	if b.IdReader != nil {
		return nil, domain.ErrBookTaken
	}

	err = s.bookStorage.Borrow(request.BookId, request.ReaderId)
	if err != nil {
		return nil, err
	}

	return s.bookStorage.GetOne(request.BookId)
}

func (s *service) Return(request ReturnBookDTO) (*bookDomain.Book, error) {
	b, err := s.bookStorage.GetOne(request.BookId)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, domain.ErrBookNotFound
	}

	if b.IdReader == nil {
		return nil, domain.ErrBookNotBorrowed
	}

	err = s.bookStorage.Return(request.BookId)
	if err != nil {
		return nil, err
	}

	return s.bookStorage.GetOne(request.BookId)
}
