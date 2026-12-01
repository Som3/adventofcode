package day1

import "container/heap"

// https://adventofcode.com/2026/day/1

type MostFrequentHeap [][]int // min heap

// Len implements heap.Interface.
func (m MostFrequentHeap) Len() int {
	return len(m)
}

// Less implements heap.Interface.
func (m MostFrequentHeap) Less(i int, j int) bool {
	return m[i][1] < m[j][1]
}

// Pop implements heap.Interface.
func (m *MostFrequentHeap) Pop() any {
	old := *m
	n := len(old)

	item := old[n-1]
	*m = old[:n-1]

	return item
}

// Push implements heap.Interface.
func (m *MostFrequentHeap) Push(x any) {
	*m = append(*m, x.([]int))
}

// Swap implements heap.Interface.
func (m MostFrequentHeap) Swap(i int, j int) {
	m[i], m[j] = m[j], m[i]
}

var _ heap.Interface = (*MostFrequentHeap)(nil)

type LeastFrequentHeap [][]int // max heap

// Len implements heap.Interface.
func (m LeastFrequentHeap) Len() int {
	return len(m)
}

// Less implements heap.Interface.
func (m LeastFrequentHeap) Less(i int, j int) bool {
	return m[i][1] > m[j][1]
}

// Pop implements heap.Interface.
func (m *LeastFrequentHeap) Pop() any {
	old := *m
	n := len(old)

	item := old[n-1]
	*m = old[:n-1]

	return item
}

// Push implements heap.Interface.
func (m *LeastFrequentHeap) Push(x any) {
	*m = append(*m, x.([]int))
}

// Swap implements heap.Interface.
func (m LeastFrequentHeap) Swap(i int, j int) {
	m[i], m[j] = m[j], m[i]
}

var _ heap.Interface = (*LeastFrequentHeap)(nil)

func mostFrequentMultiplication(input []int, countElements int) int {
	mostPopular := &MostFrequentHeap{}
	frequent(input, countElements, mostPopular)
	res := 1
	for _, x := range *mostPopular {
		res *= x[0]
	}

	return res
}

func leastFrequentMultiplication(input []int, countElements int) int {
	leastPopular := &LeastFrequentHeap{}
	frequent(input, countElements, leastPopular)

	res := 1
	for _, x := range *leastPopular {
		res *= x[0]
	}

	return res
}

func frequent(input []int, countElements int, heapImpl heap.Interface) {
	var (
		seenCount map[int]int = map[int]int{}
	)

	for _, x := range input {
		seenCount[x] = seenCount[x] + 1
	}

	heap.Init(heapImpl)
	for number, count := range seenCount {
		heap.Push(heapImpl, []int{number, count})

		if heapImpl.Len() > countElements {
			heap.Pop(heapImpl)
		}
	}
}
