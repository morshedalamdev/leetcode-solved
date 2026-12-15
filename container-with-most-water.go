package main

/*
 * You are given an integer array height of length n. There are n vertical lines drawn such that the two endpoints of the ith line are (i, 0) and (i, height[i]).
 * Find two lines that together with the x-axis form a container, such that the container contains the most water.
 * Return the maximum amount of water a container can store.
 * Notice that you may not slant the container.
 */

func maxArea(height []int) int {
	result, i, j := 0, 0, len(height)-1

	for i < j {
		left, right := height[i], height[j]
		area := (j - i) * min(left, right)
		result = max(result, area)

		if left >= right {
			j--
		} else {
			i++
		}
	}

	return result
}
