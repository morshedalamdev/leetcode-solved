// Given an integer x, return true if x is a palindrome, and false otherwise.

/** An integer is a palindrome when it reads the same forward and backward.

For example, 121 is a palindrome while 123 is not. */
var isPalindrome = function (x) {
  if (x < 0) return false;

  let org = x;
  let rev = 0;

  while (org > 0) {
    rev = rev * 10 + (org % 10);

    org = Math.floor(org / 10);
  }
  console.log(rev);

  return rev === x;
};

isPalindrome(121);
