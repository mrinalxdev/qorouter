#include "probe_engine.hpp"
#include "feature_scaler.hpp"

#include <iostream>
#include <random>
#include <vector>

int main() {
  ProbeEngine engine;
  FeatureScaler scaler;
  std::mt19937 rng(123);
  std::uniform_real_distribution<double> dist(30.0, 10000.0);
  std::vector<ScaledFeatures> samples;
  for (int i = 0; i < 12; ++i) {
    int n = 5 + i % 10;
    std::vector<double> cards(n);
    for (auto& c : cards) c = dist(rng);
    auto pr = engine.compute(cards);
    samples.push_back({static_cast<double>(pr.n), std::log1p(pr.alpha), pr.theta});
  }
  scaler.fit(samples);
  for (const auto& s : samples) {
    auto scaled = scaler.transform(s);
    std::cout << "raw n=" << s.n << " log1p_a=" << s.log_alpha << " th=" << s.theta
              << " -> scaled " << scaled.n << " " << scaled.log_alpha << " " << scaled.theta << std::endl;
  }
  return 0;
}
