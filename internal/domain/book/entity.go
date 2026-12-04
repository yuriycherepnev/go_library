// entity - model

package book

import (
	"go-library/internal/domain/author"
	"go-library/internal/domain/reader"
)

type Book struct {
	Id       int             `json:"id"`
	Title    string          `json:"title"`
	IdReader *int            `json:"reader_id"`
	Authors  []author.Author `json:"authors"`
	Reader   *reader.Reader  `json:"reader,omitempty"`
}
