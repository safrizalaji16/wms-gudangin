package repository

import (
	"backend/domain"
	"backend/internal/testdb"
	"backend/internal/util"
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func insertRow(t *testing.T, db *sql.DB, query string, args ...any) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := db.Exec(query, append([]any{id}, args...)...); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestCancellationStatusRejectsStaleActiveHeader(t *testing.T) {
	db := testdb.New(t)
	warehouse := insertRow(t, db, "INSERT INTO warehouses (whs_pk, whs_name) VALUES ($1, 'Gudang')")
	supplier := insertRow(t, db, "INSERT INTO suppliers (supplier_pk, supplier_name) VALUES ($1, 'Pemasok')")
	customer := insertRow(t, db, "INSERT INTO customers (customer_pk, customer_name) VALUES ($1, 'Pelanggan')")
	inbound := insertRow(t, db, `INSERT INTO inbound_headers (trx_in_pk, trx_in_no, whs_id, trx_in_date, trx_in_suppl_id, status)
		VALUES ($1, 'IN-1', $2, CURRENT_DATE, $3, 'CANCELLED')`, warehouse, supplier)
	outbound := insertRow(t, db, `INSERT INTO outbound_headers (trx_out_pk, trx_out_no, whs_id, trx_out_date, trx_out_suppl_id, status)
		VALUES ($1, 'OUT-1', $2, CURRENT_DATE, $3, 'CANCELLED')`, warehouse, customer)

	now := sql.NullTime{Valid: true, Time: time.Now()}
	updates := map[string]func(domain.Transaction) error{
		"inbound": func(tx domain.Transaction) error {
			return NewInbound(db).UpdateHeaderStatus(context.Background(), tx, &domain.InboundHeader{TrxInPK: inbound, Status: domain.TrxStatusCancelled, CancelledAt: now, UpdatedAt: now})
		},
		"outbound": func(tx domain.Transaction) error {
			return NewOutbound(db).UpdateHeaderStatus(context.Background(), tx, &domain.OutboundHeader{TrxOutPK: outbound, Status: domain.TrxStatusCancelled, CancelledAt: now, UpdatedAt: now})
		},
	}
	for kind, update := range updates {
		t.Run(kind, func(t *testing.T) {
			tx, err := NewTransactionManager(db).BeginTx(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err := update(tx); !errors.Is(err, util.ErrConflict) {
				t.Fatalf("duplicate cancellation accepted: %v", err)
			}
		})
	}
}

func TestConcurrentFirstStockReceipt(t *testing.T) {
	db := testdb.New(t)
	product := insertRow(t, db, "INSERT INTO products (product_pk, sku, product_name) VALUES ($1, 'SKU-1', 'Produk')")
	warehouse := insertRow(t, db, "INSERT INTO warehouses (whs_pk, whs_name) VALUES ($1, 'Gudang')")
	repo := NewStock(db)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx1, err := repo.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx1.Rollback()
	balance, err := repo.GetBalanceForUpdate(ctx, tx1, product, warehouse)
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		tx2, e := repo.BeginTx(ctx)
		if e != nil {
			done <- e
			return
		}
		defer tx2.Rollback()
		close(started)
		b, e := repo.GetBalanceForUpdate(ctx, tx2, product, warehouse)
		if e == nil {
			e = repo.UpsertBalance(ctx, tx2, domain.Stock{ProductID: product, WarehouseID: warehouse, TotalPcs: b + 7})
		}
		if e == nil {
			e = tx2.Commit()
		}
		done <- e
	}()
	<-started
	// The second transaction must wait for the first stock key's lock.
	select {
	case e := <-done:
		t.Fatalf("second receipt completed before first commit: %v", e)
	case <-time.After(100 * time.Millisecond):
	}
	if err = repo.UpsertBalance(ctx, tx1, domain.Stock{ProductID: product, WarehouseID: warehouse, TotalPcs: balance + 5}); err != nil {
		t.Fatal(err)
	}
	if err = tx1.Commit(); err != nil {
		t.Fatal(err)
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	var got int
	if err := db.QueryRow("SELECT total_pcs FROM stocks WHERE product_id = $1 AND warehouse_id = $2", product, warehouse).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 12 {
		t.Fatalf("lost receipt: got %d want 12", got)
	}
}

func TestLockActiveOwnersSeesConcurrentDemotion(t *testing.T) {
	db := testdb.New(t)
	users := NewUser(db)
	manager := NewTransactionManager(db)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	addOwner := func(email string) string {
		return insertRow(t, db, `INSERT INTO users (user_pk, role_id, name, email, password_hash, is_active)
			SELECT $1::uuid, role_pk, 'Owner', $2, 'x', TRUE FROM roles WHERE role_code = 'OWNER'`, email)
	}
	first, second := addOwner("a@example.com"), addOwner("b@example.com")
	admin, err := users.GetRoleByCode(ctx, domain.RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}

	tx1, err := manager.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx1.Rollback()
	if owners, err := users.LockActiveOwnerIDs(ctx, tx1); err != nil || len(owners) != 2 {
		t.Fatalf("expected two owners, got %v, %v", owners, err)
	}

	seen := make(chan []string, 1)
	failed := make(chan error, 1)
	go func() {
		tx2, err := manager.BeginTx(ctx)
		if err != nil {
			failed <- err
			return
		}
		defer tx2.Rollback()
		owners, err := users.LockActiveOwnerIDs(ctx, tx2)
		if err != nil {
			failed <- err
			return
		}
		seen <- owners
	}()
	select {
	case owners := <-seen:
		t.Fatalf("second transaction must wait for the lock, got %v", owners)
	case <-time.After(100 * time.Millisecond):
	}
	now := sql.NullTime{Valid: true, Time: time.Now()}
	if err := users.UpdateProfile(ctx, tx1, domain.User{UserPK: first, RoleID: admin.RolePK, Name: "Owner", IsActive: true, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := tx1.Commit(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-failed:
		t.Fatal(err)
	case owners := <-seen:
		if len(owners) != 1 || owners[0] != second {
			t.Fatalf("expected only the remaining owner, got %v", owners)
		}
	}
}
