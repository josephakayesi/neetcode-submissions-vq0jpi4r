func productExceptSelf(nums []int) []int {
	// Keep a `prefix` and a `postfix` array
	// For the prefix array go from left -> right and do the following:
	//	- At each element calculate the running product of previous elements
	// For the postfix array we move from right -> left and do the following:
	//	- At each element calculate the running product of previous elements
	// Iterate through prefix and postfix 
	// Input: nums = [1 ,2, 4, 6]
	// res = [1 ,2, 4, 6]
	// prefix = [1, 2, 8, 48]
	// postfix = [48, 48, 24, 6]

	n := len(nums)
	res := make([]int, n)

	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}

	return res
}

/*
func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)

	// Pass 1: res[i] = product of everything to the LEFT of i
	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	// Pass 2: multiply in the product of everything to the RIGHT of i
	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}

	return res
}
*/

