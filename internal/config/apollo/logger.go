package apollo

import (
	"fmt"
	"strings"
)

type apolloLogger struct {
}

func (apolloLogger) Log(kvs ...interface{}) {
	var out []string
	for _, v := range kvs {
		out = append(out, fmt.Sprint(v))
	}
	fmt.Println(strings.Join(out, "|"))
}
