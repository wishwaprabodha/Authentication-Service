package utils

import (
	"strconv"
	"strings"
)

func StringToInt(s string) int {
	value, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return value
}
func StringToFloat(s string) float64 {
	value, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic(err)
	}
	return value
}

func IntToString(i int) string {
	return strconv.Itoa(i)
}

func SplitString(s, sep string) []string {
	return strings.Split(s, sep)
}
