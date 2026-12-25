// Command seed adds demo master data and one user per role. It is safe to run
// again: rows that already exist are left alone.
package main

import (
	"backend/domain"
	"backend/internal/config"
	"backend/internal/connection"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

const demoPassword = "admin123"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cnf, err := config.Load()
	if err != nil {
		return err
	}
	// The demo accounts have a published password.
	if !cnf.App.AllowsDemoData() {
		return errors.New("demo seed is restricted to development or test")
	}
	db, err := connection.Open(cnf.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, seed := range []func(*sql.Tx) error{seedUsers, seedNames, seedProducts} {
		if err := seed(tx); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Println("seeding complete")
	return nil
}

func seedUsers(tx *sql.Tx) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	users := []struct{ name, email, role string }{
		{"Owner", "owner@gudangin.com", domain.RoleOwner},
		{"Admin", "admin@gudangin.com", domain.RoleAdmin},
		{"Staff Gudang", "staff@gudangin.com", domain.RoleWarehouseStaff},
	}
	for _, user := range users {
		err := insert(tx, "user "+user.email,
			`INSERT INTO users (user_pk, role_id, name, email, password_hash, is_active)
			 SELECT gen_random_uuid(), role_pk, $2, $3, $4, TRUE FROM roles WHERE role_code = $1
			 ON CONFLICT DO NOTHING`, user.role, user.name, user.email, string(hash))
		if err != nil {
			return err
		}
	}
	return nil
}

// seedNames fills the master tables that only consist of a name.
func seedNames(tx *sql.Tx) error {
	tables := []struct {
		label, table, key, column string
		names                     []string
	}{
		{"supplier", "suppliers", "supplier_pk", "supplier_name", []string{"PT Maju Jaya Abadi", "CV Sumber Berkah", "UD Karya Mandiri"}},
		{"customer", "customers", "customer_pk", "customer_name", []string{"Toko Serba Ada", "Minimarket Jaya", "Supermarket Raya"}},
		{"warehouse", "warehouses", "whs_pk", "whs_name", []string{"Gudang Pusat Jakarta", "Gudang Cabang Surabaya"}},
	}
	for _, target := range tables {
		query := fmt.Sprintf(
			`INSERT INTO %[1]s (%[2]s, %[3]s)
			 SELECT gen_random_uuid(), $1::text WHERE NOT EXISTS (SELECT 1 FROM %[1]s WHERE %[3]s = $1::text)`,
			target.table, target.key, target.column)
		for _, name := range target.names {
			if err := insert(tx, target.label+" "+name, query, name); err != nil {
				return err
			}
		}
	}
	return nil
}

func seedProducts(tx *sql.Tx) error {
	products := []struct {
		sku, name           string
		pcsPerDus, minStock int
	}{
		{"MIE-001", "Indomie Goreng", 40, 200},
		{"AIR-001", "Aqua 600ml", 24, 120},
		{"TEH-001", "Teh Botol Sosro 350ml", 24, 120},
		{"SBN-001", "Sabun Lifebuoy 90gr", 72, 144},
		{"DTJ-001", "Deterjen Rinso 800gr", 12, 48},
	}
	for _, product := range products {
		err := insert(tx, "product "+product.name,
			`INSERT INTO products (product_pk, sku, product_name, pcs_per_dus, min_stock_pcs)
			 SELECT gen_random_uuid(), $1, $2::text, $3, $4
			 WHERE NOT EXISTS (SELECT 1 FROM products WHERE product_name = $2::text)
			 ON CONFLICT DO NOTHING`, product.sku, product.name, product.pcsPerDus, product.minStock)
		if err != nil {
			return err
		}
	}
	return nil
}

func insert(tx *sql.Tx, label string, query string, args ...any) error {
	result, err := tx.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("insert %s: %w", label, err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if inserted == 0 {
		log.Printf("  skip %s (already exists)", label)
		return nil
	}
	log.Printf("  created %s", label)
	return nil
}
