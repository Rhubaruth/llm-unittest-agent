# Shanon.go
This file contains a function (and helper functions)
to split a list of numbers in "shanon" way.

## ShanonGroups
- numbers *list.List -- is the input list of numbers that are split into groups
- splits int -- number of groups the input list is split into
- :return: *list.List -- return list of lists

The "shanon" splitting means that the input list (parameter numbers) is sorted in descending order.
Then there are chosen N splits (parameter splits) in such a way,
that each group sums are as equal as possible.
