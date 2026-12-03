# Day 3 Part 2

The same as part 1, except now the squares can be rotated.

So:

.#...
....#
.....
#....
...#.

contains a rotated square.

I think we take a different approach here - since we only need to know about two
trees to know if they make a square what we can do instead is do a two step search
through the array. Step one is left to right, top to bottom. When we find a tree we
count the number of squares it's part of by doing a second left to right top to bottom
search. If we find another tree we see if it makes a square with tree 1 and increment the
count if so, if not we continue searching. We can bound the search is we wish but given
the complexities in angles it might be tricky.

It's O(N^2) but probably not terrible to search through two arrays.

## Test Data

#..#..#
.......
.......
#..#..#
.......
.......
#..#..#

Has 6 squares

..#....
....#..
.#....#
...#...
#....#.
..#....
....#..

Has 6 squares

#.###
.##.#
##.##
.#.#.
.##.#

has 5 squares

#######
#######
#######
#######
#######
#######
#######

has 196 squares