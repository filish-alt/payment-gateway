package src

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cucumber/messages/go/v21"
	"github.com/tidwall/gjson"
)

func getUnmarshalled(value string, parseTo Type) (interface{}, error) {
	switch parseTo.Kind {
	case Number:
		return strconv.ParseFloat(value, 64)
	case Bool:
		return strconv.ParseBool(value)
	case Array:
		values := strings.Split(value, ",")
		if value == "" {
			values = []string{}
		} else {
			for k, v := range values {
				values[k] = strings.TrimSpace(v)
			}
		}
		switch parseTo.ArrayType {
		case Number:
			var numValues []float64
			for _, v := range values {
				value, err := strconv.ParseFloat(v, 64)
				if err != nil {
					return nil, err
				}
				numValues = append(numValues, value)
			}
			return numValues, nil
		case Bool:
			var boolValues []bool
			for _, v := range values {
				value, err := strconv.ParseBool(v)
				if err != nil {
					return nil, err
				}
				boolValues = append(boolValues, value)
			}
			return boolValues, nil
		default:
			return values, nil
		}
	case Any:
		num, err := strconv.ParseFloat(value, 64)
		if err == nil {
			return num, nil
		}
		boolean, err := strconv.ParseBool(value)
		if err == nil {
			return boolean, nil
		}
		return value, nil
	default:
		return value, nil
	}
}

func (a *ApiTest) getTypeWithName(name string, types []Type) Type {
	for _, v := range types {
		if v.Column == name {
			if v.WithName == "" {
				v.WithName = v.Column
			}
			return v
		} else if v.WithName == name {
			return v
		}
	}
	return Type{
		WithName: name,
		Column:   name,
		Kind:     String,
	}
}
func colsNotInTypes(cols []string, types []Type) bool {
	for _, v := range cols {
		for _, v2 := range types {
			if v2.WithName == v {
				return false
			}
		}
	}
	return true
}
func (a *ApiTest) getObjectTypes(types []Type) ([]Type, error) {
	var objects []Type
	for _, v := range types {
		if v.Kind == Object {
			objects = append(objects, v)
		}
	}
	z := make([]Type, len(objects))
	copy(z, objects)
	firstCount := 0
	// put non-dependent objects at the top
	for k, v := range z {
		if colsNotInTypes(v.Columns, z) {
			z = append(append([]Type{v}, z[:k]...), z[k+1:]...)
			firstCount++
		}
	}

	// put dependent objects at the bottom with their dependencies first
	for i := 0; i < len(z[firstCount:]); i++ {
		for _, v := range z[firstCount:] {
			for _, col := range v.Columns {
				indexOfCol := indexOf(col, z)
				indexOfWithName := indexOf(v.WithName, z)
				if nameExistsIn(col, z[firstCount:]) && indexOfCol > indexOfWithName {
					z[indexOfWithName] = z[indexOfCol]
					z[indexOfCol] = v
				}
			}
		}
	}

	return z, nil
}

func indexOf(withName string, types []Type) int {
	for k, v := range types {
		if v.WithName == withName {
			return k
		}
	}
	return -1
}
func nameExistsIn(name string, types []Type) bool {
	for _, v := range types {
		if v.WithName == name {
			return true
		}
	}
	return false
}

func (a *ApiTest) duplicateTypeColumnWithNameExists(name string, types []Type) bool {
	count := 0
	for _, v := range types {
		if v.WithName == name {
			count++
		}
	}
	return count > 1
}

func (a *ApiTest) setObjects(objectTypes []Type, row map[string]interface{}, types []Type, removeObjectValues bool) error {
	for _, v := range objectTypes {
		if v.Columns == nil {
			return fmt.Errorf("ReadRow: columns is empty for Kind Object %s", v.WithName)
		}
		object := map[string]interface{}{}
		for _, column := range v.Columns {
			columnType := a.getTypeWithName(column, types)
			columnName := columnType.WithName
			if columnType.ObjectLevel != 0 {
				columnName = removeObjectLevelFromWithName(columnType.WithName)
			}
			object[columnName] = row[columnType.WithName]
			if removeObjectValues {
				if !a.duplicateTypeColumnWithNameExists(columnType.WithName, types) {
					delete(row, columnType.WithName)
				}
			}
		}
		row[v.WithName] = object
	}
	return nil
}

func nonExistingTypes(types []Type, header []*messages.PickleTableCell) []Type {
	var missing []Type
	for _, v := range types {
		found := false
		for _, cell := range header {
			if v.Column == cell.Value {
				found = true
				break
			}
		}
		if !found && v.Kind != Object {
			missing = append(missing, v)
		}
	}
	return missing
}

func getAtOrLast(index int, values []interface{}) (interface{}, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("parsing custom values: no values were set")
	}
	if len(values) > index {
		return values[index], nil
	} else {
		return values[len(values)-1], nil
	}
}

func getValueAt(index int, values []interface{}, isJSON bool) (interface{}, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("parsing custom values: no values were set")
	}
	value, err := getAtOrLast(index, values)

	if isJSON {
		if err != nil {
			return nil, err
		}
		valueString, ok := value.(string)

		if !ok {
			return nil, fmt.Errorf("parsing custom values: value at index %d is not a string", index)
		}
		if !gjson.Valid(value.(string)) {
			return nil, fmt.Errorf("parsing custom values: value at index %d is not a valid JSON", index)
		}

		return gjson.Parse(valueString).Value(), nil
	}
	return value, err
}

func formatWithNames(types []Type) []Type {
	var formatted []Type
	for _, v := range types {
		if v.ObjectLevel != 0 {
			v.WithName = addObjectLevelOnWithName(v.WithName, v.ObjectLevel)
		}
		formatted = append(formatted, v)
	}
	return formatted
}

func addObjectLevelOnWithName(withName string, objectLevel int) string {
	return fmt.Sprintf("%d_%s", objectLevel, withName)
}

func removeObjectLevelFromWithName(aggregate string) string {
	prefix := strings.Split(aggregate, "_")[0] + "_"
	return strings.TrimPrefix(aggregate, prefix)
}
