func characterReplacement(s string, k int) int {

	left, right := 0, 0
	maxFreq := 0
	res := 0
	freq := map[byte]int{}

	for right < len(s) {
		lenn := right - left + 1

		freq[s[right]]++
		if freq[s[right]] > maxFreq {
			maxFreq = freq[s[right]]
		}

		if lenn-maxFreq <= k {
			if lenn > res {
				res = lenn
			}
		} else if lenn-maxFreq > k {
			freq[s[left]]--
			left++
		}
		right++
	}
	return res
}
// 1
// AAABABB

// A 4
// B 3
// AAABABA

// XYYX
// X 2
// Y 2

// 1
// VVMMVVMMMMV

// V 5
// M 6