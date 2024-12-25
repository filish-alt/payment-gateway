package pagewave

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// Sort defines sort column and sorting type
type Sort struct {
	// Field is the name of the field to sort
	Field string `json:"field"`
	// Sort is the type of sort to use
	//
	// it can be either `ASC` or `DESC`
	Sort string `json:"sort"`
	// dbName is the column name this sort is appled to
	dbName string
}

// FilterParams is the filtering model that the filtering query model will be parsed to
type FilterParams struct {
	// Sort contains list of sorting methods
	Sort []Sort `json:"sort"`
	// Page specifies which page number to return
	Page int `json:"page"`
	// PerPage specifies number of results per page
	PerPage int `json:"per_page"`
	// Filter contains list of filters to apply
	Filter []Filter `json:"filter"`
	// Search specifies string value to search across all columns
	Search string `json:"search"`
	// LinkOperator is the operator used to connect multiple filters
	LinkOperator string `json:"link_operator"`
	// Fields contains available fields that can be used for filtering functions
	Fields []FieldType `json:"-"`
}

// Filter holds a filter for one column
type Filter struct {
	// ColumnField is the name of the column
	ColumnField string `json:"column_field"`
	// OperatorValue is the operator to use for this filtering
	OperatorValue string `json:"operator_value"`
	// Value is the filter value for this filter
	Value string `json:"value"`
	// dbName is the actual name of the column this filter is applied to
	dbName string
}

// PgnFltQueryParams holds query data
type PgnFltQueryParams struct {
	// Sort holds an object string of type Sort
	Sort string `json:"sort" form:"sort"`
	// Filter holds an array of object of type Filter
	Filter string `json:"filter" form:"filter"`
	// Search holds a search string
	Search string `json:"search" form:"search"`
	// Page is the page number to return
	Page int `json:"page" form:"page"`
	// PerPage is the number of values per page
	PerPage int `json:"per_page" form:"per_page"`
	// LinkOperator is the operator used to link multiple filters
	LinkOperator string `json:"link_operator" form:"link_operator"`
}

// FieldType holds a column schema
type FieldType struct {
	// Name is name of the column
	Name string
	// Type is the type of the column
	//
	// it can currently be `String`, `Number`, `Boolean`, `Time` or `Enum`
	Type Type
	// Values is the list of valid values for an Enum type
	Values []string
	// DBName If set it would be used in place of Name on the generated query
	DBName string
}

// Type is a type of column.
type Type int

const (
	// String is a string or varchar type
	String = iota
	// Number is any number type including decimals
	Number
	// Boolean is a bool type.
	//
	// it can be `true`,`false`,`0` or `1`
	Boolean
	// Time is a time type.
	//
	// Currently supported format is `2022-10-15` only!
	//
	// Deprecated: use Date
	Time
	// Enum is an enum type.
	//
	// Note: its valid values must be specified
	Enum
	// JSON is for a jsonb type
	JSON
	// Date is a date type with the format `2022-10-15`.
	Date
	// DateTime is a date time type with the format of RFC3339.
	DateTime
)

// Defaults holds default strategies if none is given
type Defaults struct {
	// Sort holds the default sort to use
	Sort []Sort
	// PerPage holds the default per page value to use
	PerPage int
}

// ToFilterParams converts a query data to FilterParams
// all filtering columns must be specified on `fields` parameter
// in case of nil values, `defaults` must hold all default strategies
func (q *PgnFltQueryParams) ToFilterParams(fields []FieldType, defaults Defaults) (FilterParams, error) {
	res := FilterParams{}
	res.Fields = fields

	for i := 0; i < len(fields); i++ {
		if fields[i].DBName == "" {
			fields[i].DBName = fields[i].Name
		}
	}

	// sorts
	if q.Sort != "" {
		sortString, err := url.QueryUnescape(q.Sort)
		if err != nil {
			return FilterParams{}, err
		}

		err = json.Unmarshal([]byte(sortString), &res.Sort)
		if err != nil {
			return FilterParams{}, err
		}
		for k := range res.Sort {
			if !ContainsWithMatcher[string, FieldType](res.Sort[k].Field, fields, func(value string, field FieldType) bool {
				return value == field.Name
			}) {
				return FilterParams{}, fmt.Errorf("invalid sort column %s", res.Sort[k].Field)
			}
			res.Sort[k].Sort = strings.ToUpper(res.Sort[k].Sort)
			res.Sort[k].setDBName(fields)
			if err := validation.Validate(res.Sort[k].Sort, validation.In(SortAsc, SortDesc)); err != nil {
				return FilterParams{}, err
			}
		}
	} else {
		res.Sort = defaults.Sort
		for i := 0; i < len(res.Sort); i++ {
			res.Sort[i].setDBName(fields)
		}
	}

	// page limit
	if q.PerPage == 0 {
		if defaults.PerPage == 0 {
			res.PerPage = DefaultPageSize
		} else {
			res.PerPage = defaults.PerPage
		}
	} else {
		res.PerPage = q.PerPage
	}

	// page number
	if q.Page < 0 {
		res.Page = 0
	} else {
		res.Page = q.Page
	}

	// filters
	var filters []Filter
	if q.Filter != "" {
		err := json.Unmarshal([]byte(q.Filter), &filters)
		if err != nil {
			return FilterParams{}, err
		}
		for i, filter := range filters {
			var err error
			// filter values
			if !ContainsWithMatcher[string, FieldType](filter.ColumnField, fields, func(value string, field FieldType) bool {
				if value != field.Name {
					return false
				}
				// check if value is of the predefined type
				if !Contains(filter.OperatorValue, []string{"empty", "notEmpty", "contains"}) {
					val := strings.Split(filter.Value, "|")

					for i := range val {
						if !isOfType(val[i], field) {
							err = fmt.Errorf("invalid value for filter column %s", value)

							return false
						}
					}

					switch filter.OperatorValue {
					case "between":
						if len(val) != 2 {
							err = fmt.Errorf("invalid length of values for filter column %s", value)

							return false
						}
					}
				}

				// check if the operator value conforms with the type
				switch filter.OperatorValue {
				case "=", "!=", "is", "not":
					if !Contains(field.Type, []Type{String, Number, Boolean, Time, Enum, Date, DateTime}) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

						return false
					}

					return true
				case ">", ">=", "<", "<=":
					if !Contains(field.Type, []Type{Number, Time, Date, DateTime}) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

						return false
					}

					return true
				case "empty":
					fallthrough
				case "notEmpty":
					return true
				case "startsWith", "endsWith":
					if !(field.Type == String) {
						err = fmt.Errorf("invalid operator value contains for column %s", value)

						return false
					}

					return true
				case "contains":
					if !Contains(field.Type, []Type{String, JSON}) {
						err = fmt.Errorf("invalid operator value contains for column %s", value)

						return false
					}
					return true
				case "anyOf":
					if !Contains(field.Type, []Type{String, Number, Enum}) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

						return false
					}
					return true
				case "equals":
					return true
				case "after", "onOrAfter", "before", "onOrBefore":
					if !Contains(field.Type, []Type{Time, Date, DateTime}) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

						return false
					}

					return true
				case "@>":
					if !(field.Type == JSON) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

						return false
					}

					return true
				case "between":
					if !Contains(field.Type, []Type{Number, Time, Date, DateTime}) {
						err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)
						return false
					}
					return true
				default:
					err = fmt.Errorf("invalid operator value %s for column %s", filter.OperatorValue, value)

					return false
				}
			}) {
				if err != nil {
					return FilterParams{}, err
				} else {
					return FilterParams{}, fmt.Errorf("invalid filter column %s", filter.ColumnField)
				}
			}
			filters[i].setDBName(fields)
		}
	}
	res.Filter = filters

	// filter operator
	if q.LinkOperator == "" {
		res.LinkOperator = LinkOperatorOr
	} else {
		q.LinkOperator = strings.ToUpper(q.LinkOperator)
		if err := validation.Validate(q.LinkOperator, validation.Required, validation.In(LinkOperatorAnd, LinkOperatorOr)); err != nil {
			return FilterParams{}, err
		}
		res.LinkOperator = q.LinkOperator
	}

	// search
	if q.Search != "" {
		res.Search = q.Search
	}

	return res, nil
}

// GetNewWithIgnoredFields returns a new copy of this PgnFltQueryParams with the ignored fields removed
// from Sort and Filter fields.
func (q *PgnFltQueryParams) GetNewWithIgnoredFields(ignoredFields []string) (PgnFltQueryParams, error) {
	temp := PgnFltQueryParams{
		Search:       q.Search,
		Page:         q.Page,
		PerPage:      q.PerPage,
		LinkOperator: q.LinkOperator,
	}

	// update sort
	if len(q.Sort) != 0 {
		var sort, newSort []Sort

		err := json.Unmarshal([]byte(q.Sort), &sort)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		for _, v := range sort {
			if !Contains(v.Field, ignoredFields) {
				newSort = append(newSort, v)
			}
		}

		sortBytes, err := json.Marshal(newSort)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		temp.Sort = string(sortBytes)
	}

	// update filter
	if len(q.Filter) != 0 {
		var filter, newFilter []Filter
		err := json.Unmarshal([]byte(q.Filter), &filter)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		for _, v := range filter {
			if !Contains(v.ColumnField, ignoredFields) {
				newFilter = append(newFilter, v)
			}
		}

		filterBytes, err := json.Marshal(newFilter)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		temp.Filter = string(filterBytes)
	}

	return temp, nil
}

// GetNewWithFields returns a new copy of this PgnFltQueryParams with the include fields only
// in the Sort and Filter fields.
func (q *PgnFltQueryParams) GetNewWithFields(includeFields []string) (PgnFltQueryParams, error) {
	temp := PgnFltQueryParams{
		Search:       q.Search,
		Page:         q.Page,
		PerPage:      q.PerPage,
		LinkOperator: q.LinkOperator,
	}

	// update sort
	if len(q.Sort) != 0 {
		var sort, newSort []Sort

		err := json.Unmarshal([]byte(q.Sort), &sort)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		for _, v := range sort {
			if Contains(v.Field, includeFields) {
				newSort = append(newSort, v)
			}
		}

		sortBytes, err := json.Marshal(newSort)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		temp.Sort = string(sortBytes)
	}

	// update filter
	if len(q.Filter) != 0 {
		var filter, newFilter []Filter

		err := json.Unmarshal([]byte(q.Filter), &filter)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		for _, v := range filter {
			if Contains(v.ColumnField, includeFields) {
				newFilter = append(newFilter, v)
			}
		}

		filterBytes, err := json.Marshal(newFilter)
		if err != nil {
			return PgnFltQueryParams{}, err
		}

		temp.Filter = string(filterBytes)
	}

	return temp, nil
}

func (f *Filter) setDBName(fields []FieldType) {
	for _, v := range fields {
		if v.Name == f.ColumnField {
			switch v.Type {
			case Time, Date:
				f.dbName = fmt.Sprintf("%s::date", v.DBName)
			default:
				f.dbName = v.DBName
			}
			break
		}
	}
}

func (f *Sort) setDBName(fields []FieldType) {
	for _, v := range fields {
		if v.Name == f.Field {
			f.dbName = v.DBName
			break
		}
	}
}

func isOfType(value string, theType FieldType) bool {
	switch theType.Type {
	case Number:
		return is.Digit.Validate(value) == nil
	case String:
		return true
	case Boolean:
		return Contains(strings.ToLower(value), []string{"true", "false", "0", "1"})
	case Time, Date:
		_, err := time.Parse(time.RFC3339, value+"T00:00:00Z")

		return err == nil
	case Enum:
		return ContainsWithMatcher(strings.ToLower(value), theType.Values, func(value, enumValue string) bool {
			return value == strings.ToLower(enumValue)
		})
	case JSON:
		return is.JSON.Validate(value) == nil
	case DateTime:
		_, err := time.Parse(time.RFC3339, value)

		return err == nil
	}

	return false
}
