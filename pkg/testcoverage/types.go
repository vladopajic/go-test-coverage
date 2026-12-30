package testcoverage

import (
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
)

type AnalyzeResult struct {
	Threshold                    Threshold
	DiffThreshold                *float64
	FilesAboveThreshold          []coverage.Stats
	FilesBelowThreshold          []coverage.Stats
	PackagesAboveThreshold       []coverage.Stats
	PackagesBelowThreshold       []coverage.Stats
	FilesWithUncoveredLines      []coverage.Stats
	FilesWithMissingExplanations []coverage.Stats
	TotalStats                   coverage.Stats
	HasBaseBreakdown             bool
	Diff                         []FileCoverageDiff
	DiffPercentage               float64
	HasFileOverrides             bool
	HasPackageOverrides          bool
}

func (r *AnalyzeResult) Pass() bool {
	return r.PassCoverage() &&
		len(r.FilesWithMissingExplanations) == 0
}

// PassCoverage returns true if all coverage thresholds are met, ignoring annotation completeness.
func (r *AnalyzeResult) PassCoverage() bool {
	return r.MeetsTotalCoverage() &&
		len(r.FilesBelowThreshold) == 0 &&
		len(r.PackagesBelowThreshold) == 0 &&
		r.MeetsDiffThreshold()
}

func (r *AnalyzeResult) MeetsDiffThreshold() bool {
	if r.DiffThreshold == nil || !r.HasBaseBreakdown {
		return true
	}

	return *r.DiffThreshold <= r.DiffPercentage
}

func (r *AnalyzeResult) MeetsTotalCoverage() bool {
	return r.TotalStats.Total == 0 || r.TotalStats.CoveredPercentage() >= r.Threshold.Total
}

func packageForFile(filename string) string {
	i := strings.LastIndex(filename, "/")
	if i == -1 {
		return filename
	}

	return filename[:i]
}

func splitCoverageStatsThreshold(
	coverageStats []coverage.Stats,
	threshold int,
	overrideRules []regRule,
) ([]coverage.Stats, []coverage.Stats) {
	var (
		aboveThreshold []coverage.Stats
		belowThreshold []coverage.Stats
	)

	for _, s := range coverageStats {
		thr := threshold
		if override, ok := matches(overrideRules, s.Name); ok {
			thr = override
		}

		s.Threshold = thr
		if s.CoveredPercentage() < thr {
			belowThreshold = append(belowThreshold, s)
		} else {
			aboveThreshold = append(aboveThreshold, s)
		}
	}

	return aboveThreshold, belowThreshold
}

func makePackageStats(coverageStats []coverage.Stats) []coverage.Stats {
	packageStats := make(map[string]coverage.Stats)

	for _, stats := range coverageStats {
		pkg := packageForFile(stats.Name)

		var pkgStats coverage.Stats
		if s, ok := packageStats[pkg]; ok {
			pkgStats = s
		} else {
			pkgStats = coverage.Stats{Name: pkg}
		}

		pkgStats.Total += stats.Total
		pkgStats.Covered += stats.Covered
		packageStats[pkg] = pkgStats
	}

	result := slices.Collect(maps.Values(packageStats))
	coverage.SortStatsByName(result)

	return result
}

type FileCoverageDiff struct {
	Current coverage.Stats
	Base    *coverage.Stats
}

func calculateStatsDiff(current, base []coverage.Stats) []FileCoverageDiff {
	var res []FileCoverageDiff

	baseSearchMap := coverage.StatsSearchMap(base)

	for _, s := range current {
		sul := s.UncoveredStmtCount()
		if sul == 0 {
			continue
		}

		if b, found := baseSearchMap[s.Name]; found {
			if sul != b.UncoveredStmtCount() {
				res = append(res, FileCoverageDiff{Current: s, Base: &b})
			}
		} else {
			res = append(res, FileCoverageDiff{Current: s})
		}
	}

	return res
}

func TotalLinesMissingCoverage(diff []FileCoverageDiff) int {
	r := 0
	for _, d := range diff {
		r += d.Current.UncoveredLinesCount()
	}

	return r
}

func TotalPercentageDiff(current, base []coverage.Stats) float64 {
	currentStats := coverage.StatsCalcTotal(current)
	baseStats := coverage.StatsCalcTotal(base)

	if currentStats.Total == 0 || baseStats.Total == 0 {
		return 0
	}

	cp := currentStats.CoveredPercentageFNR()
	bp := baseStats.CoveredPercentageFNR()

	p := cp - bp

	// round to %.2f
	return float64(int(math.Round(p*100))) / 100 //nolint:mnd //relax
}
