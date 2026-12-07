# Day 7 Part 1

The input is location instructions. Each instruction is of the type:

X is at x,y
Y is x,y from X
Z is between X and Y

where X is at means we define a clear position

Y is x,y defines a relative position of Y from X

Z is between defines a relative position of X and Y (Z is halfway between the two)

and we need to know the location of the SHOVEL

So to solve this we build a map for each location and then do a lookup, resolving sub location as we go recursively.


So for the test data:

A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B

SHOVEL needs F and C

F is known

C needs D
D needs E and B

E is known
B needs A

A is known

and then we recurse backwards to find the location of the SHOVEL

To avoid explosion in recursion we should keep locatiosn globally and update as we resolve locations.

## Test Data

A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B

SHOVEL is at 10185,13797