package main

import (
	"fmt"
	"strconv"
	"strings"
)

func convert(n int) int {
	binaryStr := strconv.FormatInt(int64(n), 2)
	return strings.Count(binaryStr, "1")
}

func main() {
	n := 123
	result := convert(n)
	fmt.Println(result)
}
