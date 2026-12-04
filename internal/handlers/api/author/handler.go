package author

import (
	"github.com/labstack/echo/v4"
	"go-library/internal/handlers"
	"go-library/internal/mapper"
	"go-library/internal/usecase/author"
	"net/http"
	"strconv"
	"strings"
)

type handler struct {
	authorService author.Service
}

func NewHandler(service author.Service) handlers.Handler {
	return &handler{authorService: service}
}

func (h *handler) Register(router *echo.Echo) {
	router.GET("/author/:id", h.GetAuthorByID)
	router.GET("/authors", h.GetAuthors)
	router.POST("/author", h.CreateAuthor)
	router.PATCH("/author/:id", h.UpdateAuthor)
	router.DELETE("/author/:id", h.DeleteAuthor)
}

func (h *handler) GetAuthors(c echo.Context) error {
	authors, err := h.authorService.GetAll()
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, mapper.AuthorsToDTO(authors))
}

func (h *handler) GetAuthorByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	a, err := h.authorService.GetById(id)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, mapper.AuthorPtrToDTO(a))
}

func (h *handler) CreateAuthor(c echo.Context) error {
	var request author.CreateAuthorDTO
	if err := c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}
	a, err := h.authorService.Create(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusCreated, mapper.AuthorPtrToDTO(a))
}

func (h *handler) UpdateAuthor(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	var request author.UpdateAuthorDTO
	if err = c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}
	request.Id = id
	request.Name = strings.TrimSpace(request.Name)
	a, err := h.authorService.Update(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, mapper.AuthorPtrToDTO(a))
}

func (h *handler) DeleteAuthor(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	request := author.DeleteAuthorDTO{Id: id}
	a, err := h.authorService.Delete(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, mapper.AuthorPtrToDTO(a))
}
