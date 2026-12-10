package main

import (
	"context"
	"fmt"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mrinal/qorouter/internal/pb"
	"github.com/mrinal/qorouter/internal/probe"
	"github.com/mrinal/qorouter/internal/router"
	"github.com/mrinal/qorouter/internal/types"
	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedQoRouterServer
	r *router.Router
}

func (s *server) Recommend(ctx context.Context, req *pb.RecommendRequest) (*pb.RecommendResponse, error) {
	cards := req.Cardinalities
	n := int(req.N)
	if n != len(cards) {
		n = len(cards)
	}
	f := probe.Probe(n, cards)
	solver := s.r.Recommend(n, cards)
	return &pb.RecommendResponse{
		Solver: string(solver),
		Alpha:  f.Alpha,
		Theta:  f.Theta,
	}, nil
}

func (s *server) Probe(ctx context.Context, req *pb.ProbeRequest) (*pb.ProbeResponse, error) {
	cards := req.Cardinalities
	n := int(req.N)
	if n != len(cards) {
		n = len(cards)
	}
	f := probe.Probe(n, cards)
	return &pb.ProbeResponse{
		Alpha: f.Alpha,
		Theta: f.Theta,
		N:     int32(f.N),
	}, nil
}

func main() {
	rand.Seed(time.Now().UnixNano())
	r := router.NewRouter()
	queries := generateSyntheticTraining(80)
	r.Train(queries, 5)
	fmt.Println("trained router with 5 clusters")

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer()
	pb.RegisterQoRouterServer(s, &server{r: r})
	fmt.Println("gRPC server listening on :50051")

	go func() {
		if err := s.Serve(lis); err != nil {
			fmt.Println(err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	s.GracefulStop()
}

func generateSyntheticTraining(count int) []types.TrainingQuery {
	var qs []types.TrainingQuery
	for i := 0; i < count; i++ {
		n := 4 + rand.Intn(18)
		cards := make([]float64, n)
		for j := range cards {
			cards[j] = float64(20 + rand.Intn(20000))
		}
		f := probe.Probe(n, cards)
		base := float64(n * n)
		times := map[types.Solver]float64{
			types.SolverDP:      base + rand.Float64()*15,
			types.SolverGEQO:    float64(n)*3 + rand.Float64()*25,
			types.SolverMCTS:    float64(n)*2 + rand.Float64()*20,
			types.SolverDefault: base * 0.6 + rand.Float64()*12,
		}
		if f.Alpha < 0.3 {
			times[types.SolverGEQO] *= 0.55
			times[types.SolverMCTS] *= 0.7
		}
		if f.Theta > 0.8 {
			times[types.SolverGEQO] *= 2.1
		}
		if n > 14 {
			times[types.SolverDP] *= 4
		}
		qs = append(qs, types.TrainingQuery{Features: f, Times: times})
	}
	return qs
}
