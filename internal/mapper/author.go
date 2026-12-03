package mapper

import (
	dbmodels "go-library/internal/adapters/db/models"
	authorDomain "go-library/internal/domain/author"
	authorDTO "go-library/internal/usecase/author"
)

func AuthorToDTO(author authorDomain.Author) authorDTO.AuthorResponseDTO {
	books := make([]authorDTO.BookSummaryDTO, 0, len(author.Books))
	for _, book := range author.Books {
		books = append(books, authorDTO.BookSummaryDTO{Id: book.Id, Title: book.Title})
	}
	return authorDTO.AuthorResponseDTO{Id: author.Id, Name: author.Name, Books: books}
}

func AuthorPtrToDTO(author *authorDomain.Author) *authorDTO.AuthorResponseDTO {
	if author == nil {
		return nil
	}
	return new(AuthorToDTO(*author))
}

func AuthorsToDTO(authors []authorDomain.Author) []authorDTO.AuthorResponseDTO {
	dto := make([]authorDTO.AuthorResponseDTO, 0, len(authors))
	for _, author := range authors {
		dto = append(dto, AuthorToDTO(author))
	}
	return dto
}

func AuthorModelToDomain(model dbmodels.Author) authorDomain.Author {
	result := authorDomain.Author{
		Id:    model.ID,
		Name:  model.Name,
		Books: make([]authorDomain.Book, 0, len(model.Books)),
	}
	for _, book := range model.Books {
		result.Books = append(result.Books, authorDomain.Book{Id: book.ID, Title: book.Title})
	}
	return result
}
