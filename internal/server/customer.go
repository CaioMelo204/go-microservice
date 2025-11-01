package server

import (
	"microservice/internal/dberrors"
	"microservice/internal/models"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *EchoServer) GetAllCustomers(ctx echo.Context) error {
	customers, err := s.DB.GetAllCustomers(ctx.Request().Context())

	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return ctx.JSON(http.StatusOK, customers)
}

func (s *EchoServer) FindOneCustomer(ctx echo.Context) error {
	id := ctx.Param("id")
	customer, err := s.DB.GetOneCustomer(ctx.Request().Context(), id)
	if err != nil {
		switch err.(type) {
		case *dberrors.NotFound:
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	return ctx.JSON(http.StatusOK, customer)
}

func (s *EchoServer) CreateCustomer(ctx echo.Context) error {
	customer := new(models.Customer)
	if err := ctx.Bind(customer); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	customer, err := s.DB.CreateCustomer(ctx.Request().Context(), customer)
	if err != nil {
		switch err.(type) {
		case *dberrors.ConflictError:
			return echo.NewHTTPError(http.StatusConflict, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
		}
	}
	return ctx.JSON(http.StatusCreated, customer)
}

func (s *EchoServer) UpdateCustomer(ctx echo.Context) error {
	id := ctx.Param("id")
	customer := new(models.Customer)
	if err := ctx.Bind(customer); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	customer.CustomerId = id
	customer, err := s.DB.UpdateCustomer(ctx.Request().Context(), customer)
	if err != nil {
		switch err.(type) {
		case *dberrors.NotFound:
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		}
	}
	return ctx.JSON(http.StatusOK, customer)
}

func (s *EchoServer) DeleteCustomer(ctx echo.Context) error {
	id := ctx.Param("id")
	if err := s.DB.DeleteCustomer(ctx.Request().Context(), id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return ctx.NoContent(http.StatusNoContent)
}
