package mapper

import (
	dbmodels "go-library/internal/adapters/db/models"
	authorDomain "go-library/internal/domain/author"
	bookDomain "go-library/internal/domain/book"
	readerDomain "go-library/internal/domain/reader"
	bookDTO "go-library/internal/usecase/book"
)

func BookToDTO(book bookDomain.Book) bookDTO.BookResponseDTO {
	authors := make([]bookDTO.AuthorSummaryDTO, 0, len(book.Authors))
	for _, author := range book.Authors {
		authors = append(authors, bookDTO.AuthorSummaryDTO{Id: author.Id, Name: author.Name})
	}

	result := bookDTO.BookResponseDTO{
		Id:       book.Id,
		Title:    book.Title,
		ReaderID: book.IdReader,
		Authors:  authors,
	}
	if book.Reader != nil {
		result.Reader = &bookDTO.ReaderSummaryDTO{Id: book.Reader.Id, Name: book.Reader.Name}
	}
	return result
}

func BookPtrToDTO(book *bookDomain.Book) *bookDTO.BookResponseDTO {
	if book == nil {
		return nil
	}
	return new(BookToDTO(*book))
}

func BooksToDTO(books []bookDomain.Book) []bookDTO.BookResponseDTO {
	dto := make([]bookDTO.BookResponseDTO, 0, len(books))
	for _, book := range books {
		dto = append(dto, BookToDTO(book))
	}
	return dto
}

func BookModelToDomain(model dbmodels.Book) bookDomain.Book {
	result := bookDomain.Book{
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

func AuthorModels(ids []int) []dbmodels.Author {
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
