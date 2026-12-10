#pragma once

#include <vector>
#include <span>
#include <cstddef>

struct ProbeResult {
  double alpha;
  double theta;
  int n;
};

class ProbeEngine {
 public:
  ProbeResult compute(std::span<const double> cardinalities) const;

 private:
  double score_order(std::span<const int> order, std::span<const double> cards) const;
  double compute_alpha(std::vector<double> scores) const;
  double compute_theta(const std::vector<std::vector<int>>& orders,
                       const std::vector<double>& scores,
                       std::span<const double> cards) const;
  std::vector<int> edge_recombination(const std::vector<int>& p1,
                                      const std::vector<int>& p2,
                                      int n) const;
  std::vector<int> random_perm(int n) const;
};
