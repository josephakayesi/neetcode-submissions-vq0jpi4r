// Start with two pointers: left and right
// Iterate whilst right pointer is in bounds
// Check left pointer and right pointer. 
// Keep a running amount of water whilst left < right.
// If left is zero then move left forwards as an empty left wall cannot contain water. 
// When right is >= left then add the current running amount to the total. 
// That means at that instant water can be trapped. 
// Once we add trapped water to the total, move left pointer to right and continue the iteration until right is out of bounds 

func trap(height []int) int {
	if len(height) == 0 {
		return 0
	}

	res := 0
	l, r := 0, len(height) - 1
	maxL, maxR := height[l], height[r]

	for l < r {
		if maxL < maxR {
			l++
			maxL = max(maxL, height[l])
			res += maxL - height[l]
		} else {
			r--
			maxR = max(maxR, height[r])
			res += maxR - height[r]
		}
	}

	return res
}
