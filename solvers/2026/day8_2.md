# Day 8 Part 2

So in part 2, we add 100000000000000 to the start value when we determine the password.

So our initial approach of building the password won't work - we don't have the memory to store the whole phrase.

So there must be a way to work backwards from the index to the number that we added - I think there is:

We compute the number of additions required to get the length of string needed

So in

Seed: abcde
Password start: 60
Password length: 8

We have an original length of 5, we then add 1, 2, 3 and so on

so to get to 60 5 + triangle numbers, we we can work out the number of additions and where in the added string the character is,
we then work backwards to resolve this new character down to the base string.

so in

abcdeacb

we know that the c is in the 1dt character in the  2nd addition, so we can resolve it down to the base string

we then go through the password entries and resolve each one down to the base string. And then gets us our password

## Test Data

Seed: abcde
Password start: 60
Password length: 8

but now the answer is edebcaac

