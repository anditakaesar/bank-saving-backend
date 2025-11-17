package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"anditakaesar.com/bank-saving-system/internal/errs"
	"anditakaesar.com/bank-saving-system/internal/http/dto"
	"anditakaesar.com/bank-saving-system/internal/params"
	"anditakaesar.com/bank-saving-system/internal/service"
	"github.com/labstack/echo/v4"
)

type DepositTypeHandler struct {
	depositTypeService service.DepositTypeService
}

func NewDepositTypeHandler(depositTypeSvc service.DepositTypeService) *DepositTypeHandler {
	return &DepositTypeHandler{depositTypeService: depositTypeSvc}
}

func (h *DepositTypeHandler) ListDepositTypes(c echo.Context) error {
	var req dto.ListDepositTypesParam

	err := req.Parse(c.QueryParam("page"), c.QueryParam("size"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: err.Error(),
		})
	}

	depositTypes, err := h.depositTypeService.ListDepositTypes(c.Request().Context(), req.Page, req.Size)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
			Body:    nil,
			Message: "failed to fetch deposit types",
		})
	}

	items := make([]dto.DepositTypeItem, 0, len(depositTypes))
	for _, depT := range depositTypes {
		items = append(items, dto.DepositTypeItem{
			ID:                 depT.ID,
			Name:               depT.Name,
			AnnualInterestRate: depT.AnnualInterestRate,
		})
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.ListDepositTypesResponse]{
		Body: dto.ListDepositTypesResponse{
			List: items,
		},
		Message: "success",
	})
}

func (h *DepositTypeHandler) CreateDepositType(c echo.Context) error {
	var req dto.CreateDepositTypeRequest

	err := c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	depositType, err := h.depositTypeService.CreateDepositType(c.Request().Context(), req.Name, req.AnnualInterestRate)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrDepositTypeNameExists):
			return c.JSON(http.StatusConflict, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeNameExists.Error(),
			})
		case errors.Is(err, errs.ErrDepositTypeInvalidName):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeInvalidName.Error(),
			})
		case errors.Is(err, errs.ErrDepositTypeInvalidInterestRate):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeInvalidInterestRate.Error(),
			})
		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to create deposit type",
			})
		}
	}

	return c.JSON(http.StatusCreated, dto.ApiResponse[dto.DepositTypeItem]{
		Body: dto.DepositTypeItem{
			ID:                 depositType.ID,
			Name:               depositType.Name,
			AnnualInterestRate: depositType.AnnualInterestRate,
		},
		Message: "success",
	})
}

func (h *DepositTypeHandler) UpdateDepositType(c echo.Context) error {
	ctx := c.Request().Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid deposit type id",
		})
	}

	var req dto.UpdateDepositTypeRequest

	err = c.Bind(&req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid request body",
		})
	}

	depositType, err := h.depositTypeService.UpdateDepositType(ctx, params.UpdateDepositTypeParam{
		ID:                 id,
		Name:               req.Name,
		AnnualInterestRate: req.AnnualInterestRate,
	})
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrDepositTypeNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeNotFoundOrDeleted.Error(),
			})
		case errors.Is(err, errs.ErrDepositTypeNameExists):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeNameExists.Error(),
			})
		case errors.Is(err, errs.ErrDepositTypeInvalidInterestRate):
			return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeInvalidInterestRate.Error(),
			})
		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to update deposit type",
			})
		}
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.DepositTypeItem]{
		Body: dto.DepositTypeItem{
			ID:                 depositType.ID,
			Name:               depositType.Name,
			AnnualInterestRate: depositType.AnnualInterestRate,
		},
		Message: "success",
	})
}

func (h *DepositTypeHandler) DeleteDepositType(c echo.Context) error {
	ctx := c.Request().Context()

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ApiResponse[any]{
			Message: "invalid deposit type id",
		})
	}

	depositType, err := h.depositTypeService.DeleteDepositType(ctx, id)
	if err != nil {
		switch {
		case errors.Is(err, errs.ErrDepositTypeNotFoundOrDeleted):
			return c.JSON(http.StatusNotFound, dto.ApiResponse[any]{
				Message: errs.ErrDepositTypeNotFoundOrDeleted.Error(),
			})
		default:
			return c.JSON(http.StatusInternalServerError, dto.ApiResponse[any]{
				Message: "failed to delete deposit type",
			})
		}
	}

	return c.JSON(http.StatusOK, dto.ApiResponse[dto.DepositTypeItem]{
		Body: dto.DepositTypeItem{
			ID:                 depositType.ID,
			Name:               depositType.Name,
			AnnualInterestRate: depositType.AnnualInterestRate,
		},
		Message: "success",
	})
}
