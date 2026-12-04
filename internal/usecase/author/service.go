package author

import (
	"go-library/internal/domain"
	authorDomain "go-library/internal/domain/author"
)

type service struct {
	authorStorage authorDomain.Repository
}

func NewService(storage authorDomain.Repository) Service {
	return &service{authorStorage: storage}
}

func (s *service) GetById(id int) (*authorDomain.Author, error) {
	return s.authorStorage.GetOne(id)
}

func (s *service) GetAll() ([]authorDomain.Author, error) {
	return s.authorStorage.GetAll()
}

func (s *service) Create(request CreateAuthorDTO) (*authorDomain.Author, error) {
	return s.authorStorage.Create(request.Name)
}

func (s *service) Update(request UpdateAuthorDTO) (*authorDomain.Author, error) {
	a, err := s.authorStorage.GetOne(request.Id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, domain.ErrAuthorNotFound
	}
	if err = s.authorStorage.Update(request.Id, request.Name); err != nil {
		return nil, err
	}
	return s.authorStorage.GetOne(request.Id)
}

func (s *service) Delete(request DeleteAuthorDTO) (*authorDomain.Author, error) {
	a, err := s.authorStorage.GetOne(request.Id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, domain.ErrAuthorNotFound
	}
	if err = s.authorStorage.Delete(request.Id); err != nil {
		return nil, err
	}
	return a, nil
}
