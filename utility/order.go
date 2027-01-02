package utility

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// OrderFields maps an API-facing sortField value to a fixed, trusted SQL column
// identifier. User input must never be concatenated directly into an ORDER BY
// clause; look it up in this map instead.
type OrderFields map[string]string

// safeOrderColumn accepts plain and table-qualified SQL identifiers only.
var safeOrderColumn = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)?$`)

// Keys returns the allowed field names in deterministic order (for error messages).
func (f OrderFields) Keys() string {
	keys := make([]string, 0, len(f))
	for key := range f {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, "|")
}

// ResolveOrder strictly validates untrusted sortField/sortType against allowed.
// defaultOrder is a static, trusted clause such as "gmt_create desc" (or a
// multi-column clause like "gmt_create desc, charge_status asc"), returned
// verbatim when sortField is empty. This preserves the historical behavior of
// list endpoints that ignore sortType when no sortField is given.
//
//   - Empty sortField returns defaultOrder unchanged.
//   - Non-empty sortField must match an exact key in allowed (no substring match).
//   - Mapped column must be a safe SQL identifier (optionally table-qualified).
//   - sortType may be empty (uses the default direction) or exactly "asc"/"desc"
//     (case-insensitive, surrounding whitespace ignored).
//
// When sortField is provided, the returned clause is "<trusted column> <asc|desc>".
func ResolveOrder(sortField, sortType, defaultOrder string, allowed OrderFields) (string, error) {
	return resolveOrder(sortField, sortType, defaultOrder, allowed, false)
}

// ResolveOrderWithSortType is like ResolveOrder but also honors sortType when
// sortField is empty, applying it to the first column of defaultOrder. It is
// intended only for endpoints that historically accepted sortType alone
// (invoice list and user churn list).
func ResolveOrderWithSortType(sortField, sortType, defaultOrder string, allowed OrderFields) (string, error) {
	return resolveOrder(sortField, sortType, defaultOrder, allowed, true)
}

func resolveOrder(sortField, sortType, defaultOrder string, allowed OrderFields, honorDirectionWithoutField bool) (string, error) {
	firstClause := strings.SplitN(strings.TrimSpace(defaultOrder), ",", 2)[0]
	defaultParts := strings.Fields(firstClause)
	if len(defaultParts) == 0 || !safeOrderColumn.MatchString(defaultParts[0]) {
		return "", fmt.Errorf("invalid defaultOrder %q", defaultOrder)
	}
	defaultColumn := defaultParts[0]
	defaultDirection := "desc"
	if len(defaultParts) > 1 {
		defaultDirection = strings.ToLower(defaultParts[1])
		if defaultDirection != "asc" && defaultDirection != "desc" {
			return "", fmt.Errorf("invalid defaultOrder %q", defaultOrder)
		}
	}

	field := strings.TrimSpace(sortField)
	direction := strings.ToLower(strings.TrimSpace(sortType))
	if field == "" {
		if !honorDirectionWithoutField || direction == "" {
			return defaultOrder, nil
		}
		if direction != "asc" && direction != "desc" {
			return "", fmt.Errorf("sortType should be asc or desc")
		}
		return defaultColumn + " " + direction, nil
	}

	column, ok := allowed[field]
	if !ok {
		return "", fmt.Errorf("sortField should be one of %s", allowed.Keys())
	}
	if !safeOrderColumn.MatchString(column) {
		return "", fmt.Errorf("unsafe sort column %q", column)
	}
	if direction == "" {
		direction = defaultDirection
	}
	if direction != "asc" && direction != "desc" {
		return "", fmt.Errorf("sortType should be asc or desc")
	}
	return column + " " + direction, nil
}

// SafeOrder returns a validated ORDER BY clause, falling back to defaultOrder
// when sortField/sortType is invalid. defaultOrder must be a static, trusted literal.
func SafeOrder(sortField, sortType, defaultOrder string, allowed OrderFields) string {
	order, err := ResolveOrder(sortField, sortType, defaultOrder, allowed)
	if err != nil {
		return defaultOrder
	}
	return order
}

// SafeOrderWithSortType is the SafeOrder variant that honors sortType alone.
func SafeOrderWithSortType(sortField, sortType, defaultOrder string, allowed OrderFields) string {
	order, err := ResolveOrderWithSortType(sortField, sortType, defaultOrder, allowed)
	if err != nil {
		return defaultOrder
	}
	return order
}

// AssertOrder behaves like SafeOrder but rejects invalid user input with Assert
// (panic -> API error response), preserving strict validation on endpoints that
// historically asserted on invalid sortField/sortType.
func AssertOrder(sortField, sortType, defaultOrder string, allowed OrderFields) string {
	order, err := ResolveOrder(sortField, sortType, defaultOrder, allowed)
	if err != nil {
		Assert(false, err.Error())
	}
	return order
}

// AssertOrderWithSortType is the AssertOrder variant that honors sortType alone.
func AssertOrderWithSortType(sortField, sortType, defaultOrder string, allowed OrderFields) string {
	order, err := ResolveOrderWithSortType(sortField, sortType, defaultOrder, allowed)
	if err != nil {
		Assert(false, err.Error())
	}
	return order
}

// IDTiebreakerDirection returns the primary-key ("id") tiebreaker direction
// paired opposite to the primary sort direction in orderBy:
//   - DESC -> "asc"  (matches MySQL 8 DESC composite indexes + InnoDB implicit trailing id ASC)
//   - ASC  -> "desc" (matches Backward Index Scan of those same DESC indexes)
func IDTiebreakerDirection(orderBy string) string {
	trimmed := strings.TrimSpace(orderBy)
	if trimmed == "" {
		return "asc"
	}
	firstClause := strings.SplitN(trimmed, ",", 2)[0]
	parts := strings.Fields(strings.TrimSpace(firstClause))
	if len(parts) == 0 {
		return "asc"
	}
	if len(parts) >= 2 && strings.EqualFold(parts[len(parts)-1], "desc") {
		return "asc"
	}
	// Explicit "asc" or omitted direction (SQL default is ASC)
	return "desc"
}

// WithIDTiebreaker appends a deterministic primary-key ("id") tiebreaker to an
// ORDER BY clause so OFFSET pagination remains stable when the primary sort
// column has duplicate values (e.g. second-precision gmt_create / create_time).
//
// If the ORDER BY clause already references the id column, it is returned unchanged.
func WithIDTiebreaker(orderBy string) string {
	return WithTiebreaker(orderBy, "id")
}

// WithTiebreaker is like WithIDTiebreaker but allows specifying a custom or
// table-qualified id column (e.g. "a.id" or "invoice.id").
func WithTiebreaker(orderBy, idColumn string) string {
	trimmed := strings.TrimSpace(orderBy)
	if trimmed == "" {
		return trimmed
	}
	idCol := strings.TrimSpace(idColumn)
	if idCol == "" {
		idCol = "id"
	}

	clauses := strings.Split(trimmed, ",")
	for _, raw := range clauses {
		parts := strings.Fields(strings.TrimSpace(raw))
		if len(parts) == 0 {
			continue
		}
		if isSameOrderColumn(parts[0], idCol) {
			return trimmed
		}
	}

	return trimmed + ", " + idCol + " " + IDTiebreakerDirection(trimmed)
}

func isSameOrderColumn(colExpr, idCol string) bool {
	c1 := normalizeOrderColumn(colExpr)
	c2 := normalizeOrderColumn(idCol)
	if c1 == c2 {
		return true
	}
	// Also treat "table.id" as matching unqualified "id"
	if !strings.Contains(c2, ".") {
		if dot := strings.LastIndex(c1, "."); dot >= 0 && c1[dot+1:] == c2 {
			return true
		}
	}
	return false
}

func normalizeOrderColumn(col string) string {
	s := strings.TrimSpace(col)
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, `"`, "")
	return strings.ToLower(s)
}
