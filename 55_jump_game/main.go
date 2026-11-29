package _5_jump_game

// Forward greedy.
// Running time is O(n), and space complexity is O(1)
// We just store the farthest index that we can reach so far,
// and don't look at other possible steps (greedy).
// Let o_1 < o_2 < ... < o_m = n-1 be the path to reach goal.
// farthest always "stays ahead" optimal steps.
// So there is an optimal way to reach goal, greedy reaches at most m steps.
// There is no optimal solution to get the goal, greedy also cannot reach it.
func canJump(nums []int) bool {
	farthest := 0

	for i, v := range nums {
		if i > farthest {
			return false
		}
		farthest = max(farthest, i+v)
	}
	return true
}

// Backward greedy.
// Time O(n)
// Space O(1)
func canJumpGreedy(nums []int) bool {
	goalIdx := len(nums) - 1

	for i := len(nums) - 1; i >= 0; i-- {
		if nums[i]+i >= goalIdx {
			goalIdx = i
		}
	}
	return goalIdx == 0
}

// DP can also solve
// Time: O(n^2)
// Space: O(n)
func canJumpDP(nums []int) bool {
	reach := make([]bool, len(nums))
	reach[0] = true

	for i, _ := range nums {
		for j := i; j >= 0; j-- {
			if nums[j] >= i-j {
				reach[i] = reach[j]
				if reach[i] {
					break
				}
			}
		}
	}
	return reach[len(nums)-1]
}
