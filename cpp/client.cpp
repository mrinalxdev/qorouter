#include <iostream>
#include <memory>
#include <string>
#include <vector>
#include <cstdlib>
#include <ctime>

#include <grpcpp/grpcpp.h>
#include "router.grpc.pb.h"

using grpc::Channel;
using grpc::ClientContext;
using grpc::Status;
using qorouter::QoRouter;
using qorouter::RecommendRequest;
using qorouter::RecommendResponse;

class RouterClient {
 public:
  RouterClient(std::shared_ptr<Channel> channel)
      : stub_(QoRouter::NewStub(channel)) {}

  std::string Recommend(int n, const std::vector<double>& cards) {
    RecommendRequest req;
    req.set_n(n);
    for (double c : cards) {
      req.add_cardinalities(c);
    }
    RecommendResponse resp;
    ClientContext ctx;
    Status status = stub_->Recommend(&ctx, req, &resp);
    if (status.ok()) {
      std::cout << "n=" << n
                << " alpha=" << resp.alpha()
                << " theta=" << resp.theta()
                << " solver=" << resp.solver() << std::endl;
      return resp.solver();
    }
    std::cout << "rpc failed: " << status.error_message() << std::endl;
    return "error";
  }

 private:
  std::unique_ptr<QoRouter::Stub> stub_;
};

int main() {
  std::srand(std::time(nullptr));
  auto channel = grpc::CreateChannel("localhost:50051", grpc::InsecureChannelCredentials());
  RouterClient client(channel);
  for (int i = 0; i < 3; ++i) {
    int n = 7 + std::rand() % 10;
    std::vector<double> cards(n);
    for (int j = 0; j < n; ++j) {
      cards[j] = 50.0 + std::rand() % 8000;
    }
    client.Recommend(n, cards);
  }
  return 0;
}
