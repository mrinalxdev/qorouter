#include "probe_engine.hpp"

#include <algorithm>
#include <cmath>
#include <numeric>
#include <random>
#include <unordered_map>
#include <unordered_set>

ProbeResult ProbeEngine::compute(std::span<const double> cardinalities) const {
  const int n = static_cast<int>(cardinalities.size());
  if (n < 2) {
    return {0.0, 0.0, n};
  }
  const int r = std::max(2 * n, 8);
  std::vector<std::vector<int>> orders(r);
  std::vector<double> scores(r);
  for (int i = 0; i < r; ++i) {
    orders[i] = random_perm(n);
    scores[i] = score_order(orders[i], cardinalities);
  }
  return {compute_alpha(scores), compute_theta(orders, scores, cardinalities), n};
}

double ProbeEngine::score_order(std::span<const int> order, std::span<const double> cards) const {
  if (order.empty()) return 0.0;
  double inter = cards[order[0]];
  double cost = inter;
  constexpr double sel = 0.1;
  for (size_t i = 1; i < order.size(); ++i) {
    inter *= cards[order[i]] * sel;
    cost += inter;
  }
  return std::log1p(cost);
}

double ProbeEngine::compute_alpha(std::vector<double> scores) const {
  if (scores.size() < 2) return 0.0;
  std::ranges::sort(scores);
  const int j = std::min(5, static_cast<int>(scores.size()));
  double sum = 0.0;
  const double best = scores[0];
  for (int i = 1; i < j; ++i) {
    sum += scores[i] - best;
  }
  return (j > 1) ? sum / (j - 1) : 0.0;
}

double ProbeEngine::compute_theta(const std::vector<std::vector<int>>& orders,
                                  const std::vector<double>& scores,
                                  std::span<const double> cards) const {
  const int n = static_cast<int>(cards.size());
  if (n < 2 || orders.size() < 2) return 0.0;
  const int p = 2 * n;
  double sum_abs = 0.0;
  int count = 0;
  const double mean = std::accumulate(scores.begin(), scores.end(), 0.0) / scores.size();
  double var = 0.0;
  for (double s : scores) {
    const double d = s - mean;
    var += d * d;
  }
  var /= std::max(1, static_cast<int>(scores.size()) - 1);
  double denom = std::sqrt(2.0 * var);
  if (denom < 1e-9) denom = 1.0;
  for (int i = 0; i < p && i < static_cast<int>(orders.size()); ++i) {
    const auto& p1 = orders[i % orders.size()];
    const auto& p2 = orders[(i + 1) % orders.size()];
    auto child = edge_recombination(p1, p2, n);
    const double child_score = score_order(child, cards);
    const double parent_avg = (scores[i % scores.size()] + scores[(i + 1) % scores.size()]) / 2.0;
    sum_abs += std::abs(child_score - parent_avg) / denom;
    ++count;
  }
  return count > 0 ? sum_abs / count : 0.0;
}

std::vector<int> ProbeEngine::edge_recombination(const std::vector<int>& p1,
                                                 const std::vector<int>& p2,
                                                 int n) const {
  std::unordered_map<int, std::unordered_set<int>> adj;
  for (int i = 0; i < n; ++i) adj[i] = {};
  auto add = [&](const std::vector<int>& p) {
    for (int i = 0; i < n - 1; ++i) {
      adj[p[i]].insert(p[i + 1]);
      adj[p[i + 1]].insert(p[i]);
    }
  };
  add(p1);
  add(p2);
  std::vector<int> child;
  child.reserve(n);
  std::unordered_set<int> used;
  int curr = p1[0];
  child.push_back(curr);
  used.insert(curr);
  std::mt19937 rng(std::random_device{}());
  while (static_cast<int>(child.size()) < n) {
    std::vector<int> neighbors;
    for (int nei : adj[curr]) {
      if (!used.contains(nei)) neighbors.push_back(nei);
    }
    int next = -1;
    if (!neighbors.empty()) {
      std::uniform_int_distribution<int> dist(0, static_cast<int>(neighbors.size()) - 1);
      next = neighbors[dist(rng)];
    } else {
      for (int i = 0; i < n; ++i) {
        if (!used.contains(i)) {
          next = i;
          break;
        }
      }
    }
    child.push_back(next);
    used.insert(next);
    curr = next;
  }
  return child;
}

std::vector<int> ProbeEngine::random_perm(int n) const {
  std::vector<int> p(n);
  std::iota(p.begin(), p.end(), 0);
  std::mt19937 rng(std::random_device{}());
  std::ranges::shuffle(p, rng);
  return p;
}
