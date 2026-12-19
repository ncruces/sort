package multikey

import (
	"bytes"
	"flag"
	"iter"
	"math/rand"
	"os"
	"slices"
	"strings"
	"testing"

	. "github.com/ncruces/sort/internal"
)

func TestMain(m *testing.M) {
	_ = flag.Set("test.benchtime", "1x")
	os.Exit(m.Run())
}

func TestSort(t *testing.T) {
	for name, list := range testStrings(100_000) {
		t.Run(name, func(t *testing.T) {
			Sort(list)
			if !slices.IsSorted(list) {
				t.FailNow()
			}
		})
	}
}

func TestSortFirst(t *testing.T) {
	for name, list := range testStrings(100_000) {
		t.Run(name, func(t *testing.T) {
			SortFirst(list, 1111)
			if !slices.IsSorted(list[:1111]) {
				t.FailNow()
			}
		})
	}
}

func TestSortLast(t *testing.T) {
	for name, list := range testStrings(100_000) {
		t.Run(name, func(t *testing.T) {
			SortLast(list, 1111)
			n := len(list) - 1112
			if !slices.IsSorted(list[n:]) {
				t.FailNow()
			}
		})
	}
}

func TestSelect(t *testing.T) {
	for name, list := range testStrings(100_000) {
		t.Run(name, func(t *testing.T) {
			sel := Select(list, 1111)
			if sel != list[1111] {
				t.FailNow()
			}
			slices.Sort(list[:1111])
			slices.Sort(list[1112:])
			if !slices.IsSorted(list) {
				t.FailNow()
			}
		})
	}
}

func TestInsertion(t *testing.T) {
	for name, list := range testStrings(100) {
		t.Run(name, func(t *testing.T) {
			insertion(list, 0)
			if !slices.IsSorted(list) {
				t.FailNow()
			}
		})
	}
}

func TestSelection(t *testing.T) {
	for name, list := range testStrings(100) {
		t.Run(name, func(t *testing.T) {
			selection(list, 11, 0)
			if !slices.IsSorted(list[:11]) {
				t.FailNow()
			}
		})
	}
}

func TestBounds(t *testing.T) {
	Sort[string](nil)
	Sort([]string{""})
	Sort([][]byte{[]byte("b"), []byte("a")})

	SortFirst[string](nil, 0)
	SortFirst([]string{""}, 1)

	SortLast[string](nil, 0)
	SortLast([]string{""}, 1)

	Select([]string{""}, 0)

	partition([]string{""}, 0)
	medianByte([]string{"\xff"}, 0)
	insertion[string](nil, 0)
	selection[string](nil, 0, 0)
}

func FuzzPartition(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		s := bytes.Split(data, []byte{','})
		if len(s) < 2 {
			t.SkipNow()
		}

		lt, gt, p := partition(s, 0)

		if lt < 0 || lt >= gt || gt > len(s) {
			t.FailNow()
		}
		for _, x := range s[:lt] {
			if at(x, 0) >= p {
				t.FailNow()
			}
		}
		for _, x := range s[lt:gt] {
			if at(x, 0) != p {
				t.FailNow()
			}
		}
		for _, x := range s[gt:] {
			if at(x, 0) <= p {
				t.FailNow()
			}
		}
	})
}

func BenchmarkSort(b *testing.B) {
	for name, list := range testStrings(1_000_000) {
		b.Run(name, func(b *testing.B) {
			Sort(slices.Clone(list))
		})
	}
}

func BenchmarkSortFirst(b *testing.B) {
	list := randomStrings(1_000_000)
	b.ResetTimer()
	SortFirst(list, 10_000)
}

func BenchmarkSortLast(b *testing.B) {
	list := randomStrings(1_000_000)
	b.ResetTimer()
	SortLast(list, 10_000)
}

func BenchmarkSelect(b *testing.B) {
	list := randomStrings(1_000_000)
	b.ResetTimer()
	Select(list, 100_000)
}

func formatInt(n int) string {
	var buf [8]byte
	for i := 7; i >= 0; i-- {
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[:])
}

func randomStrings(n int) []string {
	r := rand.New(rand.NewSource(42))
	s := make([]string, n)
	var buf [24]byte
	for i := range s {
		l := 4 + r.Intn(21)
		for j := range l {
			buf[j] = byte('a' + r.Intn(26))
		}
		s[i] = string(buf[:l])
	}
	return s
}

func prefixStrings(n int) []string {
	r := rand.New(rand.NewSource(42))
	s := make([]string, n)
	prefixes := []string{
		"https://pkg.go.dev/github.com/ncruces/sort/",
		"https://pkg.go.dev/github.com/ncruces/go-sqlite3/",
		"https://github.com/ncruces/sort/blob/main/quick/",
		"https://github.com/ncruces/sort/blob/main/multikey/",
	}
	for i := range s {
		p := prefixes[r.Intn(len(prefixes))]
		s[i] = p + formatInt(r.Intn(100_000_000)) + "/" + formatInt(r.Intn(100_000_000))
	}
	return s
}

func testStrings(n int) iter.Seq2[string, []string] {
	return func(yield func(string, []string) bool) {
		for name, ints := range Ints(n) {
			s := make([]string, len(ints))
			if name == "zeros" {
				z := strings.Repeat("0", 32)
				for i := range s {
					s[i] = z
				}
			} else {
				for i, v := range ints {
					s[i] = formatInt(v)
				}
			}
			if !yield(name, s) {
				return
			}
		}
		if yield("random", randomStrings(n)) {
			yield("prefixes", prefixStrings(n))
		}
	}
}
