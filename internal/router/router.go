package router

import (
	"math"
	"math/rand"
	"sort"

	"github.com/mrinal/qorouter/internal/probe"
	"github.com/mrinal/qorouter/internal/types"
)

type Cluster struct {
	ID       int
	Centroid []float64
	Solver   types.Solver
	Dominant bool
}

type Router struct {
	Clusters []Cluster
	Means    []float64
	Stds     []float64
	Tree     *Node
}

type Node struct {
	Feature   int
	Threshold float64
	Left      *Node
	Right     *Node
	ClusterID int
	IsLeaf    bool
}

func NewRouter() *Router {
	return &Router{}
}

func (r *Router) Train(queries []types.TrainingQuery, k int) {
	if len(queries) == 0 || k < 1 {
		return
	}
	features := make([][]float64, len(queries))
	for i, q := range queries {
		features[i] = []float64{
			float64(q.Features.N),
			math.Log1p(q.Features.Alpha),
			q.Features.Theta,
		}
	}
	r.Means, r.Stds = scaleParams(features)
	scaled := scaleAll(features, r.Means, r.Stds)
	centroids, assignments := kmeans(scaled, k)
	clusterTimes := make([]map[types.Solver]float64, k)
	for i := range clusterTimes {
		clusterTimes[i] = map[types.Solver]float64{}
	}
	for i, q := range queries {
		c := assignments[i]
		for s, t := range q.Times {
			clusterTimes[c][s] += t
		}
	}
	r.Clusters = make([]Cluster, k)
	for i := 0; i < k; i++ {
		best := types.SolverDefault
		bestTime := math.MaxFloat64
		for s, t := range clusterTimes[i] {
			if t < bestTime {
				bestTime = t
				best = s
			}
		}
		totalDefault := clusterTimes[i][types.SolverDP] + clusterTimes[i][types.SolverGEQO]
		dominant := bestTime < totalDefault*0.9 && best != types.SolverDefault
		r.Clusters[i] = Cluster{
			ID:       i,
			Centroid: centroids[i],
			Solver:   best,
			Dominant: dominant,
		}
	}
	r.Tree = buildTree(scaled, assignments, 2)
}

func (r *Router) Recommend(n int, cardinalities []float64) types.Solver {
	if r.Tree == nil || len(r.Clusters) == 0 {
		return types.SolverDefault
	}
	f := probe.Probe(n, cardinalities)
	vec := []float64{float64(f.N), math.Log1p(f.Alpha), f.Theta}
	scaled := scale(vec, r.Means, r.Stds)
	cid := r.Tree.predict(scaled)
	if cid < 0 || cid >= len(r.Clusters) {
		return types.SolverDefault
	}
	cl := r.Clusters[cid]
	if cl.Dominant {
		return cl.Solver
	}
	return types.SolverDefault
}

func (n *Node) predict(x []float64) int {
	if n.IsLeaf {
		return n.ClusterID
	}
	if x[n.Feature] <= n.Threshold {
		return n.Left.predict(x)
	}
	return n.Right.predict(x)
}

func scaleParams(xs [][]float64) ([]float64, []float64) {
	d := len(xs[0])
	means := make([]float64, d)
	stds := make([]float64, d)
	for j := 0; j < d; j++ {
		s := 0.0
		for i := range xs {
			s += xs[i][j]
		}
		means[j] = s / float64(len(xs))
	}
	for j := 0; j < d; j++ {
		s := 0.0
		for i := range xs {
			d := xs[i][j] - means[j]
			s += d * d
		}
		stds[j] = math.Sqrt(s / float64(len(xs)))
		if stds[j] < 1e-9 {
			stds[j] = 1
		}
	}
	return means, stds
}

func scale(x, means, stds []float64) []float64 {
	out := make([]float64, len(x))
	for i := range x {
		out[i] = (x[i] - means[i]) / stds[i]
	}
	return out
}

func scaleAll(xs [][]float64, means, stds []float64) [][]float64 {
	out := make([][]float64, len(xs))
	for i := range xs {
		out[i] = scale(xs[i], means, stds)
	}
	return out
}

func kmeans(data [][]float64, k int) ([][]float64, []int) {
	n := len(data)
	d := len(data[0])
	centroids := make([][]float64, k)
	for i := 0; i < k; i++ {
		centroids[i] = append([]float64(nil), data[rand.Intn(n)]...)
	}
	assignments := make([]int, n)
	for iter := 0; iter < 20; iter++ {
		changed := false
		for i, x := range data {
			best := 0
			bestDist := math.MaxFloat64
			for c := 0; c < k; c++ {
				dist := dist2(x, centroids[c])
				if dist < bestDist {
					bestDist = dist
					best = c
				}
			}
			if assignments[i] != best {
				changed = true
				assignments[i] = best
			}
		}
		if !changed {
			break
		}
		sums := make([][]float64, k)
		counts := make([]int, k)
		for i := range sums {
			sums[i] = make([]float64, d)
		}
		for i, x := range data {
			c := assignments[i]
			counts[c]++
			for j := 0; j < d; j++ {
				sums[c][j] += x[j]
			}
		}
		for c := 0; c < k; c++ {
			if counts[c] > 0 {
				for j := 0; j < d; j++ {
					centroids[c][j] = sums[c][j] / float64(counts[c])
				}
			}
		}
	}
	return centroids, assignments
}

func dist2(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func buildTree(data [][]float64, labels []int, maxDepth int) *Node {
	return build(data, labels, 0, maxDepth)
}

func build(data [][]float64, labels []int, depth, maxDepth int) *Node {
	if len(data) == 0 || depth >= maxDepth {
		return leaf(labels)
	}
	bestFeat, bestThr, bestGain := -1, 0.0, -1.0
	for f := 0; f < len(data[0]); f++ {
		vals := make([]float64, len(data))
		for i := range data {
			vals[i] = data[i][f]
		}
		sort.Float64s(vals)
		for t := 1; t < len(vals); t++ {
			if vals[t] == vals[t-1] {
				continue
			}
			thr := (vals[t] + vals[t-1]) / 2
			left, right := split(data, labels, f, thr)
			gain := impurity(labels) - (float64(len(left))*impurity(left)+float64(len(right))*impurity(right))/float64(len(labels))
			if gain > bestGain {
				bestGain = gain
				bestFeat = f
				bestThr = thr
			}
		}
	}
	if bestFeat < 0 {
		return leaf(labels)
	}
	leftData, leftLabels := filter(data, labels, bestFeat, bestThr, true)
	rightData, rightLabels := filter(data, labels, bestFeat, bestThr, false)
	return &Node{
		Feature:   bestFeat,
		Threshold: bestThr,
		Left:      build(leftData, leftLabels, depth+1, maxDepth),
		Right:     build(rightData, rightLabels, depth+1, maxDepth),
	}
}

func filter(data [][]float64, labels []int, f int, thr float64, left bool) ([][]float64, []int) {
	var nd [][]float64
	var nl []int
	for i, x := range data {
		if (left && x[f] <= thr) || (!left && x[f] > thr) {
			nd = append(nd, x)
			nl = append(nl, labels[i])
		}
	}
	return nd, nl
}

func split(data [][]float64, labels []int, f int, thr float64) ([]int, []int) {
	var l, r []int
	for i, x := range data {
		if x[f] <= thr {
			l = append(l, labels[i])
		} else {
			r = append(r, labels[i])
		}
	}
	return l, r
}

func impurity(labels []int) float64 {
	if len(labels) == 0 {
		return 0
	}
	counts := map[int]int{}
	for _, l := range labels {
		counts[l]++
	}
	imp := 1.0
	total := float64(len(labels))
	for _, c := range counts {
		p := float64(c) / total
		imp -= p * p
	}
	return imp
}

func leaf(labels []int) *Node {
	if len(labels) == 0 {
		return &Node{IsLeaf: true, ClusterID: 0}
	}
	counts := map[int]int{}
	for _, l := range labels {
		counts[l]++
	}
	best, max := 0, 0
	for c, cnt := range counts {
		if cnt > max {
			max = cnt
			best = c
		}
	}
	return &Node{IsLeaf: true, ClusterID: best}
}
