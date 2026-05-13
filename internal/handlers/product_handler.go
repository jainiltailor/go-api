package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
	"github.com/engineermentor/go-sqlserver-api/internal/services"
	"github.com/engineermentor/go-sqlserver-api/internal/utils"
	"github.com/engineermentor/go-sqlserver-api/internal/validator"
)

// ProductHandler handles all product and category HTTP endpoints.
type ProductHandler struct {
	productSvc *services.ProductService
	validate   *validator.Validator
}

func NewProductHandler(productSvc *services.ProductService, v *validator.Validator) *ProductHandler {
	return &ProductHandler{productSvc: productSvc, validate: v}
}

// ─────────────────────────────────────────────────────────────────────────────
// GET /api/v1/products
// Query params: ?search=&category_id=&min_price=&max_price=&in_stock=&page=&limit=&sort_by=&sort_order=
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	page, limit := utils.ParsePagination(r)
	q := r.URL.Query()

	filter := models.ProductFilter{
		Search:    q.Get("search"),
		Page:      page,
		Limit:     limit,
		SortBy:    q.Get("sort_by"),
		SortOrder: q.Get("sort_order"),
	}

	// Parse optional numeric filters
	if v := q.Get("category_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			filter.CategoryID = n
		}
	}
	if v := q.Get("min_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			filter.MinPrice = f
		}
	}
	if v := q.Get("max_price"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			filter.MaxPrice = f
		}
	}
	if strings.ToLower(q.Get("in_stock")) == "true" {
		filter.InStock = true
	}

	products, total, err := h.productSvc.List(filter)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "LIST_FAILED", "Failed to fetch products")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Products retrieved successfully", products,
		utils.BuildMeta(utils.GetRequestID(r), page, limit, total))
}

// ─────────────────────────────────────────────────────────────────────────────
// GET /api/v1/products/{id}
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_ID", "ID must be a positive integer")
		return
	}

	product, err := h.productSvc.GetByID(id)
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Product not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "FETCH_FAILED", "Failed to fetch product")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Product retrieved successfully", product,
		&models.Meta{RequestID: utils.GetRequestID(r)})
}

// ─────────────────────────────────────────────────────────────────────────────
// POST /api/v1/products  (admin only)
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateProductRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Request body is not valid JSON")
		return
	}

	if errs := h.validate.Validate(req); errs != nil {
		utils.WriteValidationError(w, errs)
		return
	}

	product, err := h.productSvc.Create(&req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCategoryNotFound):
			utils.WriteError(w, http.StatusBadRequest, "INVALID_CATEGORY", err.Error())
		case errors.Is(err, services.ErrSKUAlreadyExists):
			utils.WriteError(w, http.StatusConflict, "SKU_EXISTS", err.Error())
		default:
			utils.WriteError(w, http.StatusInternalServerError, "CREATE_FAILED", "Failed to create product")
		}
		return
	}

	w.Header().Set("Location", "/api/v1/products/"+strconv.Itoa(product.ID))
	utils.WriteSuccess(w, http.StatusCreated, "Product created successfully", product,
		&models.Meta{RequestID: utils.GetRequestID(r)})
}

// ─────────────────────────────────────────────────────────────────────────────
// PATCH /api/v1/products/{id}  (admin only)
// Partial update — only provided fields are changed
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_ID", "ID must be a positive integer")
		return
	}

	var req models.UpdateProductRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "Request body is not valid JSON")
		return
	}

	if errs := h.validate.Validate(req); errs != nil {
		utils.WriteValidationError(w, errs)
		return
	}

	product, err := h.productSvc.Update(id, &req)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrProductNotFound):
			utils.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Product not found")
		case errors.Is(err, services.ErrCategoryNotFound):
			utils.WriteError(w, http.StatusBadRequest, "INVALID_CATEGORY", err.Error())
		case errors.Is(err, services.ErrSKUAlreadyExists):
			utils.WriteError(w, http.StatusConflict, "SKU_EXISTS", err.Error())
		default:
			utils.WriteError(w, http.StatusInternalServerError, "UPDATE_FAILED", "Failed to update product")
		}
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Product updated successfully", product,
		&models.Meta{RequestID: utils.GetRequestID(r)})
}

// ─────────────────────────────────────────────────────────────────────────────
// DELETE /api/v1/products/{id}  (admin only)
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "INVALID_ID", "ID must be a positive integer")
		return
	}

	if err := h.productSvc.Delete(id); err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			utils.WriteError(w, http.StatusNotFound, "NOT_FOUND", "Product not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "DELETE_FAILED", "Failed to delete product")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Product deleted successfully", nil,
		&models.Meta{RequestID: utils.GetRequestID(r)})
}

// ─────────────────────────────────────────────────────────────────────────────
// GET /api/v1/categories  (public)
// ─────────────────────────────────────────────────────────────────────────────

func (h *ProductHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.productSvc.GetCategories()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "FETCH_FAILED", "Failed to fetch categories")
		return
	}

	utils.WriteSuccess(w, http.StatusOK, "Categories retrieved successfully", categories,
		&models.Meta{RequestID: utils.GetRequestID(r), TotalCount: len(categories)})
}

// ─────────────────────────────────────────────────────────────────────────────
// Helpers
// ─────────────────────────────────────────────────────────────────────────────

// parseIDParam extracts and validates a path parameter as a positive integer.
func parseIDParam(r *http.Request, name string) (int, error) {
	raw := r.PathValue(name)
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
