package main

import (
	"fmt"

	"github.com/pqimpl/clipser/clipboard"
)

func main() {
	listener, err := clipboard.NewListener(func(mime string, content []byte) {
		fmt.Println(mime, string(content))
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	if err := listener.Start(); err != nil {
		fmt.Println(err)
		return
	}
}
