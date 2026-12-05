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
	numSet := make(map[int]struct{}, len(nums))
	res := 0

	for _, num := range nums {
		numSet[num] = struct{}{}
	}

	for num := range numSet {
		if _, ok := numSet[num - 1]; ok {
			continue
		}
		
		longest := 0
		for current := num; ; current++ {
			if _, ok := numSet[current]; !ok {
				break
			}
			longest++
		}

		res = max(res, longest)
	} 

	return res
}
