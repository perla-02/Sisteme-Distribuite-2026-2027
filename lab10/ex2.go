package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	var n, k int

	// Input oku
	fmt.Scan(&n, &k)

	// Node'larin degerleri
	values := make([]float64, n)

	for i := 0; i < n; i++ {
		fmt.Scan(&values[i])
	}

	// Rastgele sayi uretici
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Average Gossip algoritmasi
	for t := 0; t < k; t++ {

		// Rastgele iki farkli node sec
		if n < 2 {
			break
		}

		i := rng.Intn(n)
		j := rng.Intn(n - 1)

		if j >= i {
			j++
		}

		// Iki node'un ortalamasini hesapla
		avg := (values[i] + values[j]) / 2.0

		// Iki node'un degerini guncelle
		values[i] = avg
		values[j] = avg
	}

	// Butun node'lar ayni degere ulasti mi?
	allEqual := true
	epsilon := 0.0000001

	for i := 1; i < n; i++ {
		if values[i]-values[0] > epsilon ||
			values[0]-values[i] > epsilon {
			allEqual = false
			break
		}
	}

	// Son degerleri yazdir
	for i := 0; i < n; i++ {
		fmt.Printf("%.4f", values[i])

		if i < n-1 {
			fmt.Print(" ")
		}
	}

	fmt.Println()

	// Sonucun ayni olup olmadigini kontrol ettik.
	_ = allEqual
}
