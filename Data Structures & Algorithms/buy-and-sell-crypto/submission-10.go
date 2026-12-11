// Keep two pointers `l` and `r` both initialized at 0
// Keep iterating whilst r < len(prices)
// Keep a running maxProfit
// At each iteration check update the maxProfit
// If maxProfit < 0 move `l` pointer to r
// Otherwise move `r` pointer
// Return maxProfit

/*
	[10, 1, 5, 6, 7, 1]
	     l
                        r 

	[7, 6, 4, 3, 1]
	 l 
	 r

	 res = 0
*/

func maxProfit(prices []int) int {
	res := 0
	l, r := 0, 0

	for r < len(prices) {
		profit := prices[r] - prices[l]
		res = max(res, profit)

		if profit < 0 {
			l = r
			continue
		}

		r++
	}

	return res
}
