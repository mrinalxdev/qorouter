package main

import (
	"fmt"
	"math/rand"

	"github.com/mrinal/qorouter/internal/probe"
	"github.com/mrinal/qorouter/internal/router"
	"github.com/mrinal/qorouter/internal/types"
)

func main() {
	rand.Seed(42)
	r := router.NewRouter()
	queries := generateSyntheticTraining(50)
	r.Train(queries, 4)
	fmt.Println("Router trained on 50 synthetic queries")
	for i := 0; i < 5; i++ {
		n := 8 + rand.Intn(10)
		cards := make([]float64, n)
		for j := range cards {
			cards[j] = float64(100 + rand.Intn(10000))
		}
		rec := r.Recommend(n, cards)
		f := probe.Probe(n, cards)
		fmt.Printf("Query n=%d alpha=%.3f theta=%.3f -> %s\n", n, f.Alpha, f.Theta, rec)
	}
}

func generateSyntheticTraining(count int) []types.TrainingQuery {
	var qs []types.TrainingQuery
	for i := 0; i < count; i++ {
		n := 5 + rand.Intn(15)
		cards := make([]float64, n)
		for j := range cards {
			cards[j] = float64(50 + rand.Intn(5000))
		}
		f := probe.Probe(n, cards)
		times := map[types.Solver]float64{
			types.SolverDP:     float64(n*n) + rand.Float64()*10,
			types.SolverGEQO:   float64(n)*2 + rand.Float64()*20,
			types.SolverMCTS:   float64(n)*1.5 + rand.Float64()*15,
			types.SolverDefault: float64(n*n)/2 + rand.Float64()*10,
		}
		if f.Alpha < 0.5 {
			times[types.SolverGEQO] *= 0.6
		}
		if f.Theta > 1.0 {
			times[types.SolverGEQO] *= 1.8
		}
		if n > 12 {
			times[types.SolverDP] *= 3
		}
		qs = append(qs, types.TrainingQuery{Features: f, Times: times})
	}
	return qs
}
