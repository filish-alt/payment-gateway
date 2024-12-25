package src

import (
	"fmt"
	"github.com/tidwall/gjson"
	"reflect"
)

// AssertBodyColumn compares a column name in body with value
// if name is a nested key in an object, it should be formatted as,
// eg: 'error.message' for object 'error' that has field 'message'
func (a *ApiTest) AssertBodyColumn(name string, value interface{}) error {
	bodyValue := gjson.Get(string(a.ResponseBody), name).Value()
	if !reflect.DeepEqual(bodyValue, value) {
		return fmt.Errorf("got %v, want %v", bodyValue, value)
	}
	return nil
}

// AssertArrayContains checks if the array specified by arrayName contains 'value'
func (a *ApiTest) AssertArrayContains(arrayName string, value interface{}) error {
	arrayValues := gjson.Get(string(a.ResponseBody), arrayName).Array()
	for _, arrayValue := range arrayValues {
		if reflect.DeepEqual(arrayValue.Value(), value) {
			return nil
		}
	}
	return fmt.Errorf("expected %v to contain %v", string(a.ResponseBody), value)
}

// AssertEqual is used to check for equality of got and want
func (a *ApiTest) AssertEqual(got, want interface{}) error {
	if !reflect.DeepEqual(got, want) {
		return fmt.Errorf("got %v, want %v", got, want)
	}
	return nil
}

// AssertStatusCode is the same as AssertEqual(a.Response.Code, want)
func (a *ApiTest) AssertStatusCode(want int) error {
	return a.AssertEqual(a.Response.Code, want)
}

// AssertBodyContains checks if the response body contains all columns in want
func (a *ApiTest) AssertBodyContains(want string) error {
	if !gjson.Valid(want) {
		return fmt.Errorf("invalid body: %s", want)
	}
	var failed bool
	gjson.Parse(want).ForEach(func(key, want gjson.Result) bool {
		got := gjson.Get(string(a.ResponseBody), key.String())
		if got.String() != want.String() {
			failed = true
			return false
		}
		return true
	})
	if failed {
		return fmt.Errorf("expected %s to contain %s", string(a.ResponseBody), want)
	}
	return nil
}

// AssertBodyInResponse is the same as a.AssertBodyContains(a.Body)
func (a *ApiTest) AssertBodyInResponse() error {
	return a.AssertBodyContains(a.Body)
}

// AssertMatchingColumns tests if columns found in both got and want contains the same data
func (a *ApiTest) AssertMatchingColumns(got, want string) error {
	if !gjson.Valid(want) {
		return fmt.Errorf("invalid body: %s", want)
	}
	var failed bool
	gjson.Parse(want).ForEach(func(key, want gjson.Result) bool {
		gotKey := gjson.Get(string(got), key.String())
		if gotKey.Exists() && gotKey.String() != want.String() {
			if gotKey.Type == gjson.JSON && want.Type == gjson.JSON {
				if err := a.AssertMatchingColumns(gotKey.String(), want.String()); err != nil {
					failed = true
					return false
				}
				return true
			}
			failed = true
			return false
		}
		return true
	})
	if failed {
		return fmt.Errorf("expected %s to contain %s", string(a.ResponseBody), want)
	}
	return nil
}

// AssertBodyColumnsMatch is the same as a.AssertMatchingColumns(a.Body)
func (a *ApiTest) AssertBodyColumnsMatch() error {
	return a.AssertMatchingColumns(string(a.ResponseBody), a.Body)
}

// AssertColumnExists checks if a column with the specified name exists
func (a *ApiTest) AssertColumnExists(columnName string) error {
	body := string(a.ResponseBody)
	if !gjson.Get(body, columnName).Exists() {
		return fmt.Errorf("column %s does not exist in %s", columnName, body)
	}
	return nil
}

// AssertPathValue checks if the value in `path` of `json` is equal to the value in `path2` of `json2`
// It will not check for array disordering!
func (a *ApiTest) AssertPathValue(json string, path, json2, path2 string) error {
	value1 := gjson.Get(json, path)
	value2 := gjson.Get(json2, path2)
	if !value1.Exists() || !value2.Exists() {
		return fmt.Errorf("path %s or %s does not exist in %s or %s", path, path2, json, json2)
	}
	if !reflect.DeepEqual(value1.Value(), value2.Value()) {
		return fmt.Errorf("path %s in %s does not match %s in %s", path, json, path2, json2)
	}
	return nil
}

// AssertPathValueInResponse is the same as a.AssertPathValue(json, path, string(a.ResponseBody), responsePath)
func (a *ApiTest) AssertPathValueInResponse(json, path, responsePath string) error {
	return a.AssertPathValue(json, path, string(a.ResponseBody), responsePath)
}

// AssertPathValueOfBodyInResponse is the same as a.AssertPathValue(a.Body, bodyPath, string(a.ResponseBody), responsePath)
func (a *ApiTest) AssertPathValueOfBodyInResponse(bodyPath, responsePath string) error {
	return a.AssertPathValue(a.Body, bodyPath, string(a.ResponseBody), responsePath)
}

// AssertStringValueOnPath checks if data in "path" of "json" is equal to "value"
func (a *ApiTest) AssertStringValueOnPath(json, path, value string) error {
	return a.AssertPathValue(json, path, fmt.Sprintf(`{"value": "%s"}`, value), "value")
}

// AssertStringValueOnPathInResponse is the same as a.AssertStringValueOnPath(string(a.ResponseBody), path, value)
func (a *ApiTest) AssertStringValueOnPathInResponse(path, value string) error {
	return a.AssertStringValueOnPath(string(a.ResponseBody), path, value)
}

// AssertResponseHeader checks if the response header contains the specified key and value
func (a *ApiTest) AssertResponseHeader(key, value string) error {
	if a.Response.Header().Get(key) != value {
		return fmt.Errorf("expected header %s to be %s", key, value)
	}
	return nil
}

// AssertRedirectURL checks if the response is a redirect to the specified location
// It ignores query parameters
func (a *ApiTest) AssertRedirectURL(location string) error {

	url := a.GetTrimmedRedirectURL()
	if url != location {
		return fmt.Errorf("expected redirect to %s, got %s", location, url)
	}
	return nil
}

// AssertRedirectURLQueryParam checks if the response is a redirect to some location with the specified query parameter
func (a *ApiTest) AssertRedirectURLQueryParam(key, value string) error {
	params := a.GetRedirectURLQueryParams()
	if params[key] != value {
		return fmt.Errorf("expected param %s to be %s, got %s", key, value, params[key])
	}
	return fmt.Errorf("expected redirect to have query param %s=%s", key, value)
}

// AssertRedirectURLQueryParams checks if the response is a redirect to some location with the specified query parameters
func (a *ApiTest) AssertRedirectURLQueryParams(queryParams map[string]string) error {
	for key, value := range queryParams {
		if err := a.AssertRedirectURLQueryParam(key, value); err != nil {
			return err
		}
	}
	return nil
}

// AssertRedirectURLAndQueryParams checks if the response is a redirect to the specified location with the specified query parameters
func (a *ApiTest) AssertRedirectURLAndQueryParams(location string, queryParams map[string]string) error {
	if err := a.AssertRedirectURL(location); err != nil {
		return err
	}
	for key, value := range queryParams {
		if err := a.AssertRedirectURLQueryParam(key, value); err != nil {
			return err
		}
	}
	return nil
}
