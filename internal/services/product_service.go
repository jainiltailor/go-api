package services

import (
	"fmt"
	"strings"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
	"github.com/engineermentor/go-sqlserver-api/internal/repository"
)

// ProductService contains all business rules for products and categories.
// Handlers call this service — never the repository directly.
type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

// List returns paginated products after applying filter validation.
func (s *ProductService) List(f models.ProductFilter) ([]*models.Product, int, error) {
	// Sanitize sort parameters to prevent SQL injection
	validSortFields := map[string]bool{
		"name": true, "price": true, "stock": true, "created_at": true,
	}
	if !validSortFields[f.SortBy] {
		f.SortBy = "created_at"
	}
	if strings.ToUpper(f.SortOrder) != "ASC" {
		f.SortOrder = "DESC"
	}

	// Pagination defaults
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 10
	}

	products, total, err := s.repo.List(f)
	if err != nil {
		return nil, 0, fmt.Errorf("ProductService.List: %w", err)
	}
	return products, total, nil
}

// GetByID returns a product or ErrProductNotFound.
func (s *ProductService) GetByID(id int) (*models.Product, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("ProductService.GetByID: %w", err)
	}
	if product == nil {
		return nil, ErrProductNotFound
	}
	return product, nil
}

// Create validates business rules and creates a product.
func (s *ProductService) Create(req *models.CreateProductRequest) (*models.Product, error) {
	// Rule 1: Category must exist
	catExists, err := s.repo.CategoryExists(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("ProductService.Create: %w", err)
	}
	if !catExists {
		return nil, ErrCategoryNotFound
	}

	// Rule 2: SKU must be globally unique
	skuExists, err := s.repo.SKUExists(req.SKU, 0)
	if err != nil {
		return nil, fmt.Errorf("ProductService.Create: %w", err)
	}
	if skuExists {
		return nil, ErrSKUAlreadyExists
	}

	product, err := s.repo.Create(req)
	if err != nil {
		return nil, fmt.Errorf("ProductService.Create: %w", err)
	}
	return product, nil
}

// Update applies partial updates with business rule validation.
func (s *ProductService) Update(id int, req *models.UpdateProductRequest) (*models.Product, error) {
	if id <= 0 {
		return nil, ErrInvalidID
	}

	// Verify product exists
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("ProductService.Update: %w", err)
	}
	if existing == nil {
		return nil, ErrProductNotFound
	}

	// Validate category if being updated
	if req.CategoryID != nil {
		catExists, err := s.repo.CategoryExists(*req.CategoryID)
		if err != nil {
			return nil, fmt.Errorf("ProductService.Update: %w", err)
		}
		if !catExists {
			return nil, ErrCategoryNotFound
		}
	}

	// Validate SKU uniqueness if being updated
	if req.SKU != nil {
		skuExists, err := s.repo.SKUExists(*req.SKU, id) // exclude current product
		if err != nil {
			return nil, fmt.Errorf("ProductService.Update: %w", err)
		}
		if skuExists {
			return nil, ErrSKUAlreadyExists
		}
	}

	updated, err := s.repo.Update(id, req)
	if err != nil {
		return nil, fmt.Errorf("ProductService.Update: %w", err)
	}
	return updated, nil
}

// Delete soft-deletes a product.
func (s *ProductService) Delete(id int) error {
	if id <= 0 {
		return ErrInvalidID
	}

	if err := s.repo.Delete(id); err != nil {
		if err.Error() == "product not found" {
			return ErrProductNotFound
		}
		return fmt.Errorf("ProductService.Delete: %w", err)
	}
	return nil
}

// GetCategories returns all product categories.
func (s *ProductService) GetCategories() ([]*models.Category, error) {
	cats, err := s.repo.GetAllCategories()
	if err != nil {
		return nil, fmt.Errorf("ProductService.GetCategories: %w", err)
	}
	return cats, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Sentinel errors
// ─────────────────────────────────────────────────────────────────────────────

var (
	ErrProductNotFound = fmt.Errorf("product not found")
	ErrCategoryNotFound = fmt.Errorf("category not found")
	ErrSKUAlreadyExists = fmt.Errorf("SKU is already in use")
	ErrInvalidID        = fmt.Errorf("invalid ID")
)
