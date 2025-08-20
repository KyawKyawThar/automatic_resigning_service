package daemon

import "fmt"

func RedirectStderr() {
	fmt.Println("do not support redirect panic on windows")
}
