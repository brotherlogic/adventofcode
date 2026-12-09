# Day 9 Part 1

So we get an incomplete map with:

# being obstruction
F is a below and right connector
7 is a below and left connector
L is an above and right connector
J is an above and left connector
| is an above and below connector
- is a left and right connector
. is unknown

There are two steps - one is first that we fill out all the unknown spots
and replace them with the given character if we can - not all unknown spots can be replaced.

Once we've done that we compute the microseconds required to print

| = 2
-  = 3
F = 5
7 = 7
L = 11
J = 13

we muliply the character time by 1 + y coordinate + 1000*x coordinate

Where the x,y starts at 0,0 and goes to the length and height of the board.

So we do this in two steps:

In the initial phase we go through each character in the board and see if there's a definitive
answer to placement.

So in this board:

...#..
......
F...F.
L..7..
......
...#..

the top left corner must be F (and all the corners can be placed. The character to the left of the
obstruction must be 7 (since we can pass an obstruction, nor can the line leave the board. But the
character below that 7 is unknown since it could be | J or L.

We do this character by character - looking at the surrounding tiles to figure out if we can determine
the given tile. Since setting a tile leads to new information, everytime we set a tile we must additionally
see if we can set any of the surrounding tiles (recursively). That way we'll fill out the whole board. Once
we reach the end of the search, we can compute the cost of the board

## Test Data

...#..
......
F...F.
L..7..
......
...#..

leads to 290521

F-7
|#|
L-J

leads to 50104

..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........

leads to 1853455