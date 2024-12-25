package src

import (
	"encoding/json"
	"github.com/tidwall/gjson"
)

// UnmarshalJSONAt finds the json string from 'path' in 'js' and tries to unmarshal it to the given 'v'
func (a *ApiTest) UnmarshalJSONAt(js []byte, path string, v interface{}) error {
	if path == "" {
		return json.Unmarshal(js, v)
	}
	return json.Unmarshal([]byte(gjson.GetBytes(js, path).String()), v)
}

// UnmarshalJSON is the same as a.UnmarshalJSONAt(js, "", v)
func (a *ApiTest) UnmarshalJSON(js []byte, v interface{}) error {
	return a.UnmarshalJSONAt(js, "", v)
}

// UnmarshalResponseBody is the same us a.UnmarshalJSONAt(a.ResponseBody,"", v)
func (a *ApiTest) UnmarshalResponseBody(v interface{}) error {
	return a.UnmarshalJSONAt(a.ResponseBody, "", v)
}

// UnmarshalResponseBodyPath is the same as a.UnmarshalJSONAt(a.ResponseBody, path, v)
func (a *ApiTest) UnmarshalResponseBodyPath(path string, v interface{}) error {
	return a.UnmarshalJSONAt(a.ResponseBody, path, v)
}
