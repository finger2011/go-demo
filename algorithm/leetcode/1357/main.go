package main

func main() {

}

type Cashier struct {
	n        int
	discount int
	products []int
	prices   []int
	priceMap map[int]int
	pos      int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	count := len(products)
	priceMap := make(map[int]int, count)
	for i := range products {
		priceMap[products[i]] = prices[i]
	}
	return Cashier{
		n:        n,
		discount: discount,
		products: products,
		prices:   prices,
		priceMap: priceMap,
		pos:      0,
	}
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	var price int
	for i, p := range product {
		price += this.priceMap[p] * amount[i]
	}
	this.pos++
	if this.pos%this.n == 0 {
		return float64(price) * float64(100-this.discount) / 100
	}
	return float64(price)
}

/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */
