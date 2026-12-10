#pragma once

#include <vector>
#include <span>
#include <cmath>
#include <algorithm>

struct ScaledFeatures {
  double n;
  double log_alpha;
  double theta;
};

class FeatureScaler {
 public:
  void fit(std::span<const ScaledFeatures> samples) {
    if (samples.empty()) return;
    means_ = {0.0, 0.0, 0.0};
    stds_ = {1.0, 1.0, 1.0};
    for (const auto& s : samples) {
      means_[0] += s.n;
      means_[1] += s.log_alpha;
      means_[2] += s.theta;
    }
    const double inv = 1.0 / samples.size();
    for (auto& m : means_) m *= inv;
    for (const auto& s : samples) {
      stds_[0] += (s.n - means_[0]) * (s.n - means_[0]);
      stds_[1] += (s.log_alpha - means_[1]) * (s.log_alpha - means_[1]);
      stds_[2] += (s.theta - means_[2]) * (s.theta - means_[2]);
    }
    for (auto& sd : stds_) {
      sd = std::sqrt(sd * inv);
      if (sd < 1e-9) sd = 1.0;
    }
  }

  ScaledFeatures transform(const ScaledFeatures& raw) const {
    return {
      (raw.n - means_[0]) / stds_[0],
      (raw.log_alpha - means_[1]) / stds_[1],
      (raw.theta - means_[2]) / stds_[2]
    };
  }

 private:
  std::vector<double> means_{3, 0.0};
  std::vector<double> stds_{3, 1.0};
};
