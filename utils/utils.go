package utils

import (
	"fmt"
	"runtime"
)

func ErrorWithInfo(msg string, err error) error {
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		return fmt.Errorf("%s: %s", msg, err)
	}

	return fmt.Errorf("[%s:%d] %s: %s\n", file, line, msg, err)
}
