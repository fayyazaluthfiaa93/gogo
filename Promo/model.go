package model

import "fmt"

type Promo interface {
	Ringkasan() string
}

type PromoOngkir struct {
	Potongan float32
}

type PromoDiskon struct {
	Persen       int
	MinBelakanja float32
}

func (p PromoOngkir) Ringkasan() string {
	return fmt.Sprintf("Gratis Ongkir Sampai dengan %v ", p.Potongan)
}

func (p PromoDiskon) Ringkasan() string{
	return fmt.Sprintf("Diskon %v dengan minimal belanja %v", p.Persen, p.MinBelakanja)
}
