# Day 3 Part 1

So this ones about trees and squares - the input is a 2x2 grid which has trees on it '#' or nothing '.'

What we do is build out the grid as a 2x2 array using 0 for nothing and 1 for a tree. Starting in the left hand
corner we then scan the array line by line and row by row. If we find a tree we then traverse the line to find the
next tree on the right - this is apotential square. If we can find two other trees in rows below we've found a square
and we can increment our square count. We keep traversing right until we've reached either the end of the line, or
we've exceeded the number of rows remaining.

The answer here is the number of squares in the map

## Test Data

#...#
.....
.....
.....
#...#

1 square

.#..#
.....
.....
.#..#
.....

1 square

.....
.....
.##..
.##..
.....

1 square

#.###
.##.#
##.##
.#.#.
.##.#

1 square


#..#
.##.
.##.
#..#

2 squares

#...#
.....
..#.#
.....
#.#.#

2 squares

#...#..
.......
..#...#
.......
#...#..
.......
..#...#

2 squares

.##..
.##.#
.....
#.##.
..##.

2 squares

#.#.#
.....
#.#.#
.....
#.#.#

5 squares

#####
#####
#####
#####
#####

30 squares
