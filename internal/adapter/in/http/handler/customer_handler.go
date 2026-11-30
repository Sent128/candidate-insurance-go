package handler

import (
	"errors"
	"net/http"

	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/dto"
	apphttp "github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/response"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	svc *service.CustomerService
}

func NewCustomerHandler(svc *service.CustomerService) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

func (h *CustomerHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/customers", h.Create)
	rg.GET("/customers", h.List)
	rg.GET("/customers/:id", h.GetByID)
	rg.PUT("/customers/:id", h.Update)
	rg.DELETE("/customers/:id", h.Delete)
}

// Create godoc
// @Summary      Create customer
// @Description  Create a new customer
// @Tags         customers
// @Accept       json
// @Produce      json
// @Param        request body dto.CreateCustomerRequest true "Create customer request"
// @Success      201 {object} dto.CustomerResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /customers [post]
func (h *CustomerHandler) Create(c *gin.Context) {
	var req dto.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), toCreateCustomerInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toCustomerResponse(*res))
}

// List godoc
// @Summary      List customers
// @Tags         customers
// @Produce      json
// @Param        page query int false "Page number"
// @Param        pageSize query int false "Page size"
// @Param        search query string false "Search by name/email/nationalId"
// @Success      200 {object} dto.CustomerListResponse
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /customers [get]
func (h *CustomerHandler) List(c *gin.Context) {
	var filter dto.ListFilterRequest
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.List(c.Request.Context(), service.ListFilterInput{Page: filter.Page, PageSize: filter.PageSize, Search: filter.Search})
	if err != nil {
		c.Error(err)
		return
	}
	out := dto.CustomerListResponse{Page: res.Page, PageSize: res.PageSize, TotalItems: res.TotalItems, TotalPages: res.TotalPages, Items: make([]dto.CustomerResponse, 0, len(res.Items))}
	for _, it := range res.Items {
		out.Items = append(out.Items, toCustomerResponse(it))
	}
	c.JSON(http.StatusOK, out)
}

// GetByID godoc
// @Summary      Get customer by ID
// @Tags         customers
// @Produce      json
// @Param        id path string true "Customer ID (UUID)"
// @Success      200 {object} dto.CustomerResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /customers/{id} [get]
func (h *CustomerHandler) GetByID(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	res, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toCustomerResponse(*res))
}

// Update godoc
// @Summary      Update customer
// @Tags         customers
// @Accept       json
// @Produce      json
// @Param        id path string true "Customer ID (UUID)"
// @Param        request body dto.UpdateCustomerRequest true "Update customer request"
// @Success      200 {object} dto.CustomerResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /customers/{id} [put]
func (h *CustomerHandler) Update(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	var req dto.UpdateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.Update(c.Request.Context(), id, toCreateCustomerInput(dto.CreateCustomerRequest(req)))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toCustomerResponse(*res))
}

// Delete godoc
// @Summary      Delete customer (soft delete)
// @Tags         customers
// @Param        id path string true "Customer ID (UUID)"
// @Success      204
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /customers/{id} [delete]
func (h *CustomerHandler) Delete(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, domain.Validation("validation failed", map[string][]string{"id": {"invalid uuid"}})
	}
	return id, nil
}

func validationErrors(err error) map[string][]string {
	out := map[string][]string{}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			field := fe.Field()
			out[field] = append(out[field], fe.Tag())
		}
		return out
	}
	out["body"] = []string{"invalid request body"}
	return out
}

func toCreateCustomerInput(req dto.CreateCustomerRequest) service.CreateCustomerInput {
	return service.CreateCustomerInput{NationalID: req.NationalID, FirstName: req.FirstName, LastName: req.LastName, DateOfBirth: req.DateOfBirth, Email: req.Email, Phone: req.Phone}
}

func toCustomerResponse(out service.CustomerOutput) dto.CustomerResponse {
	return dto.CustomerResponse{ID: out.ID, NationalID: out.NationalID, FirstName: out.FirstName, LastName: out.LastName, DateOfBirth: out.DateOfBirth, Email: out.Email, Phone: out.Phone, CreatedAt: out.CreatedAt, UpdatedAt: out.UpdatedAt}
}

var _ = apphttp.ProblemDetails{} // referenced by swag annotations
