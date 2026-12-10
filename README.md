# Probe-Based Join Optimizer Router

A multi-language layer implementing the probe-based algorithm selection approach from *Probe-Based Routing for Join Optimizer Selection* (arXiv:2611.15263). The paper shows that two cheap landscape features—tail spacing α of the best sampled left-deep costs and crossover surprise θ from edge-recombination children—together with relation count, allow a router to assign DP, GEQO or MCTS more accurately than a pure size rule, while falling back to the default on non-dominant clusters.

The Go process owns training, clustering, dominance labeling and the shallow decision tree. A gRPC service exposes Recommend and Probe so external callers (including C++) can obtain a solver choice or the raw features. The C++ side supplies a C++23 reimplementation of the probe itself and of the feature standardization step used before clustering, restricted strictly to the quantities and operations described in the paper.

## Architecture

Offline, training queries are scored by the probe. Random left-deep orders are generated, each scored with a logarithmic cumulative cost that multiplies intermediate cardinality by a fixed selectivity. From the sorted scores the mean gap among the best few yields α; from pairs of parents an edge-recombination child is formed and its absolute deviation from the parental mean, normalized by score variance, yields θ. The triple (n, log(1+α), θ) is standardized. K-means partitions the scaled vectors. For each cluster the solver minimizing total measured time is recorded; the cluster is dominant only when that solver improves on the aggregate default by a margin. A shallow tree is grown so that a new query can be mapped to a cluster without re-clustering.

Online, the identical probe runs on the supplied base cardinalities. The feature vector is scaled with the stored moments and descended through the tree. A dominant cluster returns its assigned solver; otherwise the call returns the default. Both the in-process Go path and the gRPC Recommend RPC follow this sequence. The C++ ProbeEngine recomputes α and θ from the same cost model and edge-recombination operator, and the FeatureScaler applies the same mean/std normalization used before clustering, allowing a C++ caller to inspect or pre-process the landscape features independently of the Go server.

All components stay inside the paper’s scope: random left-deep sampling, logarithmic C-cost, tail spacing, crossover surprise via edge recombination, standardization, clustering-based dominance, and tree-based routing. No additional metrics, stores or unrelated subsystems are present.

## File TLDR

- go.mod / go.sum — module and resolved gRPC/protobuf dependencies.
- Makefile — targets for Go server, Go client, C++ build and C++ dependency fetch.
- proto/router.proto — QoRouter service with Recommend and Probe RPCs carrying relation count and base cardinalities.
- internal/pb/router.pb.go — generated message types.
- internal/pb/router_grpc.pb.go — generated gRPC interfaces.
- internal/types/types.go — solver identifiers, QueryFeatures and TrainingQuery.
- internal/probe/probe.go — Go implementation of random left-deep sampling, log-cost scoring, α and θ.
- internal/router/router.go — standardization, k-means, dominance test, shallow tree and in-process Recommend.
- cmd/server/main.go — trains on synthetic data matching observed biases and serves gRPC on :50051.
- cmd/client/main.go — Go client issuing Recommend calls.
- cmd/demo/main.go — pure in-process training and recommendation demo.
- cpp/CMakeLists.txt — C++23 build; always builds probe library and demos; generates stubs and builds the gRPC client when gRPC is available.
- cpp/fetch_deps.sh — downloads and unpacks gRPC, protobuf and OpenSSL into a user-local prefix so the client builds without root.
- cpp/probe_engine.hpp — C++23 ProbeEngine interface returning α, θ and n.
- cpp/probe_engine.cpp — full C++23 probe: random permutations, log-cost, tail spacing, edge-recombination θ.
- cpp/feature_scaler.hpp — mean/std standardization of the three paper features.
- cpp/local_probe.cpp — driver exercising ProbeEngine on random cardinalities.
- cpp/scaler_demo.cpp — driver fitting and applying FeatureScaler on probe results.
- cpp/client.cpp — C++ gRPC client for the same Recommend RPC (needs gRPC and protobuf).

## Build and run

Go:

```
make server
./bin/server
```

C++23 (g++ 12+ or equivalent):

```
make cpp
./cpp/build/local_probe
./cpp/build/scaler_demo
```

`make cpp` first fetches the gRPC, protobuf and OpenSSL packages into `~/.local/share/qorouter/deps/prefix` (no root needed) so that `cpp/client.cpp` builds too; a system-wide gRPC install is used instead when one is present. `make cpp-deps` runs only that fetch. Without gRPC the probe library and demos still build, and the client is skipped with a note.

With the Go server running on :50051, the C++ client exercises the same RPC as the Go client:

```
./bin/server &
./cpp/build/qorouter_client
```

The C++ gRPC client is built only when the required packages are present.
