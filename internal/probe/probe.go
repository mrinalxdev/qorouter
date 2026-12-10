package probe

import (
	"math"
	"math/rand"
	"sort"

	"github.com/mrinal/qorouter/internal/types"
)

const (
	selectivity = 0.1
	minR        = 8
)

func Probe(n int, cardinalities []float64) types.QueryFeatures {
	if n < 2 || len(cardinalities) != n {
		return types.QueryFeatures{N: n}
	}
	r := max(2*n, minR)
	scores := make([]float64, r)
	orders := make([][]int, r)
	for i := 0; i < r; i++ {
		order := randPerm(n)
		orders[i] = order
		scores[i] = scoreOrder(order, cardinalities)
	}
	alpha := computeAlpha(scores)
	theta := computeTheta(orders, scores, cardinalities, n)
	return types.QueryFeatures{
		N:     n,
		Alpha: alpha,
		Theta: theta,
	}
}

func scoreOrder(order []int, cards []float64) float64 {
	if len(order) == 0 {
		return 0
	}
	inter := cards[order[0]]
	cost := inter
	for i := 1; i < len(order); i++ {
		inter = inter * cards[order[i]] * selectivity
		cost += inter
	}
	return math.Log1p(cost)
}

func computeAlpha(scores []float64) float64 {
	if len(scores) < 2 {
		return 0
	}
	sorted := append([]float64(nil), scores...)
	sort.Float64s(sorted)
	j := min(5, len(sorted))
	sum := 0.0
	best := sorted[0]
	for i := 1; i < j; i++ {
		sum += sorted[i] - best
	}
	return sum / float64(j-1)
}

func computeTheta(orders [][]int, scores []float64, cards []float64, n int) float64 {
	if n < 2 || len(orders) < 2 {
		return 0
	}
	p := 2 * n
	var sumAbs float64
	count := 0
	var allScores []float64
	for _, s := range scores {
		allScores = append(allScores, s)
	}
	mean := mean(allScores)
	variance := variance(allScores, mean)
	denom := math.Sqrt(2 * variance)
	if denom < 1e-9 {
		denom = 1
	}
	for i := 0; i < p && i < len(orders); i++ {
		p1 := orders[i%len(orders)]
		p2 := orders[(i+1)%len(orders)]
		child := edgeRecombination(p1, p2, n)
		childScore := scoreOrder(child, cards)
		parentAvg := (scores[i%len(orders)] + scores[(i+1)%len(orders)]) / 2
		diff := math.Abs(childScore - parentAvg)
		sumAbs += diff / denom
		count++
	}
	if count == 0 {
		return 0
	}
	return sumAbs / float64(count)
}

func edgeRecombination(p1, p2 []int, n int) []int {
	adj := make(map[int]map[int]bool)
	for i := 0; i < n; i++ {
		adj[i] = make(map[int]bool)
	}
	addEdges := func(p []int) {
		for i := 0; i < n-1; i++ {
			adj[p[i]][p[i+1]] = true
			adj[p[i+1]][p[i]] = true
		}
	}
	addEdges(p1)
	addEdges(p2)
	child := make([]int, 0, n)
	used := make(map[int]bool)
	curr := p1[0]
	child = append(child, curr)
	used[curr] = true
	for len(child) < n {
		neighbors := []int{}
		for nei := range adj[curr] {
			if !used[nei] {
				neighbors = append(neighbors, nei)
			}
		}
		var next int
		if len(neighbors) > 0 {
			next = neighbors[rand.Intn(len(neighbors))]
		} else {
			for i := 0; i < n; i++ {
				if !used[i] {
					next = i
					break
				}
			}
		}
		child = append(child, next)
		used[next] = true
		curr = next
	}
	return child
}

func randPerm(n int) []int {
	p := make([]int, n)
	for i := 0; i < n; i++ {
		p[i] = i
	}
	rand.Shuffle(n, func(i, j int) { p[i], p[j] = p[j], p[i] })
	return p
}

func mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		s += x
	}
	return s / float64(len(xs))
}

func variance(xs []float64, m float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	s := 0.0
	for _, x := range xs {
		d := x - m
		s += d * d
	}
	return s / float64(len(xs)-1)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
