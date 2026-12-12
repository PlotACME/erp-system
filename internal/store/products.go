package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/acme/erp/internal/domain"
)

const productSelect = `
	SELECT p.id, p.name, p.sku, p.description, p.category, p.family_id,
	       COALESCE(f.name, ''), p.price_cents, p.currency, p.stock, p.status,
	       p.created_at, p.updated_at
	FROM products p
	LEFT JOIN product_families f ON f.id = p.family_id`

func (s *Store) ListProducts(ctx context.Context, filter domain.ProductFilter) (domain.ProductList, error) {
	page, pageSize := normalizePage(filter.Page, filter.PageSize)
	where := []string{"1 = 1"}
	args := []any{}

	if search := strings.TrimSpace(filter.Search); search != "" {
		where = append(where, "(p.name LIKE ? OR p.sku LIKE ? OR p.description LIKE ?)")
		like := "%" + search + "%"
		args = append(args, like, like, like)
	}
	if filter.FamilyID != "" {
		where = append(where, "p.family_id = ?")
		args = append(args, filter.FamilyID)
	}
	if filter.Category != "" {
		where = append(where, "p.category = ?")
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		where = append(where, "p.status = ?")
		args = append(args, filter.Status)
	}
	clause := strings.Join(where, " AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM products p WHERE "+clause, args...).Scan(&total); err != nil {
		return domain.ProductList{}, fmt.Errorf("count products: %w", err)
	}

	query := productSelect + " WHERE " + clause + " ORDER BY p.created_at DESC, p.name COLLATE NOCASE LIMIT ? OFFSET ?"
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return domain.ProductList{}, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := []domain.Product{}
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return domain.ProductList{}, err
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return domain.ProductList{}, err
	}
	return domain.ProductList{Items: products, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *Store) GetProduct(ctx context.Context, id string) (domain.Product, error) {
	return s.scanOneProduct(s.db.QueryRowContext(ctx, productSelect+" WHERE p.id = ?", id))
}

func (s *Store) CreateProduct(ctx context.Context, input domain.ProductInput) (domain.Product, error) {
	id := newID()
	ts := now()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO products (id, name, sku, description, category, family_id, price_cents, currency, stock, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, input.Name, input.SKU, input.Description, input.Category, nullable(input.FamilyID),
		input.PriceCents, input.Currency, input.Stock, input.Status, ts, ts)
	if err != nil {
		return domain.Product{}, mapConstraintError(err, "create product")
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) UpdateProduct(ctx context.Context, id string, input domain.ProductInput) (domain.Product, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE products
		SET name = ?, sku = ?, description = ?, category = ?, family_id = ?,
		    price_cents = ?, currency = ?, stock = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		input.Name, input.SKU, input.Description, input.Category, nullable(input.FamilyID),
		input.PriceCents, input.Currency, input.Stock, input.Status, now(), id)
	if err != nil {
		return domain.Product{}, mapConstraintError(err, "update product")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return domain.Product{}, err
	}
	if affected == 0 {
		return domain.Product{}, ErrNotFound
	}
	return s.GetProduct(ctx, id)
}

func (s *Store) DeleteProduct(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CountProducts(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count products: %w", err)
	}
	return count, nil
}

func (s *Store) LowStockProducts(ctx context.Context, threshold int, limit int) ([]domain.Product, error) {
	rows, err := s.db.QueryContext(ctx, productSelect+`
		WHERE p.status = ? AND p.stock <= ?
		ORDER BY p.stock ASC, p.name COLLATE NOCASE LIMIT ?`,
		domain.StatusActive, threshold, limit)
	if err != nil {
		return nil, fmt.Errorf("list low stock products: %w", err)
	}
	defer rows.Close()

	products := []domain.Product{}
	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, rows.Err()
}

func (s *Store) scanOneProduct(row userScanner) (domain.Product, error) {
	product, err := scanProduct(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Product{}, ErrNotFound
		}
		return domain.Product{}, err
	}
	return product, nil
}

func scanProduct(row userScanner) (domain.Product, error) {
	var product domain.Product
	var familyID sql.NullString
	err := row.Scan(
		&product.ID, &product.Name, &product.SKU, &product.Description, &product.Category,
		&familyID, &product.FamilyName, &product.PriceCents, &product.Currency,
		&product.Stock, &product.Status, &product.CreatedAt, &product.UpdatedAt,
	)
	if err != nil {
		return domain.Product{}, err
	}
	if familyID.Valid {
		product.FamilyID = familyID.String
	}
	return product, nil
}

func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

func mapConstraintError(err error, action string) error {
	if strings.Contains(strings.ToLower(err.Error()), "unique constraint") {
		return ErrConflict
	}
	if strings.Contains(strings.ToLower(err.Error()), "foreign key constraint") {
		return fmt.Errorf("%w: product family not found", ErrNotFound)
	}
	return fmt.Errorf("%s: %w", action, err)
}
