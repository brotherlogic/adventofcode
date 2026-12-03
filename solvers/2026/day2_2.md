# Day 2 Part 2

The next stage requires us to re-arrange the program to get the robot to move the furthest distance.

So the program vrvbvg can re-arranged to rvvvbg to give the maximal distance.

It seems to me that repeating a letter always give the maximal distance and the next maximal is the furthest in the repeating waypoints.

So the solution here should be to re-arrange the program so that we always do the r's, then v's, then b's, then g's, then y's, then o's

So r->v->b->g follows that plan and gives the maximal distance.

The problem here is to (a) re-arrange the program into that ordering, and then compute the distance.

# Test Data

rybryb = 32
vrvbvg = 33
groovyyoyo = 55
roygbvroygbvroygbv = 103
