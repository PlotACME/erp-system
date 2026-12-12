package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/acme/erp/internal/domain"
)

const orderSelect = `
	SELECT id, order_number, customer_name, customer_email, status, notes,
	       total_cents, currency, created_at, updated_at
	FROM orders`

func (s *Store) ListOrders(ctx context.Context, limit int) ([]domain.Order, error) {
	if limit < 1 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, orderSelect+` ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	orders := []domain.Order{}
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range orders {
		items, err := s.orderItems(ctx, orders[i].ID)
		if err != nil {
			return nil, err
		}
		orders[i].Items = items
	}
	return orders, nil
}

func (s *Store) GetOrder(ctx context.Context, id string) (domain.Order, error) {
	order, err := scanOrder(s.db.QueryRowContext(ctx, orderSelect+` WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.Order{}, ErrNotFound
		}
		return domain.Order{}, err
	}
	items, err := s.orderItems(ctx, id)
	if err != nil {
		return domain.Order{}, err
	}
	order.Items = items
	return order, nil
}

func (s *Store) CreateOrder(ctx context.Context, input domain.OrderInput) (domain.Order, error) {
	if len(input.Items) == 0 {
		return domain.Order{}, fmt.Errorf("%w: order needs at least one item", ErrConflict)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	type line struct {
		product domain.Product
		qty     int
	}
	lines := make([]line, 0, len(input.Items))
	var total int64
	currency := "USD"
	for _, item := range input.Items {
		if item.Quantity < 1 {
			return domain.Order{}, fmt.Errorf("%w: item quantity must be at least 1", ErrConflict)
		}
		var product domain.Product
		var familyID sql.NullString
		err := tx.QueryRowContext(ctx, `
			SELECT id, name, sku, description, category, family_id, '', price_cents,
			       currency, stock, status, created_at, updated_at
			FROM products WHERE id = ?`, item.ProductID).
			Scan(&product.ID, &product.Name, &product.SKU, &product.Description, &product.Category,
				&familyID, &product.FamilyName, &product.PriceCents, &product.Currency,
				&product.Stock, &product.Status, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			if err == sql.ErrNoRows {
				return domain.Order{}, fmt.Errorf("%w: product %s", ErrNotFound, item.ProductID)
			}
			return domain.Order{}, fmt.Errorf("load order product: %w", err)
		}
		if product.Status != domain.StatusActive {
			return domain.Order{}, fmt.Errorf("%w: product %s is not active", ErrConflict, product.SKU)
		}
		lines = append(lines, line{product: product, qty: item.Quantity})
		total += product.PriceCents * int64(item.Quantity)
		currency = product.Currency
	}

	id := newID()
	orderNumber := "ORD-" + time.Now().UTC().Format("20060102") + "-" + strings.ToUpper(uuid.NewString()[:6])
	ts := now()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO orders (id, order_number, customer_name, customer_email, status, notes, total_cents, currency, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, orderNumber, strings.TrimSpace(input.CustomerName), strings.TrimSpace(input.CustomerEmail),
		domain.OrderPending, strings.TrimSpace(input.Notes), total, currency, ts, ts); err != nil {
		return domain.Order{}, fmt.Errorf("create order: %w", err)
	}

	for _, line := range lines {
		subtotal := line.product.PriceCents * int64(line.qty)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (id, order_id, product_id, product_name, sku, unit_price_cents, quantity, subtotal_cents)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			newID(), id, line.product.ID, line.product.Name, line.product.SKU,
			line.product.PriceCents, line.qty, subtotal); err != nil {
			return domain.Order{}, fmt.Errorf("create order item: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return domain.Order{}, err
	}
	return s.GetOrder(ctx, id)
}

func (s *Store) UpdateOrderStatus(ctx context.Context, id, status string) (domain.Order, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE orders SET status = ?, updated_at = ? WHERE id = ?`, status, now(), id)
	if err != nil {
		return domain.Order{}, fmt.Errorf("update order status: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return domain.Order{}, err
	}
	if affected == 0 {
		return domain.Order{}, ErrNotFound
	}
	return s.GetOrder(ctx, id)
}

func (s *Store) CountOrders(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count orders: %w", err)
	}
	return count, nil
}

func (s *Store) CountOrdersByStatus(ctx context.Context) ([]domain.StatusStat, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM orders GROUP BY status ORDER BY status`)
	if err != nil {
		return nil, fmt.Errorf("count orders by status: %w", err)
	}
	defer rows.Close()

	stats := []domain.StatusStat{}
	for rows.Next() {
		var stat domain.StatusStat
		if err := rows.Scan(&stat.Status, &stat.Count); err != nil {
			return nil, err
		}
		stats = append(stats, stat)
	}
	return stats, rows.Err()
}

func (s *Store) RevenueCents(ctx context.Context) (int64, error) {
	var revenue sql.NullInt64
	if err := s.db.QueryRowContext(ctx, `SELECT SUM(total_cents) FROM orders WHERE status != ?`, domain.OrderCancelled).Scan(&revenue); err != nil {
		return 0, fmt.Errorf("sum order revenue: %w", err)
	}
	return revenue.Int64, nil
}

func (s *Store) orderItems(ctx context.Context, orderID string) ([]domain.OrderItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, product_id, product_name, sku, unit_price_cents, quantity, subtotal_cents
		FROM order_items WHERE order_id = ? ORDER BY product_name COLLATE NOCASE`, orderID)
	if err != nil {
		return nil, fmt.Errorf("list order items: %w", err)
	}
	defer rows.Close()

	items := []domain.OrderItem{}
	for rows.Next() {
		var item domain.OrderItem
		var productID sql.NullString
		if err := rows.Scan(&item.ID, &productID, &item.ProductName, &item.SKU, &item.UnitPriceCents, &item.Quantity, &item.SubtotalCents); err != nil {
			return nil, err
		}
		if productID.Valid {
			item.ProductID = productID.String
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanOrder(row userScanner) (domain.Order, error) {
	var order domain.Order
	err := row.Scan(&order.ID, &order.OrderNumber, &order.CustomerName, &order.CustomerEmail,
		&order.Status, &order.Notes, &order.TotalCents, &order.Currency, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return domain.Order{}, err
	}
	order.Items = []domain.OrderItem{}
	return order, nil
}
