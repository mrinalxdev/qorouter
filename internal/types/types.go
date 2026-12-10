package types

type Solver string

const (
	SolverDP     Solver = "dp"
	SolverGEQO   Solver = "geqo"
	SolverMCTS   Solver = "mcts"
	SolverDefault Solver = "default"
)

type QueryFeatures struct {
	N     int
	Alpha float64
	Theta float64
}

type TrainingQuery struct {
	Features QueryFeatures
	Times    map[Solver]float64
}
