# Day 6 Part 1

In this puzzle we are given a list of connections between points in a grid so:

7-8

means that grid location 7 is connected horizontally or vertically to grid location 8

6-9,8

means that grid location 6 is connected horizontally or vertically to grid location 9 and 8

We have to find the middle of the grid.

What we do here is build a map of connectivity by going through each individual connection
and building out a map of [n] -> [a,b,c], so a map to an array of numbers.

So when we find 7-8 we add 8 to the array under key 7 (if not already present), and add 7 to
the array under key 8 (if not already present).

We know the size of the square since (a) we know it's a square and (b) it's numbered sequentially.

And we know that a corner is going to be any number that only has 2 neigbours

so we:

1. locate a corner

And then from that corner build out the whole square by adding in it's neighbours until we've found the
middle square and then we return that value.

So for:

7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3

we build out our map and find that:

2 -> 5,9

so 2 is a corner and it's neighbours are 5 and 9, we then ahve:

2-5
|
9

5 -> 7,6,2
9 -> 2,4,6

so we know that 6 is the center piece and 7 is the next along from 5 and 4 is the next along from 9

2-5-7
| |
9-6
|
4

We can continue filling the square out in this fashion, but since we now that the square is 3x3 (max is 9), we
know that 6 is the center value.

## Test data

7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3


middle of this grid is 6.