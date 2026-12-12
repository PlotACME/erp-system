package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"

	"github.com/acme/erp/internal/auth"
	"github.com/acme/erp/internal/domain"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	dsn := path
	if path == ":memory:" {
		dsn = "file:acme-erp-memory?mode=memory&cache=shared"
	} else if !strings.HasPrefix(dsn, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
		dsn = "file:" + filepath.ToSlash(path)
	}
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	dsn += separator + "_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	email TEXT NOT NULL UNIQUE COLLATE NOCASE,
	name TEXT NOT NULL,
	role TEXT NOT NULL,
	password_hash TEXT NOT NULL,
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS product_families (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE,
	description TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS products (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	sku TEXT NOT NULL UNIQUE COLLATE NOCASE,
	description TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL,
	family_id TEXT REFERENCES product_families(id) ON DELETE SET NULL,
	price_cents INTEGER NOT NULL DEFAULT 0,
	currency TEXT NOT NULL DEFAULT 'USD',
	stock INTEGER NOT NULL DEFAULT 0,
	status TEXT NOT NULL DEFAULT 'active',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_products_family ON products(family_id);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category);
CREATE INDEX IF NOT EXISTS idx_products_status ON products(status);

CREATE TABLE IF NOT EXISTS orders (
	id TEXT PRIMARY KEY,
	order_number TEXT NOT NULL UNIQUE,
	customer_name TEXT NOT NULL,
	customer_email TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	notes TEXT NOT NULL DEFAULT '',
	total_cents INTEGER NOT NULL DEFAULT 0,
	currency TEXT NOT NULL DEFAULT 'USD',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created ON orders(created_at);

CREATE TABLE IF NOT EXISTS order_items (
	id TEXT PRIMARY KEY,
	order_id TEXT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
	product_id TEXT REFERENCES products(id) ON DELETE SET NULL,
	product_name TEXT NOT NULL,
	sku TEXT NOT NULL DEFAULT '',
	unit_price_cents INTEGER NOT NULL,
	quantity INTEGER NOT NULL,
	subtotal_cents INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);
`

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func (s *Store) Seed(ctx context.Context, cfg struct {
	AdminEmail    string
	AdminName     string
	AdminPassword string
}) error {
	var userCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if userCount == 0 {
		hash, err := auth.HashPassword(cfg.AdminPassword)
		if err != nil {
			return fmt.Errorf("hash admin password: %w", err)
		}
		if _, err := s.CreateUser(ctx, cfg.AdminEmail, cfg.AdminName, domain.RoleAdmin, hash); err != nil {
			return err
		}
	}

	var productCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products`).Scan(&productCount); err != nil {
		return fmt.Errorf("count products: %w", err)
	}
	if productCount > 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	families := []struct {
		id, name, description string
	}{
		{"family-essentials", "Essentials", "Reliable everyday goods for homes and businesses."},
		{"family-mobility", "Mobility", "Vehicles, gadgets and equipment that keep people moving."},
		{"family-specialty", "Specialty", "Controlled and specialist products handled with care."},
	}
	for _, family := range families {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO product_families (id, name, description, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`,
			family.id, family.name, family.description, now(), now()); err != nil {
			return fmt.Errorf("seed product family: %w", err)
		}
	}

	products := []domain.ProductInput{
		{Name: "Everyday Utility Kit", SKU: "EG-1001", Description: "A practical kit of household essentials.", Category: "Everyday Goods", FamilyID: "family-essentials", PriceCents: 3499, Currency: "USD", Stock: 120, Status: domain.StatusActive},
		{Name: "Workshop Storage Bin", SKU: "EG-1002", Description: "Stackable storage for workshops and stockrooms.", Category: "Everyday Goods", FamilyID: "family-essentials", PriceCents: 1899, Currency: "USD", Stock: 64, Status: domain.StatusActive},
		{Name: "Trail Utility Vehicle", SKU: "VG-2001", Description: "Compact utility vehicle for site and trail work.", Category: "Vehicles & Gadgets", FamilyID: "family-mobility", PriceCents: 1299900, Currency: "USD", Stock: 8, Status: domain.StatusActive},
		{Name: "Field Navigation Gadget", SKU: "VG-2002", Description: "Rugged handheld navigation and telemetry device.", Category: "Vehicles & Gadgets", FamilyID: "family-mobility", PriceCents: 79900, Currency: "USD", Stock: 32, Status: domain.StatusActive},
		{Name: "Controlled Demolition Charge", SKU: "EW-3001", Description: "Specialist charge supplied under controlled licence.", Category: "Explosives & Weapons", FamilyID: "family-specialty", PriceCents: 24500, Currency: "USD", Stock: 15, Status: domain.StatusActive},
		{Name: "Safety Ignition System", SKU: "EW-3002", Description: "Certified ignition system for specialist operations.", Category: "Explosives & Weapons", FamilyID: "family-specialty", PriceCents: 43200, Currency: "USD", Stock: 21, Status: domain.StatusActive},
	}

	productIDs := make([]string, 0, len(products))
	for i, product := range products {
		id := fmt.Sprintf("product-%d", i+1)
		productIDs = append(productIDs, id)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO products (id, name, sku, description, category, family_id, price_cents, currency, stock, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, product.Name, product.SKU, product.Description, product.Category, product.FamilyID,
			product.PriceCents, product.Currency, product.Stock, product.Status, now(), now()); err != nil {
			return fmt.Errorf("seed product: %w", err)
		}
	}

	orders := []struct {
		id, number, customer, email, status string
		items                               []domain.OrderItemInput
	}{
		{"order-1", "ORD-1001", "Northwind Traders", "orders@northwind.test", domain.OrderConfirmed, []domain.OrderItemInput{{ProductID: productIDs[0], Quantity: 3}, {ProductID: productIDs[1], Quantity: 2}}},
		{"order-2", "ORD-1002", "Contoso Field Services", "procurement@contoso.test", domain.OrderPending, []domain.OrderItemInput{{ProductID: productIDs[3], Quantity: 1}}},
		{"order-3", "ORD-1003", "Fabrikam Logistics", "supply@fabrikam.test", domain.OrderFulfilled, []domain.OrderItemInput{{ProductID: productIDs[2], Quantity: 1}, {ProductID: productIDs[5], Quantity: 2}}},
	}
	for _, order := range orders {
		if err := seedOrder(ctx, tx, order.id, order.number, order.customer, order.email, order.status, order.items); err != nil {
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func seedOrder(ctx context.Context, tx *sql.Tx, id, number, customer, email, status string, inputs []domain.OrderItemInput) error {
	created := now()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO orders (id, order_number, customer_name, customer_email, status, notes, total_cents, currency, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, '', 0, 'USD', ?, ?)`,
		id, number, customer, email, status, created, created); err != nil {
		return fmt.Errorf("seed order: %w", err)
	}
	var total int64
	for i, item := range inputs {
		var name, sku, currency string
		var price int64
		if err := tx.QueryRowContext(ctx, `SELECT name, sku, price_cents, currency FROM products WHERE id = ?`, item.ProductID).
			Scan(&name, &sku, &price, &currency); err != nil {
			return fmt.Errorf("seed order item product: %w", err)
		}
		subtotal := price * int64(item.Quantity)
		total += subtotal
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO order_items (id, order_id, product_id, product_name, sku, unit_price_cents, quantity, subtotal_cents)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("%s-item-%d", id, i+1), id, item.ProductID, name, sku, price, item.Quantity, subtotal); err != nil {
			return fmt.Errorf("seed order item: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE orders SET total_cents = ?, updated_at = ? WHERE id = ?`, total, created, id); err != nil {
		return fmt.Errorf("seed order total: %w", err)
	}
	return nil
}

func newID() string {
	return uuid.NewString()
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}

func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
