package mapper

import (
	bookDomain "go-library/internal/domain/book"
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
