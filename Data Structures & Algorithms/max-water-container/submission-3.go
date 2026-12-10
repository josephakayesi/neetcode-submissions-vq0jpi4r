// maxArea takes a slice of integers correspnding to heights and returns the maximum area that can be formed from those heights
// We use two pointers, `l` and `r` starting at either ends of the slice. 
// We keep a running maximun that updates everything we encounter a larger maximum aream
// Calculate the area formed at each iteration.
// Update the area
// Compare `l` and `r` adn shift the pointer that is smaller either right or left. 
// `l` pointer moves towards the right and the `r` pointer move towards the left
// Keep iterating whilst `l` != `r`
// When both pointers are of equal heights we can default to shifting the `l` pointer. 
// We shift the smaller pointer because we expect that a larger area can be formed. 

/* 
					 0 1 2 3 4 5 6 7
	Input: height = [1,7,2,5,4,7,3,6]
					           l           
					 		   r

			res = 36

*/

// 

func maxArea(heights []int) int {
	res := 0
	l, r := 0, len(heights) - 1

	for l != r {
		area := min(heights[l], heights[r]) * (r - l)
		res = max(res, area)

		if heights[l] <= heights[r] {
			l++
			continue
		}

		r--
	}

	return res
}
