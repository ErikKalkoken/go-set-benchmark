package golangset_test

import (
	"testing"

	golangset "github.com/deckarep/golang-set/v2"
)

const size = 10_000

func BenchmarkMembership(b *testing.B) {
	s := golangset.NewSet[int]()
	for i := 0; i < size; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.Contains(2)
	}
}

func BenchmarkAdd(b *testing.B) {
	s := golangset.NewSet[int]()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
}

func BenchmarkRemove(b *testing.B) {
	s := golangset.NewSet[int]()
	for i := 0; i < b.N; i++ {
		s.Add(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Remove(i)
	}
}

func BenchmarkUnion(b *testing.B) {
	s1 := golangset.NewSet[int]()
	s2 := golangset.NewSet[int]()
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Union(s2)
	}
}

func BenchmarkIntersection(b *testing.B) {
	s1 := golangset.NewSet[int]()
	s2 := golangset.NewSet[int]()
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Intersect(s2)
	}
}

func BenchmarkDifference(b *testing.B) {
	s1 := golangset.NewSet[int]()
	s2 := golangset.NewSet[int]()
	for i := 0; i < size; i++ {
		s1.Add(i)
		s2.Add(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Difference(s2)
	}
}
