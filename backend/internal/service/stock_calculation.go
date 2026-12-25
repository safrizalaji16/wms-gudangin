package service

import (
	"backend/domain"
	"backend/internal/util"
	"math"
	"time"
)

func calculateTotalPCS(qtyDus int, qtyPcs int, pcsPerDus int) (int, error) {
	if pcsPerDus <= 0 {
		return 0, util.Invalid("Isi pcs per dus produk harus lebih dari nol")
	}
	if qtyDus < 0 || qtyPcs < 0 {
		return 0, util.Invalid("Jumlah tidak boleh negatif")
	}
	// Quantities are stored as 32-bit integers.
	if qtyPcs > math.MaxInt32 || qtyDus > (math.MaxInt32-qtyPcs)/pcsPerDus {
		return 0, util.Invalid("Jumlah terlalu besar")
	}

	totalPCS := (qtyDus * pcsPerDus) + qtyPcs
	if totalPCS == 0 {
		return 0, util.Invalid("Jumlah harus lebih dari nol")
	}
	return totalPCS, nil
}

func stockStatus(totalPCS int, minStockPCS int) string {
	switch {
	case totalPCS <= 0:
		return domain.StockStatusEmpty
	case totalPCS <= minStockPCS:
		return domain.StockStatusLow
	default:
		return domain.StockStatusSafe
	}
}

func parseTransactionDate(value string) (time.Time, error) {
	parsed, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, util.Invalid("Tanggal transaksi harus berformat yyyy-mm-dd")
	}
	return parsed, nil
}
