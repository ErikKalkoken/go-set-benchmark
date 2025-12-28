package goset_test

import (
	"testing"

	goset "github.com/ErikKalkoken/go-set"
)

const size = 10_000

func BenchmarkMembership(b *testing.B) {
	var s goset.Set[int]
	for i := 0; i < size; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.Contains(2)
	}
}

func BenchmarkAdd(b *testing.B) {
	var s goset.Set[int]
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkRemove(b *testing.B) {
	var s goset.Set[int]
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Delete(i)
	}
}

func BenchmarkUnion(b *testing.B) {
	var s1, s2 goset.Set[int]
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = goset.Union(s1, s2)
	}
}

func BenchmarkIntersection(b *testing.B) {
	var s1, s2 goset.Set[int]
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = goset.Intersection(s1, s2)
	}
}

func BenchmarkDifference(b *testing.B) {
	var s1, s2 goset.Set[int]
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = goset.Difference(s1, s2)
	}
}
