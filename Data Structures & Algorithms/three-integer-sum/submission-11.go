//	threeSum takes a slice of numbers and returns the three indices whose values sum up to zero
//	Lets start by first sort the nums slice. This will make finding the triplets easier
//	We need to do two main things:
//		1. Iterate through each element of the nums slice. 
//		2. For each element, we do another iteration this time take everything remaining in the slice 
//		   besides the currentelement from the first iteration. 
// 	For the inner iteration, we keep two pointers.
//	First pointer at the next element after the outer iteration element
// 	Second pointer at the last element of the remaining slice. 
//	Since we sorted, its easier to tell if we get closer or far off from our target.
// 	Lets use x, y and z to denote the triplets
//	The outer loop gives us the first triplet x.
//	The remaining elements in the slice gives us the both y and z
// 	x is fixed at each iteration and y and z changes after each loop.
// 	At each inner iteration, we check if x + y + z == 0
// 	If the total is greater than zero then it means z must be shifted to left by 1
// 	If total is less than zero then it means y must be shifted to the right by 1
// 	Note that y and z make the left and right pointers of the remaining slice
// 	Once we have a triplet that equals zero, we return the triplets. 
// 	Sorting only works because we return the triplets and not the indices. 
// 	An variant will be to return the indices instead of the actual values

// [-4, -1, -1, 0, 1, 2]

/*
	[-4, -1, -1, 0, 1, 2]
	          i       
	  		        j            
	  				k

	[-1, -1, 2], [-1,0, 1]
 */

import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	triplets := [][]int{}

	for i := range len(nums) - 2 {
		if i > 0 && nums[i] == nums[i - 1] {
			continue
		}

		j := i + 1
		k := len(nums) - 1

		for j < k {
			total := nums[i] + nums[j] + nums[k]

			if total == 0 {
				fmt.Printf("triplets found: [%v, %v, %v]\n", nums[i], nums[j], nums[k])

				triplets = append(triplets, []int{nums[i], nums[j], nums[k]})
				j++

				for nums[j] == nums[j- 1] && j < k {
					j++
				}

				continue
			}

			if total > 0 {
				k--
				continue
			}

			if total < 0 {
				j++
				continue
			}
		}
	}
	return triplets
}
