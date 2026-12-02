func productExceptSelf(nums []int) []int {
	// Keep a `prefix` and a `postfix` array
	// For the prefix array go from left -> right and do the following:
	//	- At each element calculate the running product of previous elements
	// For the postfix array we move from right -> left and do the following:
	//	- At each element calculate the running product of previous elements
	// Iterate through prefix and postfix 
	// Input: nums = [1 ,2, 4, 6]
	// prefix = [1, 2, 8, 48]
	// postfix = [48, 48, 24, 6]

	size := len(nums)
	prefix := make([]int, size)
	postfix := make([]int, size)
	results := make([]int, size)

	prev := 1
	for x, _ := range nums {
		prefix[x] = nums[x] * prev
		prev = prefix[x]
	}

	prev = 1
	for y := len(nums) - 1; y >= 0; y-- {
		postfix[y] = nums[y] * prev
		prev = postfix[y]
	}

	for z := range len(nums) {
		if z == 0 {
			results[z] = 1 * postfix[z + 1]
			continue
		}

		if z == len(nums) - 1 {
			results[z] = 1 * prefix[z - 1]
			continue
		}

		results[z] = prefix[z - 1] * postfix[z + 1]
	}

	return results
}

