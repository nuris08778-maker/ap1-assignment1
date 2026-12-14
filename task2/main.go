package main

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

var ErrEmpty = errors.New("no ratings")

func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}

func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	c := make([]float64, len(xs))
	copy(c, xs)
	sort.Float64s(c)
	n := len(c)
	if n%2 == 1 {
		return c[n/2], nil
	}
	return (c[n/2-1] + c[n/2]) / 2, nil
}

func MinMax(xs []float64) (lo, hi float64, err error) {
	if len(xs) == 0 {
		return 0, 0, ErrEmpty
	}
	lo, hi = xs[0], xs[0]
	for _, x := range xs {
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	return lo, hi, nil
}

func Histogram(xs []float64) [5]int {
	var h [5]int
	for _, x := range xs {
		r := int(math.Round(x))
		if r >= 1 && r <= 5 {
			h[r-1]++
		}
	}
	return h
}

func TopN(xs []float64, n int) []float64 {
	c := make([]float64, len(xs))
	copy(c, xs)
	sort.Float64s(c)
	result := []float64{}
	for i := len(c) - 1; i >= 0 && len(result) < n; i-- {
		result = append(result, c[i])
	}
	return result
}

func main() {
	ratings := []float64{4.5, 3, 5, 2.5, 4, 5, 3.5, 1, 4.5}
	fmt.Println("ratings:", ratings)

	mean, _ := Mean(ratings)
	median, _ := Median(ratings)
	lo, hi, _ := MinMax(ratings)
	fmt.Printf("mean %.2f, median %.2f, min %g, max %g\n", mean, median, lo, hi)

	h := Histogram(ratings)
	for stars := 5; stars >= 1; stars-- {
		count := h[stars-1]
		fmt.Printf("%d stars | %-4s %d\n", stars, strings.Repeat("#", count), count)
	}

	fmt.Println("top 3:", TopN(ratings, 3))
	fmt.Println("top 20:", TopN(ratings, 20))
	fmt.Println("ratings unchanged:", ratings)

	var empty []float64
	_, err := Mean(empty)
	fmt.Println("Mean(empty):", err)
	_, err = Median(empty)
	fmt.Println("Median(empty):", err)
	_, _, err = MinMax(empty)
	fmt.Println("MinMax(empty):", err)
}
