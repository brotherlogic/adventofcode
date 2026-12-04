# Day 4 Part 1

So we have barcodes which consist of a list of characters r, o, y, g, b, v

And we're looking for the shortest repeating pattern that produces the full barcode.

So for rgbrgbrgbr we can reprint rgb over and over and get the string.

Some have gaps so ?rv where ? represents any of the colours - for this we can repeat
vr and get the full string so the answer is 2.
So a few things here:

1. we can limit the set of characters to those present in the string (ignoring the question marks).

2. The mininum length of the string is the number of unique characters

Given this we can start at the minum length, and loop through subsequent length. We
break the string into pieces of size N (with ?? padding for the final piece if it's
not long enough. We then look through each piece, if we have two clashing letters
then we need a longer substring. If we have no clashing characters (where ? cannot
clash), then we have found the length

so for o??v???y we would start at 3:

3 -> o??|v??|?y? CLASH at position 0
4 -> o??v|???y|  CLASH at position 3
5 -> o??v?|??y?? NO CLASH - so the answer is 5

We have a list of barcodes and we sum tthe total

## Test Data

rgbrgbrgbr = 3
?rv = 2
o??v???y = 5
??bg?v?? = 4
??b????? = 1


For the set:

rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???

The asnwer is 16 (3 + 2 + 5 + 4 + 1 + 1)