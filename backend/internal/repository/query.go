package repository

import (
	"backend/dto"
	"context"
	"strings"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// matchesAny reports rows where any column contains the search text literally.
func matchesAny(search string, columns ...string) exp.Expression {
	pattern := "%" + likeEscaper.Replace(search) + "%"
	conditions := make([]exp.Expression, 0, len(columns))
	for _, column := range columns {
		conditions = append(conditions, goqu.I(column).ILike(pattern))
	}
	return goqu.Or(conditions...)
}

// textOrEmpty reads a nullable text column as an empty string.
func textOrEmpty(column string) exp.SQLFunctionExpression {
	return goqu.COALESCE(goqu.I(column), "")
}

// createdBetween filters a TIMESTAMPTZ column by whole days, end day included,
// in the time zone of the database session.
func createdBetween(column string, startDate string, endDate string) []exp.Expression {
	var conditions []exp.Expression
	if startDate != "" {
		conditions = append(conditions, goqu.L("? >= ?::date", goqu.I(column), startDate))
	}
	if endDate != "" {
		conditions = append(conditions, goqu.L("? < (?::date + 1)", goqu.I(column), endDate))
	}
	return conditions
}

func countRows(ctx context.Context, dataset *goqu.SelectDataset) (int, error) {
	var total int
	_, err := dataset.Select(goqu.COUNT("*")).Executor().ScanValContext(ctx, &total)
	return total, translateError(err)
}

func paginate(dataset *goqu.SelectDataset, page int, limit int) *goqu.SelectDataset {
	if page < 1 || limit < 1 {
		return dataset
	}
	return dataset.Limit(uint(limit)).Offset(uint((page - 1) * limit))
}

// sortRows orders by the requested column when it is in sortable, otherwise by
// the fallback. The unique key keeps pages stable when values repeat.
func sortRows(dataset *goqu.SelectDataset, filter dto.ListRequest, sortable map[string]string, fallback exp.OrderedExpression, uniqueKey string) *goqu.SelectDataset {
	order := fallback
	if column, ok := sortable[filter.SortBy]; ok {
		order = goqu.I(column).Asc()
		if filter.SortDir == dto.SortDescending {
			order = goqu.I(column).Desc()
		}
	}
	return dataset.Order(order, goqu.I(uniqueKey).Asc())
}
