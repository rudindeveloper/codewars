package main

import (
	"fmt"
	"strings"
)

func Check(text, end string) bool {
	return strings.HasSuffix(text, end)
}

func main() {
	fmt.Println(Check("Andrey", "ey"))
}
