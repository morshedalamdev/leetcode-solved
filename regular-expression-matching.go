package main

/* Given an input string s and a pattern p, implement regular expression matching with support for '.' and '*' where:
'.' Matches any single character.​​​​
'*' Matches zero or more of the preceding element.
Return a boolean indicating whether the matching covers the entire input string (not partial). */

func isMatch(s string, p string) bool {
	memo := make(map[[2]int]bool)

	var match func(i, j int) bool

	match = func(i, j int) bool {
		key := [2]int{i, j}

		if value, exists := memo[key]; exists {
			return value
		}

		if j == len(p) {
			return i == len(s)
		}

		first := i < len(s) && (s[i] == p[j] || p[j] == '.')

		var result bool

		if j+1 < len(p) && p[j+1] == '*' {
			result = match(i, j+2) || (first && match(i+1, j))
		} else {
			result = first && match(i+1, j+1)
		}

		memo[key] = result

		return result
	}

	return match(0, 0)
}
