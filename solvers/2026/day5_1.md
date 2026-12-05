# Day 5 Part 1

Okay so this is a kind of coding challenge:

The microwave has buttons where A and B are numbers, and a current value:

[A] apprends A to the current value (though if the value is 0, it is replaced by A)

[*A] mulitplies by A

[/A] divides by A (round down)

[A->B] replaces all instance of A with B in the number

[oct] turns the number into the octal value

[bksp] removes the rightmost character

The game here is to determine all the numbers that can be reached with three presses

We then sum all those nubmers to get the puzzle answer

So this is a tree search where the root of the tree is [0] and then each branch is one of the
buttons applied to the root. Some of the buttons won't work (e.g. 0*9 = 0) so there is some natural pruning

So we build out the tree and then sum up the unique leaf values (we can discard values we've seen before.

So build the tree and then at the same time keep a boolean map of numbers we've seen in each leaf. Once
the tree is complete we then sum the keys in the map

## Test Data

[9] [*9] [/2] [1->9] [oct] [bksp]

leads to the leaves:

0: (no buttons pushed)
1: [9][oct][bksp]
2: [9][/2][/2]
4: [9][/2]
5: [9][oct][/2]
8: [9][*9][bksp]
9: [9]
11: [9][oct]
13: [9][oct][oct]
36: [9][/2][*9]
40: [9][*9][/2]
49: [9][9][/2]
81: [9][*9]
89: [9][*9][1->9]
99: [9][9]
119: [9][oct][9]
121: [9][*9][oct]
143: [9][9][oct]
729: [9][*9][*9]
819: [9][*9][9]
891: [9][9][*9]
999: [9][9][9]

anmd the sum 4268