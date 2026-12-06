# Day 6 Part 2

Ah okay - so now we know the coordinate locations of three of lights:

1 -> 47,30
2 -> 29,59
3 -> 56,35

And given that we have to find the coordinates of the light with ID 2026

So if we find the location in our grid of 1 and 2026 then we know the offset between the two
as X and Y. We then look at the existing elements and work out how the offset relates to our
version of the grid (which may be in the wrong orientation.

2-5-7
| | |
9-6-8
| | |
4-1-3

So here if 1 is at 11,20, 2 is at 10,22 and 3 is at 12,20 and we want to know where 7 is:

we know 1->7 is +1,-2  but we also know that 1->2 is -1,-2 and we know 1->3 is 1,0 so we know
that our version inverted on the horizontal axis (since 1->2 is -1,+2 but ours has it -1,-2)
so 7 must be at +1,+2 from 1 so -> 12,22

## Test Data

7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3

and

1 -> 11,20
2 -> 10,22
3 -> 12,20

so 7 is at 12,22


