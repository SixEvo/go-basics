package main

import "fmt"

type Game struct {
	Title string
	Price int
}

func calcSale(price float64) float64 {
	return price * 0.80
}
func main() {
	store := map[string]Game{
		"Squad": {Title: "Squad", Price: 1890},
		"CS2":   {Title: "CS2", Price: 1100},
	}
	g, ok := store["Squad"]
	if ok {
		discountPrice := calcSale(float64(g.Price))
		fmt.Printf("Цена со скидкой: %.2f руб.\n", discountPrice)
	}
}
