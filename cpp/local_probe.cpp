#include "probe_engine.hpp"

#include <iostream>
#include <random>
#include <vector>

int main() {
  ProbeEngine engine;
  std::mt19937 rng(42);
  std::uniform_real_distribution<double> dist(50.0, 8000.0);
  for (int trial = 0; trial < 3; ++trial) {
    const int n = 8 + trial * 2;
    std::vector<double> cards(n);
    for (auto& c : cards) c = dist(rng);
    auto result = engine.compute(cards);
    std::cout << "n=" << result.n
              << " alpha=" << result.alpha
              << " theta=" << result.theta << std::endl;
  }
  return 0;
}
