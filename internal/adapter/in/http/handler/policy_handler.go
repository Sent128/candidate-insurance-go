package handler

import (
	"net/http"

	"github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/dto"
	apphttp "github.com/Sent128/candidate-insurance-go.git/internal/adapter/in/http/response"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/domain"
	"github.com/Sent128/candidate-insurance-go.git/internal/core/service"
	"github.com/gin-gonic/gin"
)

type PolicyHandler struct {
	svc *service.PolicyService
}

func NewPolicyHandler(svc *service.PolicyService) *PolicyHandler {
	return &PolicyHandler{svc: svc}
}

func (h *PolicyHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/policies", h.Create)
	rg.GET("/policies", h.List)
	rg.GET("/policies/:id", h.GetByID)
	rg.PUT("/policies/:id", h.Update)
	rg.DELETE("/policies/:id", h.Delete)
	rg.POST("/policies/:id/activate", h.Activate)
	rg.POST("/policies/:id/cancel", h.Cancel)
}

// Create godoc
// @Summary      Create policy
// @Tags         policies
// @Accept       json
// @Produce      json
// @Param        request body dto.CreatePolicyRequest true "Create policy request"
// @Success      201 {object} dto.PolicyResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies [post]
func (h *PolicyHandler) Create(c *gin.Context) {
	var req dto.CreatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), toCreatePolicyInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, toPolicyResponse(*res))
}

// List godoc
// @Summary      List policies
// @Tags         policies
// @Produce      json
// @Param        page query int false "Page number"
// @Param        pageSize query int false "Page size"
// @Param        search query string false "Search by policy number"
// @Param        customerId query string false "Filter by customer ID"
// @Param        productType query string false "Filter by product type"
// @Param        status query string false "Filter by status"
// @Success      200 {object} dto.PolicyListResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies [get]
func (h *PolicyHandler) List(c *gin.Context) {
	var filter dto.PolicyListFilterRequest
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.List(c.Request.Context(), service.PolicyListFilterInput{
		Page: filter.Page, PageSize: filter.PageSize, Search: filter.Search,
		CustomerID: filter.CustomerID, ProductType: filter.ProductType, Status: filter.Status,
	})
	if err != nil {
		c.Error(err)
		return
	}
	out := dto.PolicyListResponse{Page: res.Page, PageSize: res.PageSize, TotalItems: res.TotalItems, TotalPages: res.TotalPages, Items: make([]dto.PolicyResponse, 0, len(res.Items))}
	for _, it := range res.Items {
		out.Items = append(out.Items, toPolicyResponse(it))
	}
	c.JSON(http.StatusOK, out)
}

// GetByID godoc
// @Summary      Get policy by ID
// @Tags         policies
// @Produce      json
// @Param        id path string true "Policy ID (UUID)"
// @Success      200 {object} dto.PolicyResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies/{id} [get]
func (h *PolicyHandler) GetByID(c *gin.Context) {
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
	c.JSON(http.StatusOK, toPolicyResponse(*res))
}

// Update godoc
// @Summary      Update policy (Draft only)
// @Tags         policies
// @Accept       json
// @Produce      json
// @Param        id path string true "Policy ID (UUID)"
// @Param        request body dto.UpdatePolicyRequest true "Update policy request"
// @Success      200 {object} dto.PolicyResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies/{id} [put]
func (h *PolicyHandler) Update(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	var req dto.UpdatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.Update(c.Request.Context(), id, toCreatePolicyInput(req))
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toPolicyResponse(*res))
}

// Delete godoc
// @Summary      Delete policy (Draft only, soft delete)
// @Tags         policies
// @Param        id path string true "Policy ID (UUID)"
// @Success      204
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies/{id} [delete]
func (h *PolicyHandler) Delete(c *gin.Context) {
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

// Activate godoc
// @Summary      Activate policy (Draft -> Active)
// @Tags         policies
// @Produce      json
// @Param        id path string true "Policy ID (UUID)"
// @Success      200 {object} dto.PolicyResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies/{id}/activate [post]
func (h *PolicyHandler) Activate(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	res, err := h.svc.Activate(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toPolicyResponse(*res))
}

// Cancel godoc
// @Summary      Cancel policy (Draft/Active -> Cancelled)
// @Tags         policies
// @Accept       json
// @Produce      json
// @Param        id path string true "Policy ID (UUID)"
// @Param        request body dto.CancelPolicyRequest true "Cancel policy request"
// @Success      200 {object} dto.PolicyResponse
// @Failure      400 {object} apphttp.ProblemDetails
// @Failure      404 {object} apphttp.ProblemDetails
// @Failure      409 {object} apphttp.ProblemDetails
// @Failure      500 {object} apphttp.ProblemDetails
// @Router       /policies/{id}/cancel [post]
func (h *PolicyHandler) Cancel(c *gin.Context) {
	id, err := parseUUID(c.Param("id"))
	if err != nil {
		c.Error(err)
		return
	}
	var req dto.CancelPolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(domain.Validation("validation failed", validationErrors(err)))
		return
	}
	res, err := h.svc.Cancel(c.Request.Context(), id, service.CancelPolicyInput{Reason: req.Reason})
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, toPolicyResponse(*res))
}

func toCreatePolicyInput(req dto.CreatePolicyRequest) service.CreatePolicyInput {
	return service.CreatePolicyInput{CustomerID: req.CustomerID, ProductType: req.ProductType, SumInsured: req.SumInsured, Premium: req.Premium, StartDate: req.StartDate, EndDate: req.EndDate}
}

func toPolicyResponse(out service.PolicyOutput) dto.PolicyResponse {
	return dto.PolicyResponse{ID: out.ID, PolicyNumber: out.PolicyNumber, CustomerID: out.CustomerID, ProductType: out.ProductType, SumInsured: out.SumInsured, Premium: out.Premium, StartDate: out.StartDate, EndDate: out.EndDate, Status: out.Status, CancelReason: out.CancelReason, CreatedAt: out.CreatedAt, UpdatedAt: out.UpdatedAt}
}

var _policyProblemDetails = apphttp.ProblemDetails{}
