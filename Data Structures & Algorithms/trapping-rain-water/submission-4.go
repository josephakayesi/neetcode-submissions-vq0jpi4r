// trap returns how much rainwater the bars in height can hold.
//
// Approach: two pointers that move toward each other.
// The water above a bar depends on the shorter of the tallest walls
// to its left and right. Whichever side has the lower max is the
// limiting side: its max is guaranteed to be the shorter wall,
// because the other side already has something at least that tall.
// So we can settle that side's bar now and move that pointer inward.
//
// Time: O(n). Space: O(1).
func trap(height []int) int {
	if len(height) < 3 {
		return 0 // fewer than 3 bars can't hold any water
	}

	left, right := 0, len(height)-1
	leftMax, rightMax := height[left], height[right]
	water := 0

	for left < right {
		if leftMax < rightMax {
			left++
			leftMax = max(leftMax, height[left])
			water += leftMax - height[left]
		} else {
			right--
			rightMax = max(rightMax, height[right])
			water += rightMax - height[right]
		}
	}

	return water
}