package main

import (
	"fmt"
	"sync"
)

func CekPromo(namaPromo model.Promo, ch chan<- string, wg *sync.WaitGroup){
	defer wg.Done()

	text := fmt.Sprintf("Promo : %v", namaPromo.Ringkasan())

	ch <- text
}

func main() {
	promo := []model.Promo{
		model.PromoDiskon{Persen: 20, MinBelakanja: 100.000},
		model.PromoOngkir{Potongan: 10.000},
		model.PromoDiskon{Persen: 50, MinBelakanja: 500.000},
	}
	ch := make(chan string)
	var wg sync.WaitGroup

	for _, dafPromo := range promo{
		wg.Add(1)
		go CekPromo(dafPromo, ch, &wg)
	}

	go func(){
		wg.Wait()
		close(ch)
	}()

	fmt.Println("Hasil Cek Promo")
	for hasil:= range ch{
		fmt.Println("*", hasil)
	}

	fmt.Println("Done")
}
