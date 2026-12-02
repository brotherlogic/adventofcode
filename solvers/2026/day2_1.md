# Day 2 Part 1

There's a string which has a list of waypoints using the characters roygbv which repeats infinetly

we are also given a program with a similar string; e.g. "obbvb"

the program tells us which waypoint to travel to, we start at position 0 in the waypoint string

we then travel to the next way point in the string. So if the instruction is "o" we move to the right in
waypoint string. For each movement we count the number of characters. Once the program is complete we can
sum the total movement to get the answer.

So here we build a graph which maps each character in the waypoint to the next one so 'r' to 'o' is a line in
the tree which has a value of 1. 'r' to y has a value of 2 and so on. Once we build the graph we then
just run the program through it to get the total distance

### Test Data

roygbv = 11
vbgyor = 30
vvvvvv = 35