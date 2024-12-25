package src

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/messages/go/v21"
)

// TestOptions is an alias for godog.Options.
// This is done in order to avoid importing the godog package.
type TestOptions godog.Options

// Kind is used to specify the kind of variable to parse a value to
//
// It can be one of the following:
//
// - String, Number, Bool, Array or Object
type Kind int

const (
	// String is a kind to parse a value to type string
	String Kind = iota
	// Number is a kind to parse a value to type number. It is a float64 type
	Number
	// Bool is a kind to parse a value to type bool
	Bool
	// Array is a kind to parse a value to type array
	Array
	// Object is a kind to parse a value to type object
	Object
	// Any is a kind to parse a value to its suitable type.
	// It is first tried as Number, then as Bool and finally as String.
	//
	// Object and Array types are not covered.
	Any
)

// Type takes Index of the row to parse it to Kind.
//
// if Kind is of type Array, it creates an array from value at Index which must be separated by comma.
// if no comma exists, it returns an array of one value as a whole
//
// if Kind is of type Object it parses the values starting from Index to FinalIndex into one object
type Type struct {
	// WithName overrides the column name. It is a required field if Kind is Object
	WithName string
	// Column is the name of the column this Type represents. Use Columns for parsing Object Type
	Column string
	// Columns represent the columns this type represents. This is only used for Object Type
	Columns []string
	// Kind is the kind to parse this value to
	Kind Kind
	// ArrayType is the type of the values in this Array, given this type is an Array Kind.
	// The default is String
	ArrayType Kind
	// WithValues overrides the value this type holds. For all rows have their own value, you should specify enough number of values.
	//
	// If smaller number of values are given, the last value will be used for the rest of the rows.
	//
	// It is a required field if this Type is not present on the Rows
	WithValues []interface{}
	// WithValuesIsJSON can be set to true if the values in WithValues are json strings.
	// This is specially useful for adding array of objects from another feature row.
	//
	// If there are smaller array values than the number of rows, the last value will be used for the rest of the rows.
	//
	// If the value is not json and this value is set to true, error will be returned.
	WithValuesIsJSON bool
	// ObjectLevel is the nesting level this Type is parsed into.
	// This is only needed for cases where there are the same attribute names for top level and nested objects.
	//
	// Example: a = { "status":"active","user":{"status":"inactive"}}. here status is used multiple times.
	// for the first status the default ObjectLevel is used and for the status inside user ObjectLevel=1 is used
	//
	// For basic columns, this is by default 0. For columns that exist as an attribute on another column object, this should be 1.
	// It then increases by 1 for each level of nesting.
	//
	// NOTE: the ObjectLevel values are conventional.
	// As long as they are different from 0 and are different to each other for types with similar WithName values, it will work:)
	ObjectLevel int
	// Ignore is used to ignore this column when parsing.
	// It should only be used for ignoring non-dependable columns.
	// If this column is ignored and another object Type depends on it, that object will have a null value for this column
	Ignore bool
	// IgnoreEmpty is used to ignore this column if it's value comes as an empty string.
	IgnoreEmpty bool
}

// ApiTest is the struct that holds everything needed to run the test.
// Although there are methods to do all the work, one still can manually modify the fields for specific cases.
type ApiTest struct {
	// Server is the top handler of the server to be tested. It must contain all possible routes
	Server http.Handler
	// Method is the HTTP method of the request
	Method string
	// URL is the URL of the request
	URL string
	// QueryParams is the query params of the request
	QueryParams map[string]string
	// Headers is the headers of the request
	Headers map[string]string
	// Cookies is the cookies of the request
	Cookies []http.Cookie
	// Body is the body of the request in serialized json string
	Body string
	// Response is the response of the request
	Response *httptest.ResponseRecorder
	// ResponseBody is the body of the response in serialized json bytes
	ResponseBody []byte
	// Socket is a web socket toolkit to test web socket connections.
	Socket Socket
}

// ResetResponse is used to reset the response of this object
func (a *ApiTest) ResetResponse() {
	a.Response = httptest.NewRecorder()
}

// InitializeServer accepts the server handler for the test
// It is the first step of creating a test suit.
func (a *ApiTest) InitializeServer(server http.Handler) {
	a.Server = server
}

func (a *ApiTest) getQueryParams() string {
	if len(a.QueryParams) == 0 {
		return ""
	}
	var queryParams bytes.Buffer
	for k, v := range a.QueryParams {
		queryParams.WriteString(k + "=" + v + "&")
	}
	queryParams.Truncate(queryParams.Len() - 1)
	return queryParams.String()
}

// SendRequest is used to send the request proposed by URL Method and Body of this object
func (a *ApiTest) SendRequest() {
	tempUrl := a.URL
	if len(a.QueryParams) > 0 {
		tempUrl = tempUrl + "?" + a.getQueryParams()
	}
	request := httptest.NewRequest(a.Method, tempUrl, bytes.NewBufferString(a.Body))
	for k, v := range a.Headers {
		request.Header.Set(k, v)
	}
	for _, v := range a.Cookies {
		request.AddCookie(&v)
	}
	a.Response = httptest.NewRecorder()
	a.Server.ServeHTTP(a.Response, request)
	a.ResponseBody, _ = io.ReadAll(a.Response.Body)
}

// ParseToJSONString parses the given string to json and returns the json string
func (a *ApiTest) ParseToJSONString(value interface{}) (string, error) {
	bytesValue, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(bytesValue), nil
}

// ReadCell is used to extract a column value with name columnName from table.
// The value is parsed according to parseTo Type.
func (a *ApiTest) ReadCell(table *godog.Table, columnName string, parseTo *Type) (result interface{}, err error) {
	if len(table.Rows) < 2 {
		return "", fmt.Errorf("ReadCell: table has less than 2 rows")
	}
	if columnName == "" {
		return "", fmt.Errorf("ReadCell: columnName is empty")
	}
	for k, v := range table.Rows[1].Cells {
		if table.Rows[0].Cells[k].Value == columnName {
			if parseTo == nil {
				parseTo = &Type{Kind: String}
			}
			return getUnmarshalled(v.Value, *parseTo)
		}
	}
	return "", fmt.Errorf("ReadCell: columnName %s not found", columnName)
}

// ReadCellString is used to extract a string column value with name columnName from table.
func (a *ApiTest) ReadCellString(table *godog.Table, columnName string) (result string, err error) {
	str, err := a.ReadCell(table, columnName, &Type{Kind: String})
	return fmt.Sprintf("%v", str), err
}

func (a *ApiTest) readRow(table *godog.Table, types []Type, rowNo int, removeObjectValues bool) (interface{}, error) {
	if len(table.Rows) < 2 {
		return "", fmt.Errorf("ReadRow: table has less than 2 rows")
	}

	header := table.Rows[0].Cells
	row := map[string]interface{}{}
	types = formatWithNames(types)
	for k, v := range table.Rows[1].Cells {
		columnType := a.getTypeWithName(header[k].Value, types)
		if columnType.Ignore || (columnType.IgnoreEmpty && v.Value == "") {
			continue
		}
		if len(columnType.WithValues) > 0 {
			value, err := getValueAt(rowNo, columnType.WithValues, columnType.WithValuesIsJSON)
			if err != nil {
				return "", err
			}
			row[columnType.WithName] = value
			continue
		}

		unmarshalled, err := getUnmarshalled(v.Value, columnType)
		if err != nil {
			return "", err
		}
		row[columnType.WithName] = unmarshalled
	}
	for _, v := range nonExistingTypes(types, header) {
		if v.WithName == "" || len(v.WithValues) == 0 {
			return "", fmt.Errorf("ReadRow: %v is missing required WithName and/or WithValue", v)
		}
		value, err := getValueAt(rowNo, v.WithValues, v.WithValuesIsJSON)
		if err != nil {
			return "", err
		}
		row[v.WithName] = value
	}

	// parse and include object types
	objectTypes, err := a.getObjectTypes(types)
	if err != nil {
		return "", err
	}

	if err := a.setObjects(objectTypes, row, types, removeObjectValues); err != nil {
		return "", err
	}

	return row, nil
}

// ReadRow is used to extract a row from table.
// you can specify the types you want to parse the row values to.
// if you don't specify the types, the row values will be parsed to string.
// if removeObjectValues is set to true, values that are mapped into objects are trimmed.
func (a *ApiTest) ReadRow(table *godog.Table, types []Type, removeObjectValues bool) (result string, err error) {
	value, err := a.readRow(table, types, 0, removeObjectValues)
	if err != nil {
		return "", err
	}
	byteValue, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(byteValue), nil
}

// ReadRows is used to read multiple rows at once. It uses a.ReadRow to extract the rows.
func (a *ApiTest) ReadRows(rows *godog.Table, types []Type, removeObjectValues bool) (result string, err error) {
	if len(rows.Rows) < 2 {
		return "", fmt.Errorf("ReadRows: table has less than 2 rows")
	}

	var rowsArray []interface{}
	header := rows.Rows[0]
	for i := 1; i < len(rows.Rows); i++ {
		currentRow := rows.Rows[i]

		row, err := a.readRow(&godog.Table{
			Rows: []*messages.PickleTableRow{
				header,
				currentRow,
			},
		}, types, i-1, removeObjectValues)
		if err != nil {
			return "", err
		}
		rowsArray = append(rowsArray, row)
	}
	bytesValue, err := json.Marshal(rowsArray)
	if err != nil {
		return "", err
	}
	return string(bytesValue), nil
}

// ReadRowToBody reads a row, assigns it to a.Body and returns it.
func (a *ApiTest) ReadRowToBody(table *godog.Table, types []Type, removeObjectValues bool) (result string, err error) {
	body, err := a.ReadRow(table, types, removeObjectValues)
	if err != nil {
		return "", err
	}

	a.Body = body

	return body, nil
}

// ReadRowsToBody reads all rows, assigns them to a.Body and returns them.
func (a *ApiTest) ReadRowsToBody(rows *godog.Table, types []Type, removeObjectValues bool) (result string, err error) {
	body, err := a.ReadRows(rows, types, removeObjectValues)
	if err != nil {
		return "", err
	}

	a.Body = body

	return body, nil
}

// ReadRowToMap returns the result from ReadRow as map[string]interface{}
func (a *ApiTest) ReadRowToMap(table *godog.Table, types []Type, removeObjectValues bool) (result map[string]interface{}, err error) {
	dataJSON, err := a.ReadRow(table, types, removeObjectValues)
	if err != nil {
		return
	}

	err = json.Unmarshal([]byte(dataJSON), &result)
	return
}

// ReadRowToMapString returns the result from ReadRow as map[string]string
func (a *ApiTest) ReadRowToMapString(table *godog.Table) (result map[string]string, err error) {
	dataJSON, err := a.ReadRow(table, nil, false)
	if err != nil {
		return
	}

	err = json.Unmarshal([]byte(dataJSON), &result)
	return
}

// ReadRowsToMap returns the result from ReadRows as []map[string]interface{}
func (a *ApiTest) ReadRowsToMap(table *godog.Table, types []Type, removeObjectValues bool) (result []map[string]interface{}, err error) {
	dataJSON, err := a.ReadRows(table, types, removeObjectValues)
	if err != nil {
		return
	}

	err = json.Unmarshal([]byte(dataJSON), &result)
	return
}

// ReadRowsToMapString returns the result from ReadRows as []map[string]string
func (a *ApiTest) ReadRowsToMapString(table *godog.Table) (result []map[string]string, err error) {
	dataJSON, err := a.ReadRows(table, nil, false)
	if err != nil {
		return
	}

	err = json.Unmarshal([]byte(dataJSON), &result)
	return
}

// InitializeTest creates a godog src suit from the featurePath and runs it.
// It is useful for creating go src functions that run godog tests
//
// deprecated: use RunTest
func (a *ApiTest) InitializeTest(t *testing.T, testName, featurePath string, scenarioInitializer func(ctx *godog.ScenarioContext)) {
	options := &godog.Options{
		Paths: []string{
			featurePath,
		},
	}
	godog.BindCommandLineFlags("godog.", options)
	status := godog.TestSuite{
		Name:                testName,
		ScenarioInitializer: scenarioInitializer,
		Options:             options,
	}.Run()
	if status != 0 {
		t.Errorf("Test finished with code: %d", status)
	}
}

// RunTest creates a godog test suit from the given parameters and runs it.
// It is a better implementation of the deprecated InitializeTest function
func (a *ApiTest) RunTest(
	t *testing.T,
	testName string,
	options *TestOptions,
	scenarioInitializer func(ctx *godog.ScenarioContext),
	testSuiteInitializer func(context *godog.TestSuiteContext)) {
	godog.BindCommandLineFlags("godog.", (*godog.Options)(options))
	status := godog.TestSuite{
		Name:                 testName,
		TestSuiteInitializer: testSuiteInitializer,
		ScenarioInitializer:  scenarioInitializer,
		Options:              (*godog.Options)(options),
	}.Run()
	if status != 0 {
		t.Errorf("Test finished with code: %d", status)
	}
}

// CreateTest creates and returns a godog test suit from the featurePath
func CreateTest(testName, featurePath string, scenarioInitializer func(ctx *godog.ScenarioContext)) godog.TestSuite {
	options := &godog.Options{
		Format: "pretty",
		Paths: []string{
			featurePath,
		},
	}
	return godog.TestSuite{
		Name:                testName,
		ScenarioInitializer: scenarioInitializer,
		Options:             options,
	}
}

// SetQueryParam sets a query param for the request.
func (a *ApiTest) SetQueryParam(key, value string) {
	if a.QueryParams == nil {
		a.QueryParams = map[string]string{}
	}
	a.QueryParams[key] = url.QueryEscape(value)
}

// SetHeader sets a header for the request.
func (a *ApiTest) SetHeader(key, value string) {
	if a.Headers == nil {
		a.Headers = map[string]string{}
	}
	a.Headers[key] = value
}

// AddCookie adds a cookie for the request
func (a *ApiTest) AddCookie(cookie http.Cookie) {
	a.Cookies = append(a.Cookies, cookie)
}

// SetBodyMap sets a.Body with the given map after marshalling it into json value.
// If json.Marshal fails for some reason, this function panics.
func (a *ApiTest) SetBodyMap(body map[string]interface{}) {
	js, err := json.Marshal(body)
	if err != nil {
		panic(err) // this is intentional - since we don't expect a marshalling error
	}
	a.Body = string(js)
}

// SetBodyValue sets a.Body with the given value.
// It is the same as a.SetBodyMap(map[string]interface{}{key: value})
func (a *ApiTest) SetBodyValue(key string, value interface{}) {
	a.SetBodyMap(map[string]interface{}{
		key: value,
	})
}
