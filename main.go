package main

import (
	"fmt"
	"math"
)

func f(x float64) float64 {
	return math.Sin(x)
}

func Trapezoidal(a, b float64, n int) float64 {

	h := (b - a) / float64(n)
	sum := 0.0

	for i := 1; i < n; i++ {
		xi := a + float64(i)*h
		sum += f(xi)
	}

	area := h / 2 * (f(a) + 2*sum + f(b))
	return area
}

func Simpson(a, b float64, n int) float64 {

	if n%2 != 0 {
		fmt.Println("n must be even for Simpson rule")
		return 0
	}

	h := (b - a) / float64(n)

	sumOdd := 0.0
	sumEven := 0.0

	for i := 1; i < n; i++ {
		xi := a + float64(i)*h

		if i%2 == 0 {
			sumEven += f(xi)
		} else {
			sumOdd += f(xi)
		}
	}

	area := h / 3 * (f(a) + 4*sumOdd + 2*sumEven + f(b))

	return area
}

func Simpson38(a, b float64, n int) float64 {

	if n%3 != 0 {
		fmt.Println("n must be divisible by 3 for Simpson 3/8")
		return 0
	}

	h := (b - a) / float64(n)

	sum3 := 0.0
	sum2 := 0.0

	for i := 1; i < n; i++ {
		xi := a + float64(i)*h

		if i%3 == 0 {
			sum2 += f(xi)
		} else {
			sum3 += f(xi)
		}
	}

	return 3 * h / 8 * (f(a) + 3*sum3 + 2*sum2 + f(b))
}

func Boole(a, b float64, n int) float64 {

	if n%4 != 0 {
		fmt.Println("n must be divisible by 4 for Boole")
		return 0
	}

	h := (b - a) / float64(n)

	sum32 := 0.0
	sum12 := 0.0
	sum14 := 0.0

	for i := 1; i < n; i++ {
		xi := a + float64(i)*h

		if i%4 == 0 {
			sum14 += f(xi)
		} else if i%2 == 0 {
			sum12 += f(xi)
		} else {
			sum32 += f(xi)
		}
	}

	return 2 * h / 45 *
		(7*(f(a)+f(b)) + 32*sum32 + 12*sum12 + 14*sum14)
}

func Weddle(a, b float64, n int) float64 {

	if n%6 != 0 {
		fmt.Println("n must be divisible by 6 for Weddle")
		return 0
	}

	h := (b - a) / float64(n)
	sum := 0.0

	for i := 0; i <= n; i++ {

		xi := a + float64(i)*h
		yi := f(xi)

		if i == 0 || i == n {
			sum += yi
		} else if i%6 == 3 {
			sum += 6 * yi
		} else if i%2 == 1 {
			sum += 5 * yi
		} else {
			sum += yi
		}
	}

	return 3 * h / 10 * sum
}

func main() {

	a := 0.0
	b := math.Pi / 2
	exact := 1.0

	nTrap := 10
	n13 := 10
	n38 := 12
	nB := 12
	nW := 12

	trap := Trapezoidal(a, b, nTrap)
	s13 := Simpson(a, b, n13)
	s38 := Simpson38(a, b, n38)
	boole := Boole(a, b, nB)
	weddle := Weddle(a, b, nW)

	fmt.Println("Trapezoidal:", trap, "n =", nTrap, "error =", math.Abs(exact-trap))
	fmt.Println("Simpson 1/3:", s13, "n =", n13, "error =", math.Abs(exact-s13))
	fmt.Println("Simpson 3/8:", s38, "n =", n38, "error =", math.Abs(exact-s38))
	fmt.Println("Boole:      ", boole, "n =", nB, "error =", math.Abs(exact-boole))
	fmt.Println("Weddle:     ", weddle, "n =", nW, "error =", math.Abs(exact-weddle))
	fmt.Println("Exact:      ", exact)
}
