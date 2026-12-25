package dto

import (
	"database/sql"
	"encoding/json"
	"time"
)

// Timestamp is a nullable instant serialised as RFC 3339, or null when unset.
type Timestamp sql.NullTime

func (t *Timestamp) Scan(value any) error { return (*sql.NullTime)(t).Scan(value) }

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.Format(time.RFC3339))
}

// Date is a nullable calendar date serialised as yyyy-mm-dd, or null when unset.
type Date sql.NullTime

func (d Date) MarshalJSON() ([]byte, error) {
	if !d.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(d.Time.Format(time.DateOnly))
}
