# Day 9 Part 2

In Part 2 we need to take our partially solved map from part 1 and then complete the board - it should form one complete circuit - i.e. the trace should be a loop covering each square.

So once we have our partially complete board, we can do a tree search to find all the other positions, so starting in the top left, we follow the trace and each time we meet an
unknown tile, we search through the available options - if the search is unable to find a candidate tile we backtrack. If we are able to place each tile and there are no unknown
spots left then we are complete and compute the cost of the board, as in Part 1.

We do the search in classic depth first, holding each possibility in each node, trying each one and then backtracking with failure if we can't place a tile.

## Test Data

...#..
......
F...F.
L..7..
......
...#..


leads to

F-7#F7
L7|FJ|
FJLJFJ
L7F7L7
FJ|L7|
L-J#LJ with a cost of 662985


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

leads to

F7F-7F7F-7
|||FJ||L7|
||||FJL-J|
|LJLJF---J
L--7#L---7
F--JF-7F7|
|F7#L7||||
|||F7|LJLJ
|||||L---7
LJLJL----J with a cost of 2663193