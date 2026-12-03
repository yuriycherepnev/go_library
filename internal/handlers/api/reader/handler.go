package reader

import (
	"github.com/labstack/echo/v4"
	"go-library/internal/handlers"
	"go-library/internal/usecase/reader"
	"net/http"
	"strconv"
	"strings"
)

type handler struct {
	readerService reader.Service
}

func NewHandler(service reader.Service) handlers.Handler {
	return &handler{readerService: service}
}

func (h *handler) Register(router *echo.Echo) {
	router.GET("/reader/:id", h.GetReaderByID)
	router.GET("/readers", h.GetReader)
	router.POST("/reader", h.CreateReader)
	router.PATCH("/reader/:id", h.UpdateReader)
	router.DELETE("/reader/:id", h.DeleteReader)
}

func (h *handler) GetReader(c echo.Context) error {
	readers, err := h.readerService.GetAll()
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, readers)
}

func (h *handler) GetReaderByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	a, err := h.readerService.GetById(id)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, a)
}

func (h *handler) CreateReader(c echo.Context) error {
	var request reader.CreateReaderDTO
	if err := c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}
	a, err := h.readerService.Create(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusCreated, a)
}

func (h *handler) UpdateReader(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	var request reader.UpdateReaderDTO
	if err = c.Bind(&request); err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid request body")
	}
	request.Id = id
	request.Name = strings.TrimSpace(request.Name)
	a, err := h.readerService.Update(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, a)
}

func (h *handler) DeleteReader(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, "invalid id")
	}
	request := reader.DeleteReaderDTO{Id: id}
	a, err := h.readerService.Delete(request)
	if err != nil {
		return handlers.WriteError(c, http.StatusBadRequest, err.Error())
	}
	return handlers.WriteJSON(c, http.StatusOK, a)
}
