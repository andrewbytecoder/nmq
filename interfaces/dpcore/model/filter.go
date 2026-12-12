package model

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// Filter represents a query filter condition
type Filter struct {
	field string      // Database column name (lowercase underscore, e.g., "product_id")
	value interface{} // Value (supports string, int, []interface{}, etc.)
	op    string      // Operator: eq, neq, like, in, gt, gte, lt, lte, contains, etc.
}

// NewFilter creates a new Filter instance
// Parameters:
//   - name: field name
//   - value: field value
//   - op: operator
//
// Returns: Filter pointer
func NewFilter(name string, value interface{}, op string) *Filter {
	return &Filter{field: name, value: value, op: op}
}

// NewFilterByDefault creates a default Filter instance
// Returns: Filter pointer with initial empty values
func NewFilterByDefault() *Filter {
	return NewFilter("", "", "=")
}

// SetName sets the field name
// Parameters:
//   - name: field name
//
// Returns: Filter pointer for chain calling
func (f *Filter) SetName(name string) *Filter {
	f.field = name
	return f
}

// SetValue sets the field value
// Parameters:
//   - value: field value
//
// Returns: Filter pointer for chain calling
func (f *Filter) SetValue(value string) *Filter {
	f.value = value
	return f
}

// SetOp sets the operator
// Parameters:
//   - op: operator
//
// Returns: Filter pointer for chain calling
func (f *Filter) SetOp(op string) *Filter {
	f.op = op
	return f
}

// FilterMng is a filter manager used to manage and apply multiple filter conditions
type FilterMng struct {
	filters []*Filter // List of filter conditions
}

func (f *FilterMng) GetFilters() []*Filter {
	return f.filters
}

// NewFilterMng creates a new FilterMng instance
// Returns: FilterMng pointer
func NewFilterMng() *FilterMng {
	return &FilterMng{filters: make([]*Filter, 0)}
}

// ClearFilters clears all filter conditions
// Description: Does not support multi-concurrency. If multiple goroutines call ClearFilters through the filter, it may cause data loss.
// Returns: FilterMng pointer for chain calling
func (fm *FilterMng) ClearFilters() *FilterMng {
	fm.filters = make([]*Filter, 0)
	return fm
}

// AddFilter adds a filter condition
// Parameters:
//   - filter: Filter instance
//
// Returns: FilterMng pointer for chain calling
func (fm *FilterMng) AddFilter(filter *Filter) *FilterMng {
	fm.filters = append(fm.filters, filter)
	return fm
}

// AddFilterByParam adds a filter condition by parameters
// Parameters:
//   - name: field name
//   - value: field value
//   - op: operator
//
// Returns: FilterMng pointer for chain calling
func (fm *FilterMng) AddFilterByParam(name string, value interface{}, op string) *FilterMng {
	fm.filters = append(fm.filters, NewFilter(name, value, op))
	return fm
}

// ApplyFilters applies []Filter to GORM query
// Parameters:
//   - db: GORM database instance
//
// Returns: GORM query instance with filters applied
func (fm *FilterMng) ApplyFilters(db *gorm.DB) *gorm.DB {
	for _, f := range fm.filters {

		// 2. Normalize operator
		op := strings.ToLower(f.op)
		if op == "" {
			op = "eq" // Default to equal
		}

		// 3. Build WHERE condition (use parameter binding for safety!)
		switch op {
		case "eq", "=":
			// Equal operation
			db = db.Where(fmt.Sprintf("%s = ?", f.field), f.value)

		case "neq", "!=", "ne":
			// Not equal operation
			db = db.Where(fmt.Sprintf("%s != ?", f.field), f.value)

		case "like":
			// Full fuzzy match
			db = db.Where(fmt.Sprintf("%s LIKE ?", f.field), "%"+f.value.(string)+"%")

		case "prefix", "startswith":
			// Prefix match
			db = db.Where(fmt.Sprintf("%s LIKE ?", f.field), f.value.(string)+"%")

		case "suffix", "endswith":
			// Suffix match
			db = db.Where(fmt.Sprintf("%s LIKE ?", f.field), "%"+f.value.(string))

		case "in":
			// In specified value list
			// f.Value must be a slice, such as []int, []string.
			// GORM expands the slice into "(?,?)" and binds each element
			// separately, so the driver never receives a slice value.
			db = db.Where(fmt.Sprintf("%s IN ?", f.field), f.value)

		case "not_in", "nin":
			// Not in specified value list
			db = db.Where(fmt.Sprintf("%s NOT IN ?", f.field), f.value)

		case "gt", ">":
			// Greater than operation
			db = db.Where(fmt.Sprintf("%s > ?", f.field), f.value)

		case "gte", ">=":
			// Greater than or equal operation
			db = db.Where(fmt.Sprintf("%s >= ?", f.field), f.value)

		case "lt", "<":
			// Less than operation
			db = db.Where(fmt.Sprintf("%s < ?", f.field), f.value)

		case "lte", "<=":
			// Less than or equal operation
			db = db.Where(fmt.Sprintf("%s <= ?", f.field), f.value)

		case "is_null":
			// Is null check
			db = db.Where(fmt.Sprintf("%s IS NULL", f.field))

		case "is_not_null":
			// Is not null check
			db = db.Where(fmt.Sprintf("%s IS NOT NULL", f.field))

		default:
			// Unknown operator, treat as eq or ignore
			db = db.Where(fmt.Sprintf("%s = ?", f.field), f.value)
		}
	}
	return db
}
