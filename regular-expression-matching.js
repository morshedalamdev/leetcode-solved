/** Given an input string s and a pattern p, implement regular expression matching with support for '.' and '*' where:
'.' Matches any single character.​​​​
'*' Matches zero or more of the preceding element.
Return a boolean indicating whether the matching covers the entire input string (not partial). */

var isMatch = function (s, p) {
  function match(i, j) {
    if (j == p.length) return i === s.length;

    const first = i < s.length && (s[i] === p[j] || p[j] === ".");

    if (p[j + 1] === "*") {
      return match(i, j + 2) || (first && match(i + 1, j));
    }

    return first && match(i + 1, j + 1);
  }

  return match(0, 0);
};
