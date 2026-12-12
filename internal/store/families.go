package store

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/acme/erp/internal/domain"
)

type FamilyInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

const familySelect = `
	SELECT f.id, f.name, f.description, COUNT(p.id), f.created_at, f.updated_at
	FROM product_families f
	LEFT JOIN products p ON p.family_id = f.id`

func (s *Store) ListProductFamilies(ctx context.Context) ([]domain.ProductFamily, error) {
	rows, err := s.db.QueryContext(ctx, familySelect+`
		GROUP BY f.id, f.name, f.description, f.created_at, f.updated_at
		ORDER BY f.name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list product families: %w", err)
	}
	defer rows.Close()

	families := []domain.ProductFamily{}
	for rows.Next() {
		family, err := scanFamily(rows)
		if err != nil {
			return nil, err
		}
		families = append(families, family)
	}
	return families, rows.Err()
}

func (s *Store) GetProductFamily(ctx context.Context, id string) (domain.ProductFamily, error) {
	family, err := scanFamily(s.db.QueryRowContext(ctx, familySelect+`
		WHERE f.id = ?
		GROUP BY f.id, f.name, f.description, f.created_at, f.updated_at`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.ProductFamily{}, ErrNotFound
		}
		return domain.ProductFamily{}, err
	}
	return family, nil
}

func (s *Store) CreateProductFamily(ctx context.Context, input FamilyInput) (domain.ProductFamily, error) {
	id := newID()
	ts := now()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO product_families (id, name, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`, id, input.Name, input.Description, ts, ts)
	if err != nil {
		return domain.ProductFamily{}, mapConstraintError(err, "create product family")
	}
	return s.GetProductFamily(ctx, id)
}

func (s *Store) UpdateProductFamily(ctx context.Context, id string, input FamilyInput) (domain.ProductFamily, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE product_families SET name = ?, description = ?, updated_at = ? WHERE id = ?`,
		input.Name, input.Description, now(), id)
	if err != nil {
		return domain.ProductFamily{}, mapConstraintError(err, "update product family")
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return domain.ProductFamily{}, err
	}
	if affected == 0 {
		return domain.ProductFamily{}, ErrNotFound
	}
	return s.GetProductFamily(ctx, id)
}

func (s *Store) DeleteProductFamily(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM product_families WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete product family: %w", err)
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

func (s *Store) CountProductFamilies(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM product_families`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count product families: %w", err)
	}
	return count, nil
}

func scanFamily(row userScanner) (domain.ProductFamily, error) {
	var family domain.ProductFamily
	err := row.Scan(&family.ID, &family.Name, &family.Description, &family.ProductCount, &family.CreatedAt, &family.UpdatedAt)
	if err != nil {
		return domain.ProductFamily{}, err
	}
	return family, nil
}
