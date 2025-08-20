package utils

import (
	jsoniter "github.com/json-iterator/go"
)

var (
	Cjson = jsoniter.Config{EscapeHTML: false, SortMapKeys: true, ValidateJsonRawMessage: true, UseNumber: true}.Froze()
)
