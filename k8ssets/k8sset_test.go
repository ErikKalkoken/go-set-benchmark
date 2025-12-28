package k8ssets_test

import (
	"testing"

	k8ssets "k8s.io/apimachinery/pkg/util/sets"
)

const size = 10_000

func BenchmarkMembership(b *testing.B) {
	s := k8ssets.New[int]()
	for i := 0; i < size; i++ {
		s.Insert(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.Has(2)
	}
}

func BenchmarkAdd(b *testing.B) {
	s := k8ssets.New[int]()
	for i := 0; i < b.N; i++ {
		s.Insert(i)
	}
}

func BenchmarkRemove(b *testing.B) {
	s := k8ssets.New[int]()
	for i := 0; i < b.N; i++ {
		s.Insert(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Delete(i)
	}
}

func BenchmarkUnion(b *testing.B) {
	s1 := k8ssets.New[int]()
	s2 := k8ssets.New[int]()
	for i := 0; i < size; i++ {
		s1.Insert(i)
		s2.Insert(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Union(s2)
	}
}

func BenchmarkIntersection(b *testing.B) {
	s1 := k8ssets.New[int]()
	s2 := k8ssets.New[int]()
	for i := 0; i < size; i++ {
		s1.Insert(i)
		s2.Insert(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Intersection(s2)
	}
}

func BenchmarkDifference(b *testing.B) {
	s1 := k8ssets.New[int]()
	s2 := k8ssets.New[int]()
	for i := 0; i < size; i++ {
		s1.Insert(i)
		s2.Insert(i + size/2)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s1.Difference(s2)
	}
}
