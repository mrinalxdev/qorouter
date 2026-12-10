package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/mrinal/qorouter/internal/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	client := pb.NewQoRouterClient(conn)
	rand.Seed(time.Now().UnixNano())
	for i := 0; i < 4; i++ {
		n := 6 + rand.Intn(12)
		cards := make([]float64, n)
		for j := range cards {
			cards[j] = float64(100 + rand.Intn(5000))
		}
		resp, err := client.Recommend(context.Background(), &pb.RecommendRequest{
			N:             int32(n),
			Cardinalities: cards,
		})
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("n=%d alpha=%.4f theta=%.4f solver=%s\n", n, resp.Alpha, resp.Theta, resp.Solver)
	}
}
