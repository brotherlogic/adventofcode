# Day 8 Part 1

So we have a seed and some parameters to generate a password

On each step (starting at N=1) we take N letters that start from the Nth letter and copy those in reverse to the end of the streing

So if we have

abcde

we take a and append it

abcdea

then we take bc and reverse it

abcdeacb

then we take cde and reverse it

abcdeacbedc

and we keep doing that until we have a total length specified by the start and the end (60 and 8 here)

so given the start and end we know the length the string needs to be, we apply the algorithm until we've reached the right string length,
then we just pull the password substring out

## Test Data

Seed: abcde
Password start: 60
Password length: 8

Answer: dceacbed