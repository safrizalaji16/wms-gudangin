package service

import (
	"errors"
	"time"
)

func calculateTotalPCS(qtyDus int, qtyPcs int, pcsPerDus int) (int, error) {
	if pcsPerDus <= 0 {
		return 0, errors.New("pcs per dus must be greater than zero")
	}
	if qtyDus < 0 || qtyPcs < 0 {
		return 0, errors.New("quantity cannot be negative")
	}

	totalPCS := (qtyDus * pcsPerDus) + qtyPcs
	if totalPCS <= 0 {
		return 0, errors.New("quantity must be greater than zero")
	}

	return totalPCS, nil
}

func parseTransactionDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, errors.New("transaction date must use yyyy-mm-dd format")
	}
	return parsed, nil
}
