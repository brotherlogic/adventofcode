# Day 5 Part 2

The difference in part 2 is that we want to know eveery possible number - i.e. that we have unlimited button presses

We are limiting the numbers to 4 digits, if we press a button that cause the number to exceed 4 digits it does nothing.

For this, we can use the same tree technique we used before, the difference here is that we just to a depth first expansion of the
tree and we stop searching when we reach a number we've seen.

I'm a little worried that we're going to expand the tree too much, but we'll cross that bridge when we get to it.

## Test Data

[9] [*9] [/2] [1->9] [oct] [bksp] has a sum value of 35332647