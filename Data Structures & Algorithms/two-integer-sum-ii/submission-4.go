// twoSum take a slice of numbers and a target value and returns the two indices of the numbers that sum to the target
// We keep two pointers,`l` and `r`
// `l` starts at index 0 and `r` starts at index len(nums) - 1
// Since the results require that the index of `l` and `r` are not equal we keep iterating whiles l < r
// At each iteration check if sum of values at `l` and `r` equal to target. 
// If not equal then decide to shift either pointer bydoing the following:
// If total > target:
//		r--
// Else:
//		l++
// Because the question guarantees a value we will always find two indices values that sum up to the target
// You can still return an empty slice for housekeeping 

func twoSum(numbers []int, target int) []int {
	l, r := 0, len(numbers) - 1

	for l < r {
		total := numbers[l] + numbers[r]

		if total == target {
			return []int{l + 1, r + 1}
		}

		if total > target {
			r--
		} else {
			l++
		}
	}

	return []int{}
}
