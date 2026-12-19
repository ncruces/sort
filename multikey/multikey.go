// Package multikey implements Multikey Quicksort and Quickselect
// (three-way radix quicksort).
//
// This package avoids quadratic behavior by using an exact median byte
// when a bad pivot is detected.
package multikey

const (
	minLen   = 32 // at least 1
	minK     = 4  // at least 1
	minMed3  = 32
	minRatio = 16 // at least 1
	minMed   = minRatio * 8
	maxSkip  = 64
)

// Sort uses the Multikey Quicksort algorithm to sort a slice.
// It uses O(n·log(n) + D) time and O(log(n)) space,
// where D is the total length of the distinguishing prefixes.
func Sort[T ~string | ~[]byte](s []T) {
	sort(s, 0)
}

func sort[T ~string | ~[]byte](s []T, d int) {
	// We could check for len(s) > 1, and use Quicksort all the way down.
	// In practice, insertion sort performs better at small sizes.
	for len(s) > minLen {
		lt, gt, p := partition(s, d)
		left, mid, right := s[:lt], s[lt:gt], s[gt:]
		if p < 0 {
			// Elements at end-of-string are equal; nothing left to sort in mid.
			mid = nil
		}

		// Recursing into the two smaller parts conserves stack space.
		if len(mid) >= len(left) && len(mid) >= len(right) {
			sort(left, d)
			sort(right, d)
			if len(mid) == len(s) {
				d += commonPrefix(mid, d+1)
			}
			s = mid
			d = d + 1
			continue
		}
		sort(mid, d+1)
		if len(left) >= len(right) {
			sort(right, d)
			s = left
		} else {
			sort(left, d)
			s = right
		}
	}
	insertion(s, d)
}

// SortFirst uses the Quickselect and Multikey Quicksort algorithms to sort the first k elements of a slice.
// It uses O(n + k·log(k) + D) time and O(log(n)) space,
// where D is the total length of the distinguishing prefixes examined.
func SortFirst[T ~string | ~[]byte](s []T, k int) {
	if k != 0 {
		Select(s, k-1)
		Sort(s[:k-1])
	}
}

// SortLast uses the Quickselect and Multikey Quicksort algorithms to sort the last k elements of a slice.
// It uses O(n + k·log(k) + D) time and O(log(n)) space,
// where D is the total length of the distinguishing prefixes examined.
func SortLast[T ~string | ~[]byte](s []T, k int) {
	if k != 0 {
		n := len(s) - k
		Select(s, n)
		Sort(s[n+1:])
	}
}

// Select uses the Quickselect algorithm to find element k of the slice,
// partially sorting the slice around, and returning, s[k].
// It uses O(n + D) time and O(1) space,
// where D is the total length of the distinguishing prefixes examined.
func Select[T ~string | ~[]byte](s []T, k int) T {
	// This does a bounds check before making any changes to the slice.
	_ = s[k]

	// We could check for len(s) > 1, and use Quickselect all the way down.
	// In practice, selection sort performs better for small k.
	d := 0
	for k >= minK {
		lt, gt, p := partition(s, d)
		switch {
		case k < lt:
			s = s[:lt]
		case k < gt:
			if p < 0 {
				return s[k]
			}
			if lt == 0 && gt == len(s) {
				d += commonPrefix(s, d+1)
			}
			s = s[lt:gt]
			k -= lt
			d++
		default:
			s = s[gt:]
			k -= gt
		}
	}
	selection(s, k+1, d)
	return s[k]
}

// Partition is the core of the Multikey Quicksort and Quickselect algorithms.
// Returns the boundaries lt and gt such that s[:lt] < p, s[lt:gt] == p,
// and s[gt:] > p at depth d, along with the pivot byte p (-1 for end-of-string).
// It uses O(n) time and O(1) space.
func partition[T ~string | ~[]byte](s []T, d int) (int, int, int) {
	r := len(s) - 1
	p := at(s[r/2], d)

	// For large r, use the median of 3 elements at depth d,
	// as a pivot.
	if r >= minMed3 {
		p = medianOf3(p, at(s[0], d), at(s[r], d))
	}

	lt, gt := dnfPartition(s, d, p)

	// For really large r, check if either outer partition was bad,
	// use the exact median byte as a pivot, and try again.
	if r >= minMed {
		b := r / minRatio
		if !(b < gt && lt < r-b) {
			p = medianByte(s, d)
			lt, gt = dnfPartition(s, d, p)
		}
	}
	return lt, gt, p
}

// DnfPartition implements Dijkstra's Dutch National Flag partition at depth d.
// It uses O(n) time and O(1) space.
func dnfPartition[T ~string | ~[]byte](s []T, d, p int) (lt, gt int) {
	lt, i, gt := 0, 0, len(s)
	for i < gt {
		switch c := at(s[i], d); {
		case c < p:
			s[lt], s[i] = s[i], s[lt]
			lt++
			i++
		case c > p:
			gt--
			s[i], s[gt] = s[gt], s[i]
		default:
			i++
		}
	}
	return lt, gt
}

// Insertion sort is used as the base case for Multikey Quicksort.
// It uses O(n²) comparisons and O(1) space (used for small n).
func insertion[T ~string | ~[]byte](s []T, d int) {
	for i, p := range s {
		for i > 0 && string(p[d:]) < string(s[i-1][d:]) {
			s[i] = s[i-1]
			i -= 1
		}
		s[i] = p
	}
}

// Selection sort is used as the base case for Quickselect.
// It uses O(n·k) comparisons and O(1) space (used for small k).
func selection[T ~string | ~[]byte](s []T, k, d int) {
	for i, p := range s[:k] {
		m := 0
		for j, q := range s[i+1:] {
			if string(q[d:]) < string(p[d:]) {
				m = j + 1
				p = q
			}
		}
		s[i+m] = s[i]
		s[i] = p
	}
}

// At returns the byte at depth d, or -1 if d reaches the end of x.
func at[T ~string | ~[]byte](x T, d int) int {
	if d < len(x) {
		return int(x[d])
	}
	return -1
}

// MedianOf3 returns the median of three byte keys (-1..255).
func medianOf3(a, b, c int) int {
	return a + b + c - min(a, b, c) - max(a, b, c)
}

// MedianByte returns the exact median byte at depth d using a histogram.
// It uses O(n) time and O(1) space.
func medianByte[T ~string | ~[]byte](s []T, d int) int {
	var count [257]int
	for _, x := range s {
		count[at(x, d)+1]++
	}
	sum := 0
	half := len(s) / 2
	for i, c := range count[:256] {
		sum += c
		if sum > half {
			return i - 1
		}
	}
	return 255
}

// CommonPrefix returns the length of a prefix, starting at depth d,
// that is common to all elements of s (which must have at least d bytes).
// It looks no further than maxSkip bytes, so that a call never does
// more work than the partition that precedes it.
// It uses O(n) time and O(1) space.
func commonPrefix[T ~string | ~[]byte](s []T, d int) int {
	ref := s[0][d:]
	ref = ref[:min(len(ref), maxSkip)]
	for _, x := range s[1:] {
		// Shorten ref until it is a prefix of x.
		// It only ever gets shorter, and string equality is fast.
		for !(len(x)-d >= len(ref) && string(x[d:d+len(ref)]) == string(ref)) {
			ref = ref[:len(ref)-1]
		}
	}
	return len(ref)
}
