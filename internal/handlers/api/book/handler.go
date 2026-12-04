package book

import (
	"database/sql"
	"errors"
	"github.com/labstack/echo/v4"
	"go-library/internal/handlers"
	"go-library/internal/mapper"
	"go-library/internal/usecase/book"
	"net/http"
	"strconv"
	"strings"
)

type handler struct {
	bookService book.Service
}

func NewHandler(service book.Service) handlers.Handler {
	return &handler{bookService: service}
}

func (h *handler) Register(router *echo.Echo) {
	router.GET("/book/:id", h.GetBookById)
	router.GET("/books", h.GetAllBooks)
	router.POST("/book", h.CreateBook)
	router.PATCH("/book/:id", h.UpdateBook)
	router.DELETE("/book/:id", h.DeleteBook)

	router.POST("/book/borrow", h.BorrowBook)
	router.POST("/book/return", h.ReturnBook)
}

func (h *handler) GetBookById(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}

	b, err := h.bookService.GetById(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return handlers.WriteError(c, http.StatusNotFound, "book not found")
		}

		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusOK, mapper.BookPtrToDTO(b))
}

func (h *handler) GetAllBooks(c echo.Context) error {
	books, err := h.bookService.GetAll()
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, mapper.BooksToDTO(books))
}

func (h *handler) CreateBook(c echo.Context) error {
	var request book.CreateBookDTO

	if err := c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}

	if request.Title == "" {
		return handlers.WriteError(c, http.StatusBadRequest, "title is required")
	}

	if len(request.AuthorIDs) == 0 {
		return handlers.WriteError(c, http.StatusBadRequest, "author_ids must contain at least one author id")
	}
	for _, authorID := range request.AuthorIDs {
		if authorID <= 0 {
			return handlers.WriteError(c, http.StatusBadRequest, "author_ids must contain positive ids")
		}
	}

	b, err := h.bookService.Create(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusCreated, mapper.BookPtrToDTO(b))
}

func (h *handler) UpdateBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}

	var request book.UpdateBookDTO

	if err = c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}

	request.Id = id
	request.Title = strings.TrimSpace(request.Title)

	if request.Title == "" {
		return handlers.WriteError(c, http.StatusBadRequest, "title is required")
	}
	if request.AuthorIDs != nil {
		for _, authorID := range *request.AuthorIDs {
			if authorID <= 0 {
				return handlers.WriteError(c, http.StatusBadRequest, "author_ids must contain positive ids")
			}
		}
	}

	b, err := h.bookService.Update(request)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return handlers.WriteError(c, http.StatusNotFound, "book not found")
		}

		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusOK, mapper.BookPtrToDTO(b))
}

func (h *handler) DeleteBook(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}

	request := book.DeleteBookDTO{
		Id: id,
	}

	b, err := h.bookService.Delete(request)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return handlers.WriteError(c, http.StatusNotFound, "book not found")
		}

		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusOK, mapper.BookPtrToDTO(b))
}

func (h *handler) BorrowBook(c echo.Context) error {
	var request book.BorrowBookDTO

	if err := c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}

	b, err := h.bookService.Borrow(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusOK, mapper.BookPtrToDTO(b))
}

func (h *handler) ReturnBook(c echo.Context) error {
	var request book.ReturnBookDTO

	if err := c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}

	b, err := h.bookService.Return(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}

	return handlers.WriteJSON(c, http.StatusOK, mapper.BookPtrToDTO(b))
}
