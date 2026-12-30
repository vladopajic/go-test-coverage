package testcoverage

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/coverage"
	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/logger"
)

//nolint:maintidx // relax
func Check(wout io.Writer, cfg Config) (bool, error) {
	buffer := &bytes.Buffer{}
	w := bufio.NewWriter(buffer)
	//nolint:errcheck // relax
	defer func() {
		if cfg.Debug {
			wout.Write(logger.Bytes())
			wout.Write([]byte("-------------------------\n\n"))
		}

		w.Flush()
		wout.Write(buffer.Bytes())
	}()

	handleErr := func(err error, msg string) (bool, error) {
		logger.L.Error().Err(err).Msg(msg)
		return false, fmt.Errorf("%s: %w", msg, err)
	}

	logger.L.Info().Msg("running check...")
	logger.L.Info().Any("config", cfg.Redacted()).Msg("using configuration")

	currentStats, err := GenerateCoverageStats(cfg)
	if err != nil {
		return handleErr(err, "failed to generate coverage statistics")
	}

	err = saveCoverageBreakdown(cfg, currentStats)
	if err != nil {
		return handleErr(err, "failed to save coverage breakdown")
	}

	baseStats, err := loadBaseCoverageBreakdown(cfg)
	if err != nil {
		return handleErr(err, "failed to load base coverage breakdown")
	}

	result := Analyze(cfg, currentStats, baseStats)

	report := reportForHuman(w, result, cfg)

	if cfg.GithubActionOutput {
		ReportForGithubAction(w, result)

		err = SetGithubActionOutput(result, report)
		if err != nil {
			return handleErr(err, "failed setting github action output")
		}
	}

	err = generateAndSaveBadge(w, cfg, result.TotalStats.CoveredPercentage())
	if err != nil {
		return handleErr(err, "failed to generate and save badge")
	}

	if cfg.GithubCommentReport {
		if err = postCoverageComment(w, cfg.GithubToken, report); err != nil {
			return handleErr(err, "failed to post coverage comment")
		}
	}

	return result.Pass(), nil
}

func reportForHuman(w io.Writer, result AnalyzeResult, cfg Config) string {
	buffer := &bytes.Buffer{}
	out := bufio.NewWriter(buffer)

	ReportForHuman(out, result, cfg)
	out.Flush()

	w.Write(buffer.Bytes()) //nolint:errcheck // relax

	return buffer.String()
}

func GenerateCoverageStats(cfg Config) ([]coverage.Stats, error) {
	return coverage.GenerateCoverageStats(coverage.Config{ //nolint:wrapcheck // err wrapped above
		Profiles:                       strings.Split(cfg.Profile, ","),
		ExcludePaths:                   cfg.Exclude.Paths,
		SourceDir:                      cfg.SourceDir,
		ForceAnnotationComment:         cfg.ForceAnnotationComment,
		ExcludeSingleReturnErrorChecks: cfg.Exclude.SingleReturnErrorChecks,
	})
}

func Analyze(cfg Config, current, base []coverage.Stats) AnalyzeResult {
	thr := cfg.Threshold
	overrideRules := compileOverridePathRules(cfg)
	hasFileOverrides, hasPackageOverrides := detectOverrides(cfg.Override)

	var filesWithMissingExplanations []coverage.Stats
	if cfg.ForceAnnotationComment {
		filesWithMissingExplanations = coverage.StatsFilterWithMissingExplanations(current)
	}

	filesAbove, filesBelow := splitCoverageStatsThreshold(current, thr.File, overrideRules)
	packages := makePackageStats(current)
	packagesAbove, packagesBelow := splitCoverageStatsThreshold(packages, thr.Package, overrideRules)

	return AnalyzeResult{
		Threshold:                    thr,
		DiffThreshold:                cfg.Diff.Threshold,
		HasFileOverrides:             hasFileOverrides,
		HasPackageOverrides:          hasPackageOverrides,
		FilesAboveThreshold:          filesAbove,
		FilesBelowThreshold:          filesBelow,
		PackagesAboveThreshold:       packagesAbove,
		PackagesBelowThreshold:       packagesBelow,
		FilesWithUncoveredLines:      coverage.StatsFilterWithUncoveredLines(current),
		FilesWithMissingExplanations: filesWithMissingExplanations,
		TotalStats:                   coverage.StatsCalcTotal(current),
		HasBaseBreakdown:             len(base) > 0,
		Diff:                         calculateStatsDiff(current, base),
		DiffPercentage:               TotalPercentageDiff(current, base),
	}
}

func detectOverrides(overrides []Override) (bool, bool) {
	hasFileOverrides := false
	hasPackageOverrides := false

	for _, override := range overrides {
		if override.Path == "" {
			continue
		}

		if strings.HasSuffix(override.Path, ".go") || strings.HasSuffix(override.Path, ".go$") {
			hasFileOverrides = true
		} else {
			hasPackageOverrides = true
		}
	}

	return hasFileOverrides, hasPackageOverrides
}

func saveCoverageBreakdown(cfg Config, stats []coverage.Stats) error {
	if cfg.BreakdownFileName == "" {
		return nil
	}

	//nolint:mnd,wrapcheck,gosec // relax
	return os.WriteFile(cfg.BreakdownFileName, coverage.StatsSerialize(stats), 0o644)
}

func loadBaseCoverageBreakdown(cfg Config) ([]coverage.Stats, error) {
	if cfg.Diff.BaseBreakdownFileName == "" {
		return nil, nil
	}

	data, err := os.ReadFile(cfg.Diff.BaseBreakdownFileName)
	if err != nil {
		return nil, fmt.Errorf("reading file content failed: %w", err)
	}

	stats, err := coverage.StatsDeserialize(data)
	if err != nil {
		return nil, fmt.Errorf("deserializing stats file failed: %w", err)
	}

	return stats, nil
}
