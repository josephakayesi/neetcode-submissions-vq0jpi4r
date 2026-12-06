//	- isPalindrome takes a strings and returns a boolean that identifies the string as either a palindrome or not
//	- Keep two pointers. One at the start of the string and one at the end of the string
// 	- Lets call the poiners `start` and `end`
//	- Start iterates from the left towards the right, and end iterates from the right towards the left
//	- keep iterating whilest start >= end 
// 	- At each iteration compare the characters of start and end
// 	- If there is a mismatch return false
// 	- If there is no mismatch at the end of the iteration then return True
//	- Since we only need to compare alphanumeric characters we only compare when both characters are alphanumeric otherwise we shift by 1 for the invalid character.

func isPalindrome(s string) bool {
	start, end := 0, len(s) - 1

	for start <= end {
		left := rune(s[start])
		right := rune(s[end])

		if !(unicode.IsLetter(left) || unicode.IsDigit(left)) {
			start++
			continue
		}

		if !(unicode.IsLetter(right) || unicode.IsDigit(right)) {
			end-- 
			continue
		}

		if unicode.ToLower(left) != unicode.ToLower(right) {
			return false
		}

		start++
		end--
	}

	return true
}
