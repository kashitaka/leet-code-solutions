package _899_merge_triplets_to_form_target_triplet

// O(3n) = O(n)
func mergeTriplets(triplets [][]int, target []int) bool {
	checks := [][]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}}
	// 3 times loop
	for _, check := range checks {
		i, j, k := check[0], check[1], check[2]
		found := false
		// scan n triplets
		for _, triplet := range triplets {
			if triplet[i] == target[i] &&
				triplet[j] <= target[j] &&
				triplet[k] <= target[k] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
