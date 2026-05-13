package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/engineermentor/go-sqlserver-api/internal/models"
)

// ProductRepository handles all database operations for products + categories.
type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

// ─────────────────────────────────────────────────────────────────────────────
// Products
// ─────────────────────────────────────────────────────────────────────────────

// List returns a paginated, filtered list of products with total count.
//
// This is the most complex query — it builds WHERE clauses dynamically
// based on which filters are provided, and uses SQL Server's
// OFFSET/FETCH pagination syntax.
func (r *ProductRepository) List(f models.ProductFilter) ([]*models.Product, int, error) {
	// Build WHERE conditions and args dynamically
	var conditions []string
	var args []interface{}
	argIdx := 1

	conditions = append(conditions, "p.is_active = 1")

	if f.Search != "" {
		conditions = append(conditions,
			fmt.Sprintf("(p.name LIKE @p%d OR p.sku LIKE @p%d)", argIdx, argIdx))
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), "%"+f.Search+"%"))
		argIdx++
	}

	if f.CategoryID > 0 {
		conditions = append(conditions,
			fmt.Sprintf("p.category_id = @p%d", argIdx))
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), f.CategoryID))
		argIdx++
	}

	if f.MinPrice > 0 {
		conditions = append(conditions,
			fmt.Sprintf("p.price >= @p%d", argIdx))
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), f.MinPrice))
		argIdx++
	}

	if f.MaxPrice > 0 {
		conditions = append(conditions,
			fmt.Sprintf("p.price <= @p%d", argIdx))
		args = append(args, sql.Named(fmt.Sprintf("p%d", argIdx), f.MaxPrice))
		argIdx++
	}

	if f.InStock {
		conditions = append(conditions, "p.stock > 0")
	}

	where := "WHERE " + strings.Join(conditions, " AND ")

	// Validate sort column (prevent SQL injection via sort param)
	sortColumn := "p.created_at"
	switch f.SortBy {
	case "name":
		sortColumn = "p.name"
	case "price":
		sortColumn = "p.price"
	case "stock":
		sortColumn = "p.stock"
	}

	sortOrder := "DESC"
	if strings.ToUpper(f.SortOrder) == "ASC" {
		sortOrder = "ASC"
	}

	// ── Count query (for pagination meta) ─────────────────────────────────
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*)
		FROM   products p
		%s
	`, where)

	var totalCount int
	if err := r.db.QueryRowx(countQuery, args...).Scan(&totalCount); err != nil {
		return nil, 0, fmt.Errorf("ProductRepository.List count: %w", err)
	}

	// ── Data query with JOIN + pagination ─────────────────────────────────
	// SQL Server pagination syntax:
	//   ORDER BY x OFFSET n ROWS FETCH NEXT m ROWS ONLY
	// (Unlike MySQL's LIMIT/OFFSET)
	offset := (f.Page - 1) * f.Limit

	dataArgs := append(args,
		sql.Named("limit", f.Limit),
		sql.Named("offset", offset),
	)

	dataQuery := fmt.Sprintf(`
		SELECT
			p.id,
			p.name,
			p.description,
			p.price,
			p.stock,
			p.sku,
			p.category_id,
			c.name AS category_name,
			p.is_active,
			p.created_at,
			p.updated_at
		FROM   products p
		INNER JOIN categories c ON p.category_id = c.id
		%s
		ORDER BY %s %s
		OFFSET @offset ROWS
		FETCH NEXT @limit ROWS ONLY
	`, where, sortColumn, sortOrder)

	rows, err := r.db.Queryx(dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("ProductRepository.List query: %w", err)
	}
	defer rows.Close()

	products := make([]*models.Product, 0)
	for rows.Next() {
		var p models.Product
		if err := rows.StructScan(&p); err != nil {
			return nil, 0, fmt.Errorf("ProductRepository.List scan: %w", err)
		}
		products = append(products, &p)
	}

	return products, totalCount, nil
}

// GetByID returns a single product with its category name via JOIN.
func (r *ProductRepository) GetByID(id int) (*models.Product, error) {
	query := `
		SELECT
			p.id, p.name, p.description, p.price, p.stock, p.sku,
			p.category_id, c.name AS category_name,
			p.is_active, p.created_at, p.updated_at
		FROM   products p
		INNER JOIN categories c ON p.category_id = c.id
		WHERE  p.id = @id
	`

	var p models.Product
	err := r.db.QueryRowx(query, sql.Named("id", id)).StructScan(&p)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ProductRepository.GetByID: %w", err)
	}
	return &p, nil
}

// Create inserts a product and returns the created record (with generated ID).
func (r *ProductRepository) Create(req *models.CreateProductRequest) (*models.Product, error) {
	query := `
		INSERT INTO products (name, description, price, stock, sku, category_id)
		OUTPUT
			INSERTED.id, INSERTED.name, INSERTED.description, INSERTED.price,
			INSERTED.stock, INSERTED.sku, INSERTED.category_id,
			'' AS category_name,           -- populated below via GetByID
			INSERTED.is_active, INSERTED.created_at, INSERTED.updated_at
		VALUES (@name, @description, @price, @stock, @sku, @category_id)
	`

	var p models.Product
	err := r.db.QueryRowx(query,
		sql.Named("name", req.Name),
		sql.Named("description", req.Description),
		sql.Named("price", req.Price),
		sql.Named("stock", req.Stock),
		sql.Named("sku", req.SKU),
		sql.Named("category_id", req.CategoryID),
	).StructScan(&p)
	if err != nil {
		return nil, fmt.Errorf("ProductRepository.Create: %w", err)
	}

	// Re-fetch to get category_name from JOIN
	return r.GetByID(p.ID)
}

// Update applies partial updates (only non-nil fields from the request).
// This implements a proper PATCH — only provided fields are changed.
func (r *ProductRepository) Update(id int, req *models.UpdateProductRequest) (*models.Product, error) {
	// Build SET clause dynamically — only update provided fields
	var setClauses []string
	var args []interface{}

	if req.Name != nil {
		setClauses = append(setClauses, "name = @name")
		args = append(args, sql.Named("name", *req.Name))
	}
	if req.Description != nil {
		setClauses = append(setClauses, "description = @description")
		args = append(args, sql.Named("description", *req.Description))
	}
	if req.Price != nil {
		setClauses = append(setClauses, "price = @price")
		args = append(args, sql.Named("price", *req.Price))
	}
	if req.Stock != nil {
		setClauses = append(setClauses, "stock = @stock")
		args = append(args, sql.Named("stock", *req.Stock))
	}
	if req.SKU != nil {
		setClauses = append(setClauses, "sku = @sku")
		args = append(args, sql.Named("sku", *req.SKU))
	}
	if req.CategoryID != nil {
		setClauses = append(setClauses, "category_id = @category_id")
		args = append(args, sql.Named("category_id", *req.CategoryID))
	}
	if req.IsActive != nil {
		setClauses = append(setClauses, "is_active = @is_active")
		args = append(args, sql.Named("is_active", *req.IsActive))
	}

	if len(setClauses) == 0 {
		return r.GetByID(id) // Nothing to update
	}

	args = append(args, sql.Named("id", id))

	query := fmt.Sprintf(`
		UPDATE products
		SET    %s
		WHERE  id = @id
	`, strings.Join(setClauses, ", "))

	result, err := r.db.Exec(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ProductRepository.Update: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return nil, nil // Product not found
	}

	return r.GetByID(id)
}

// Delete performs a soft delete (sets is_active = 0).
// Hard delete is almost never correct in production systems.
func (r *ProductRepository) Delete(id int) error {
	result, err := r.db.Exec(
		`UPDATE products SET is_active = 0 WHERE id = @id`,
		sql.Named("id", id),
	)
	if err != nil {
		return fmt.Errorf("ProductRepository.Delete: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("product not found")
	}
	return nil
}

// SKUExists checks for SKU uniqueness before insert/update.
func (r *ProductRepository) SKUExists(sku string, excludeID int) (bool, error) {
	var count int
	err := r.db.QueryRowx(
		`SELECT COUNT(1) FROM products WHERE sku = @sku AND id != @exclude_id`,
		sql.Named("sku", sku),
		sql.Named("exclude_id", excludeID),
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("ProductRepository.SKUExists: %w", err)
	}
	return count > 0, nil
}

// ─────────────────────────────────────────────────────────────────────────────
// Categories
// ─────────────────────────────────────────────────────────────────────────────

// GetAllCategories returns every category (small table, no pagination needed).
func (r *ProductRepository) GetAllCategories() ([]*models.Category, error) {
	query := `
		SELECT id, name, slug, description, created_at
		FROM   categories
		ORDER  BY name ASC
	`

	rows, err := r.db.Queryx(query)
	if err != nil {
		return nil, fmt.Errorf("ProductRepository.GetAllCategories: %w", err)
	}
	defer rows.Close()

	categories := make([]*models.Category, 0)
	for rows.Next() {
		var c models.Category
		if err := rows.StructScan(&c); err != nil {
			return nil, fmt.Errorf("ProductRepository.GetAllCategories scan: %w", err)
		}
		categories = append(categories, &c)
	}
	return categories, nil
}

// CategoryExists validates a category_id before creating/updating a product.
func (r *ProductRepository) CategoryExists(id int) (bool, error) {
	var count int
	err := r.db.QueryRowx(
		`SELECT COUNT(1) FROM categories WHERE id = @id`,
		sql.Named("id", id),
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("ProductRepository.CategoryExists: %w", err)
	}
	return count > 0, nil
}
