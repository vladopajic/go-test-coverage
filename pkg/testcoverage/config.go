package testcoverage

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"

	yaml "gopkg.in/yaml.v3"

	"github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage/badgestorer"
)

const HiddenValue = "***"

type Format int

const (
	Invalid                 Format = 0
	ShowFilesAboveThreshold Format = 1 << iota
	ShowFilesBelowThreshold
	ShowPackagesAboveThreshold
	ShowPackagesBelowThreshold
	ShowUncoveredLines
	ShowMissingExplanations
	ShowDiff
)

const ShowDefault = ShowFilesBelowThreshold | ShowPackagesBelowThreshold |
	ShowUncoveredLines | ShowMissingExplanations | ShowDiff

var (
	ErrThresholdNotInRange         = errors.New("threshold must be in range [0 - 100]")
	ErrCoverageProfileNotSpecified = errors.New("coverage profile file not specified")
	ErrRegExpNotValid              = errors.New("regular expression is not valid")
	ErrCDNOptionNotSet             = errors.New("CDN options are not valid")
	ErrGitOptionNotSet             = errors.New("git options are not valid")
)

type Config struct {
	GithubCommentReport    bool       `yaml:"-"`
	GithubToken            string     `yaml:"-"`
	Profile                string     `yaml:"profile"`
	Debug                  bool       `yaml:"-"`
	SourceDir              string     `yaml:"-"`
	Threshold              Threshold  `yaml:"threshold"`
	Override               []Override `yaml:"override,omitempty"`
	Exclude                Exclude    `yaml:"exclude"`
	BreakdownFileName      string     `yaml:"breakdown-file-name"`
	GithubActionOutput     bool       `yaml:"github-action-output"`
	Diff                   Diff       `yaml:"diff"`
	Badge                  Badge      `yaml:"-"`
	ForceAnnotationComment bool       `yaml:"force-annotation-comment"`
	Format                 Format     `yaml:"-"`
}
type Threshold struct {
	File    int `yaml:"file"`
	Package int `yaml:"package"`
	Total   int `yaml:"total"`
}

type Override struct {
	Threshold int    `yaml:"threshold"`
	Path      string `yaml:"path"`
}

type Exclude struct {
	Paths                   []string `yaml:"paths,omitempty"`
	SingleReturnErrorChecks bool     `yaml:"single-return-error-checks,omitempty"`
}

type Diff struct {
	BaseBreakdownFileName string   `yaml:"base-breakdown-file-name"`
	Threshold             *float64 `yaml:"threshold,omitempty"`
}

type Badge struct {
	FileName string
	CDN      badgestorer.CDN
	Git      badgestorer.Git
}

// Redacted returns a copy of Config with sensitive credentials obscured.
func (c Config) Redacted() Config {
	r := c

	if r.GithubToken != "" {
		r.GithubToken = HiddenValue
	}

	if r.Badge.CDN.Key != "" {
		r.Badge.CDN.Key = HiddenValue
	}

	if r.Badge.CDN.Secret != "" {
		r.Badge.CDN.Secret = HiddenValue
	}

	if r.Badge.Git.Token != "" {
		r.Badge.Git.Token = HiddenValue
	}

	return r
}

//nolint:cyclop // relax
func (c Config) Validate() error {
	validateRegexp := func(s string) error {
		_, err := regexp.Compile(s)
		return err //nolint:wrapcheck // error is wrapped at level above
	}

	if c.Profile == "" {
		return ErrCoverageProfileNotSpecified
	}

	if err := c.validateThreshold(); err != nil {
		return err
	}

	for i, pattern := range c.Exclude.Paths {
		if err := validateRegexp(pattern); err != nil {
			return fmt.Errorf("%w for excluded paths element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	for i, o := range c.Override {
		if !inRange(o.Threshold) {
			return fmt.Errorf("override element[%d] %w", i, ErrThresholdNotInRange)
		}

		if o.Path == "" {
			return fmt.Errorf("%w for override element[%d]: path is empty", ErrRegExpNotValid, i)
		}

		if err := validateRegexp(o.Path); err != nil {
			return fmt.Errorf("%w for override element[%d]: %w", ErrRegExpNotValid, i, err)
		}
	}

	if err := c.validateCDN(); err != nil {
		return fmt.Errorf("%w: %s", ErrCDNOptionNotSet, err.Error())
	}

	if err := c.validateGit(); err != nil {
		return fmt.Errorf("%w: %s", ErrGitOptionNotSet, err.Error())
	}

	return c.validateComment()
}

func (c Config) validateComment() error {
	if c.GithubCommentReport && c.GithubToken == "" {
		return errors.New("github-token is required when comment is enabled")
	}

	return nil
}

func (c Config) validateThreshold() error {
	if !inRange(c.Threshold.File) {
		return fmt.Errorf("file %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Package) {
		return fmt.Errorf("package %w", ErrThresholdNotInRange)
	}

	if !inRange(c.Threshold.Total) {
		return fmt.Errorf("total %w", ErrThresholdNotInRange)
	}

	return nil
}

//nolint:cyclop // relax
func (c Config) validateCDN() error {
	cdn := c.Badge.CDN

	// A CDN badge is enabled by supplying at least one of its required settings.
	// ForcePathStyle is an optional S3 client setting and does not enable the feature.
	if cdn.Key == "" && cdn.Secret == "" && cdn.Region == "" &&
		cdn.FileName == "" && cdn.BucketName == "" && cdn.Endpoint == "" {
		return nil
	}

	if cdn.Key == "" {
		return errors.New("property [key] should be set")
	}

	if cdn.Secret == "" {
		return errors.New("property [secret] should be set")
	}

	if cdn.Region == "" {
		return errors.New("property [region] should be set")
	}

	if cdn.FileName == "" {
		return errors.New("property [filename] should be set")
	}

	if cdn.BucketName == "" {
		return errors.New("property [bucketname] should be set")
	}

	if cdn.Endpoint == "" {
		return errors.New("property [endpoint] should be set")
	}

	return nil
}

//nolint:cyclop // relax
func (c Config) validateGit() error {
	git := c.Badge.Git

	// A Git badge is enabled by supplying at least one of its required settings.
	if git.Token == "" && git.Owner == "" && git.Repository == "" &&
		git.Branch == "" && git.FileName == "" {
		return nil
	}

	if git.Token == "" {
		return errors.New("property [token] should be set")
	}

	if git.Owner == "" {
		return errors.New("property [owner] should be set")
	}

	if git.Repository == "" {
		return errors.New("property [repository] should be set")
	}

	if git.Branch == "" {
		return errors.New("property [branch] should be set")
	}

	if git.FileName == "" {
		return errors.New("property [filename] should be set")
	}

	return nil
}

func ConfigFromFile(cfg *Config, filename string) error {
	source, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed reading file: %w", err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)

	if err = decoder.Decode(cfg); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("failed parsing config file: %w", err)
	}

	return nil
}

func inRange(t int) bool { return t >= 0 && t <= 100 }
