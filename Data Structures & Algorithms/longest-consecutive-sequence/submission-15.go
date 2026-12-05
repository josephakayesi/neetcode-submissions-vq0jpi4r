//	- longestConsecutive takes an array of integers and returns the longest consecutive sequence of elements
//	- Create a map of elements so lookup is O(1)
//	- Iterate through the elements in nums 
// 	- For each element check if it is the start of a sequence 
// 		- (Check if (num - 1) exists)
//		- If exists, then keep increment by 1 and check if that next value exists whilst keeping a running count
// 		- If it doesn't exists simply move to the next element
//	- Reutrn the count as the longest consecutive sequence

func longestConsecutive(nums []int) int {
	// var numsMap map[int]struct{}
	numsMap := map[int]struct{}{}
	res := 0

	for _, num := range nums {
		if _, ok := numsMap[num]; ok {
			continue
		}

		numsMap[num] = struct{}{}
	}

	for num, _ := range numsMap {
		longest := 0

		if _, ok := numsMap[(num - 1)]; ok {
			continue
		}

		current := num
		for _, ok := numsMap[current]; ok; _, ok = numsMap[current] {
			longest += 1
			current++
		}

		res = max(res,longest)
	}

	return res
}
