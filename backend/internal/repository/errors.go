package repository

import (
	"backend/internal/util"
	"errors"

	"github.com/lib/pq"
)

const (
	pgStringTooLong       = "22001"
	pgNumericOutOfRange   = "22003"
	pgInvalidDatetime     = "22007"
	pgDatetimeOverflow    = "22008"
	pgInvalidText         = "22P02"
	pgForeignKeyViolation = "23503"
	pgUniqueViolation     = "23505"
	pgCheckViolation      = "23514"
	pgSerializationFailed = "40001"
	pgDeadlockDetected    = "40P01"
)

var uniqueViolationMessages = map[string]string{
	"idx_products_sku":                    "SKU produk sudah dipakai",
	"idx_inbound_headers_trx_in_no":       "Nomor barang masuk sudah dipakai",
	"idx_outbound_headers_trx_out_no":     "Nomor barang keluar sudah dipakai",
	"stock_adjustments_adjustment_no_key": "Nomor penyesuaian stok sudah dipakai",
	"stock_opnames_opname_no_key":         "Nomor stok opname sudah dipakai",
	"users_email_key":                     "Email sudah terdaftar",
	"idx_users_email_lower":               "Email sudah terdaftar",
}

// translateError turns constraint and input errors reported by PostgreSQL into
// errors with a client-safe message. Any other error is returned unchanged.
func translateError(err error) error {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return err
	}
	switch string(pqErr.Code) {
	case pgUniqueViolation:
		if message, ok := uniqueViolationMessages[pqErr.Constraint]; ok {
			return util.Conflict("%s", message)
		}
		return util.Conflict("Data dengan nilai yang sama sudah ada")
	case pgForeignKeyViolation:
		return util.Conflict("Data masih dipakai atau merujuk ke data lain yang tidak tersedia")
	case pgCheckViolation:
		if pqErr.Constraint == "stocks_total_pcs_non_negative" {
			return util.Conflict("Stok tidak boleh negatif")
		}
		return util.Invalid("Nilai tidak memenuhi aturan data")
	case pgInvalidText:
		return util.Invalid("Format ID tidak valid")
	case pgInvalidDatetime, pgDatetimeOverflow:
		return util.Invalid("Format tanggal tidak valid")
	case pgNumericOutOfRange:
		return util.Invalid("Jumlah terlalu besar")
	case pgStringTooLong:
		return util.Invalid("Teks terlalu panjang")
	case pgSerializationFailed, pgDeadlockDetected:
		return util.Conflict("Data sedang diproses transaksi lain, silakan coba lagi")
	default:
		return err
	}
}
