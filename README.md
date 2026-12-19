# Sorting algorithms

[![Go Reference](https://pkg.go.dev/badge/image)](https://pkg.go.dev/github.com/ncruces/sort)
[![Go Coverage](https://github.com/ncruces/sort/wiki/coverage.svg)](https://raw.githack.com/wiki/ncruces/sort/coverage.html)

Sorting algorithms implemented in Go.\
Use as a learning resource.\
Clarity and simplicity, not so much performance, are the goals.

## Quicksort

The most interesting (and more practical) algorithm here is Tony Hoare's Quicksort (and Quickselect).
It's flexible, and offers asymptotically optimal algorithms for median finding, top-K, etc.

![quicksort visualization](anims/quick.png)

This version avoids quadratic behavior by using [median-of-ninthers](https://github.com/andralex/MedianOfNinthers)
when a bad pivot is detected:

![median-of-ninthers visualization](anims/ninthers.png)

It adapts to mostly sorted, reversed and low cardinality inputs
by tracking the number of swaps to detect sorted sub-slices.

The algorithm is fully deterministic,
and every step contributes to partially sorting the array.

There's also a naïve parallel version.

## Multikey Quicksort

An implementation of Bentley & Sedgewick's Multikey Quicksort
(three-way radix quicksort) and Quickselect
for `string` and `[]byte` slices.

It partitions elements three ways at a single byte depth using Dijkstra's Dutch national flag partition,
advancing equal keys to the next byte (skipping up to 64 bytes of common prefix when all keys match)
and looping on the largest part to keep stack space at O(log(n)).

To avoid quadratic behavior when a bad pivot is detected,
it computes the exact median byte using a 257-bucket histogram.

Compared to standard Quicksort, it avoids re-comparing shared prefixes,
giving O(n·log(n) + D) worst-case time where D is the total distinguishing prefix length.

## Heapsort

An implementation of Floyd's bottom-up Heapsort (and Heapselect).

![heapsort visualization](anims/heap.png)

## Shellsort

An implementation of Shellsort with the Gonnet & Baeza-Yates gap sequence.

![heapsort visualization](anims/shell.png)

## Credits

Visualizations thanks to:
[`github.com/invzhi/sorting-visualization`](https://github.com/invzhi/sorting-visualization/)