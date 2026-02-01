package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
)

func sqrt(x float64) string {
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	}
	return lim
}

func main() {
	// While trong Go
	i := 1
	for {
		fmt.Println("While is running")

		if i == 5 {
			break
		}

		i += 1
	}

	// Sqrt
	fmt.Println(sqrt(2), sqrt(-4))

	// Pow mu~
	fmt.Println(
		pow(3, 2, 10),
		pow(3, 3, 20),
	)

	// Switch case
	fmt.Print("Go runs on")
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("OS X.")
	case "linux":
		fmt.Println("Linux.")
	default:
		// freebsd, openbsd,
		// plan9, windows...
		fmt.Printf("%s.\n", os)
	}

	fmt.Println("When's Saturday?")
	today := time.Now().Weekday()
	switch time.Saturday {
	case today + 0:
		fmt.Println("Today.")
	case today + 1:
		fmt.Println("Tomorrow.")
	case today + 2:
		fmt.Println("In two days.")
	default:
		fmt.Println("Too far away.")
	}

	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("Good morning!")
	case t.Hour() < 17:
		fmt.Println("Good afternoon.")
	default:
		fmt.Println("Good evening.")
	}

	/////////// Defer
	// Thuc thi ngay truoc khi ham ket thuc
	// stacking defer
	fmt.Println("counting")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	// defer fmt.Println(0)
	// defer fmt.Println(1)
	// defer fmt.Println(2)
	// defer fmt.Println(3)
	// defer fmt.Println(4)
	// defer fmt.Println(5)
	// defer fmt.Println(6)
	// defer fmt.Println(7)
	// defer fmt.Println(8)
	// defer fmt.Println(9)

	fmt.Println("done")
}
