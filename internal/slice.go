package internal

import "fmt"

func Map[A, B any](sl []A, fn func(A) B) []B {
	res := make([]B, 0, len(sl))
	for _, v := range sl {
		res = append(res, fn(v))
	}
	return res
}

func MapToString[A fmt.Stringer](sl []A) []string {
	return Map(sl, func(v A) string { return v.String() })
}

func MapAsString[A ~string](sl []A) []string {
	return Map(sl, func(v A) string { return string(v) })
}
