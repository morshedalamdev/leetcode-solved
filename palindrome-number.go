package main

// Given an integer x, return true if x is a palindrome, and false otherwise.

/* An integer is a palindrome when it reads the same forward and backward.

For example, 121 is a palindrome while 123 is not. */

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}

	org, rev := x, 0

	for org > 0 {
		rev = rev*10 + org%10

		org /= 10
	}

	return rev == x
}
