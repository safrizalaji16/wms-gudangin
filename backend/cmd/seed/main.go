package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Printf("warning: could not load .env: %v", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=%s",
		env("DB_HOST", "localhost"),
		env("DB_PORT", "5432"),
		env("DB_USER", "postgres"),
		env("DB_PASSWORD", "postgres"),
		env("DB_NAME", "wms-gudangin"),
		env("DB_TZ", "Asia/Jakarta"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	log.Println("connected to database")

	seedUsers(db)
	seedSuppliers(db)
	seedCustomers(db)
	seedWarehouses(db)
	seedProducts(db)

	log.Println("seeding complete")
}

// ─── users ───────────────────────────────────────────────────────────────────

func seedUsers(db *sql.DB) {
	users := []struct {
		name     string
		email    string
		password string
		role     string
	}{
		{"Owner", "owner@gudangin.com", "admin123", "OWNER"},
		{"Admin", "admin@gudangin.com", "admin123", "ADMIN"},
		{"Staff Gudang", "staff@gudangin.com", "admin123", "WAREHOUSE_STAFF"},
	}

	for _, u := range users {
		var exists bool
		_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`, u.email).Scan(&exists)
		if exists {
			log.Printf("  skip user %s (already exists)", u.email)
			continue
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("bcrypt: %v", err)
		}

		_, err = db.Exec(`
			INSERT INTO users (user_pk, role_id, name, email, password_hash, is_active)
			VALUES (gen_random_uuid(),
			        (SELECT role_pk FROM roles WHERE role_code = $1 LIMIT 1),
			        $2, $3, $4, true)`,
			u.role, u.name, u.email, string(hash),
		)
		if err != nil {
			log.Fatalf("insert user %s: %v", u.email, err)
		}
		log.Printf("  created user %s (%s)", u.email, u.role)
	}
}

// ─── suppliers ───────────────────────────────────────────────────────────────

func seedSuppliers(db *sql.DB) {
	suppliers := []string{
		"PT Maju Jaya Abadi",
		"CV Sumber Berkah",
		"UD Karya Mandiri",
	}
	for _, name := range suppliers {
		var exists bool
		_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM suppliers WHERE supplier_name = $1)`, name).Scan(&exists)
		if exists {
			log.Printf("  skip supplier %s", name)
			continue
		}
		_, err := db.Exec(`
			INSERT INTO suppliers (supplier_pk, supplier_name)
			VALUES (gen_random_uuid(), $1)`, name)
		if err != nil {
			log.Fatalf("insert supplier %s: %v", name, err)
		}
		log.Printf("  created supplier %s", name)
	}
}

// ─── customers ───────────────────────────────────────────────────────────────

func seedCustomers(db *sql.DB) {
	customers := []string{
		"Toko Serba Ada",
		"Minimarket Jaya",
		"Supermarket Raya",
	}
	for _, name := range customers {
		var exists bool
		_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM customers WHERE customer_name = $1)`, name).Scan(&exists)
		if exists {
			log.Printf("  skip customer %s", name)
			continue
		}
		_, err := db.Exec(`
			INSERT INTO customers (customer_pk, customer_name)
			VALUES (gen_random_uuid(), $1)`, name)
		if err != nil {
			log.Fatalf("insert customer %s: %v", name, err)
		}
		log.Printf("  created customer %s", name)
	}
}

// ─── warehouses ──────────────────────────────────────────────────────────────

func seedWarehouses(db *sql.DB) {
	warehouses := []string{
		"Gudang Pusat Jakarta",
		"Gudang Cabang Surabaya",
	}
	for _, name := range warehouses {
		var exists bool
		_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM warehouses WHERE whs_name = $1)`, name).Scan(&exists)
		if exists {
			log.Printf("  skip warehouse %s", name)
			continue
		}
		_, err := db.Exec(`
			INSERT INTO warehouses (whs_pk, whs_name)
			VALUES (gen_random_uuid(), $1)`, name)
		if err != nil {
			log.Fatalf("insert warehouse %s: %v", name, err)
		}
		log.Printf("  created warehouse %s", name)
	}
}

// ─── products ────────────────────────────────────────────────────────────────

func seedProducts(db *sql.DB) {
	products := []struct {
		name      string
		pcsPerDus int
	}{
		{"Indomie Goreng", 40},
		{"Aqua 600ml", 24},
		{"Teh Botol Sosro 350ml", 24},
		{"Sabun Lifebuoy 90gr", 72},
		{"Deterjen Rinso 800gr", 12},
	}
	for _, p := range products {
		var exists bool
		_ = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM products WHERE product_name = $1)`, p.name).Scan(&exists)
		if exists {
			log.Printf("  skip product %s", p.name)
			continue
		}
		_, err := db.Exec(`
			INSERT INTO products (product_pk, product_name, pcs_per_dus)
			VALUES (gen_random_uuid(), $1, $2)`, p.name, p.pcsPerDus)
		if err != nil {
			log.Fatalf("insert product %s: %v", p.name, err)
		}
		log.Printf("  created product %s (%d pcs/dus)", p.name, p.pcsPerDus)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
