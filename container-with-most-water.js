/**
 * You are given an integer array height of length n. There are n vertical lines drawn such that the two endpoints of the ith line are (i, 0) and (i, height[i]).
 * Find two lines that together with the x-axis form a container, such that the container contains the most water.
 * Return the maximum amount of water a container can store.
 * Notice that you may not slant the container.
 */

var maxArea = function (height) {
  let i = 0;
  let j = height.length - 1;
  let max = 0;

  while (i < j) {
    const width = j - i;
    const left = height[i];
    const right = height[j];
    const waterHeight = left > right ? right : left;
    const area = width * waterHeight;

    if (area > max) {
      max = area;
    }

    if (left >= right) {
      j--;
    } else {
      i++;
    }
  }

  return max;
};
