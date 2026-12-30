package testcoverage_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/yaml.v3"

	. "github.com/vladopajic/go-test-coverage/v2/pkg/testcoverage"
)

const nonEmptyStr = "any"

func Test_Config_Redacted(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	cfg.Badge.CDN.Secret = nonEmptyStr
	cfg.Badge.CDN.Key = nonEmptyStr

	r := cfg.Redacted()

	// redacted should not be equal to original
	assert.NotEqual(t, cfg, r)

	// original should not change
	assert.Equal(t, nonEmptyStr, cfg.Badge.Git.Token)
	assert.Equal(t, nonEmptyStr, cfg.Badge.CDN.Secret)
	assert.Equal(t, nonEmptyStr, cfg.Badge.CDN.Key)

	// redacted should have hidden values
	assert.Equal(t, HiddenValue, r.Badge.Git.Token)
	assert.Equal(t, HiddenValue, r.Badge.CDN.Secret)
	assert.Equal(t, HiddenValue, r.Badge.CDN.Key)

	// redacted config of empty field should not do anything
	r = Config{}.Redacted()
	assert.Empty(t, r.Badge.Git.Token)
	assert.Empty(t, r.Badge.CDN.Secret)
	assert.Empty(t, r.Badge.CDN.Key)
}

func Test_Config_Validate(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	assert.NoError(t, cfg.Validate())

	cfg = newValidCfg()
	cfg.Profile = ""
	assert.ErrorIs(t, cfg.Validate(), ErrCoverageProfileNotSpecified)

	cfg = newValidCfg()
	cfg.Threshold.File = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.File = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Package = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Package = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Total = 101
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Threshold.Total = -1
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Override = []Override{{Threshold: 101}}
	assert.ErrorIs(t, cfg.Validate(), ErrThresholdNotInRange)

	cfg = newValidCfg()
	cfg.Override = []Override{{Threshold: 100, Path: "("}}
	assert.ErrorIs(t, cfg.Validate(), ErrRegExpNotValid)

	cfg = newValidCfg()
	cfg.Override = []Override{{Threshold: 100}}
	assert.ErrorIs(t, cfg.Validate(), ErrRegExpNotValid)
	assert.ErrorContains(t, cfg.Validate(), "override element[0]: path is empty")

	cfg = newValidCfg()
	cfg.Exclude.Paths = []string{"("}
	assert.ErrorIs(t, cfg.Validate(), ErrRegExpNotValid)
}

func Test_Config_ValidateCDN(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	cfg.Badge.CDN.Secret = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrCDNOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.CDN.Secret = nonEmptyStr
	cfg.Badge.CDN.Key = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrCDNOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.CDN.Secret = nonEmptyStr
	cfg.Badge.CDN.Key = nonEmptyStr
	cfg.Badge.CDN.Region = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrCDNOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.CDN.Secret = nonEmptyStr
	cfg.Badge.CDN.Key = nonEmptyStr
	cfg.Badge.CDN.Region = nonEmptyStr
	cfg.Badge.CDN.BucketName = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrCDNOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.CDN.Secret = nonEmptyStr
	cfg.Badge.CDN.Key = nonEmptyStr
	cfg.Badge.CDN.Region = nonEmptyStr
	cfg.Badge.CDN.BucketName = nonEmptyStr
	cfg.Badge.CDN.FileName = nonEmptyStr
	cfg.Badge.CDN.Endpoint = nonEmptyStr
	assert.NoError(t, cfg.Validate())
}

func Test_Config_ValidateCDN_OptionalSettingDoesNotEnableBadge(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	cfg.Badge.CDN.ForcePathStyle = true

	assert.NoError(t, cfg.Validate())
}

func Test_Config_ValidateMissingBadgeFields(t *testing.T) {
	t.Parallel()

	//nolint:lll // realx
	tests := []struct {
		name  string
		set   func(*Config)
		err   error
		field string
	}{
		{"cdn secret", func(c *Config) { c.Badge.CDN.Key = nonEmptyStr }, ErrCDNOptionNotSet, "secret"},
		{"cdn bucket", func(c *Config) {
			c.Badge.CDN.Key, c.Badge.CDN.Secret, c.Badge.CDN.Region, c.Badge.CDN.FileName = nonEmptyStr, nonEmptyStr, nonEmptyStr, nonEmptyStr
		}, ErrCDNOptionNotSet, "bucketname"},
		{"cdn endpoint", func(c *Config) {
			c.Badge.CDN.Key, c.Badge.CDN.Secret, c.Badge.CDN.Region, c.Badge.CDN.FileName, c.Badge.CDN.BucketName = nonEmptyStr, nonEmptyStr, nonEmptyStr, nonEmptyStr, nonEmptyStr
		}, ErrCDNOptionNotSet, "endpoint"},
		{"git token", func(c *Config) { c.Badge.Git.Owner = nonEmptyStr }, ErrGitOptionNotSet, "token"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := newValidCfg()
			tc.set(&cfg)
			err := cfg.Validate()
			assert.ErrorIs(t, err, tc.err)
			assert.ErrorContains(t, err, "property ["+tc.field+"] should be set")
		})
	}
}

func Test_Config_ValidateGit(t *testing.T) {
	t.Parallel()

	cfg := newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrGitOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	cfg.Badge.Git.Owner = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrGitOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	cfg.Badge.Git.Owner = nonEmptyStr
	cfg.Badge.Git.Repository = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrGitOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	cfg.Badge.Git.Owner = nonEmptyStr
	cfg.Badge.Git.Repository = nonEmptyStr
	cfg.Badge.Git.Branch = nonEmptyStr
	assert.ErrorIs(t, cfg.Validate(), ErrGitOptionNotSet)

	cfg = newValidCfg()
	cfg.Badge.Git.Token = nonEmptyStr
	cfg.Badge.Git.Owner = nonEmptyStr
	cfg.Badge.Git.Repository = nonEmptyStr
	cfg.Badge.Git.Branch = nonEmptyStr
	cfg.Badge.Git.FileName = nonEmptyStr
	assert.NoError(t, cfg.Validate())
}

func Test_ConfigFromFile(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		return
	}

	setFileWithContent := func(name string, content []byte) {
		f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Errorf("could not open file: %v", err)
		}

		_, err = f.Write(content)
		assert.NoError(t, err)

		assert.NoError(t, f.Close())
	}

	t.Run("no file", func(t *testing.T) {
		t.Parallel()

		cfg := Config{}
		err := ConfigFromFile(&cfg, t.TempDir())
		assert.Error(t, err)
		assert.Equal(t, Config{}, cfg)
	})

	t.Run("invalid file", func(t *testing.T) {
		t.Parallel()

		fileName := t.TempDir() + "file.yml"
		setFileWithContent(fileName, []byte("-----"))

		cfg := Config{}
		err := ConfigFromFile(&cfg, fileName)
		assert.Error(t, err)
		assert.Equal(t, Config{}, cfg)
	})

	//nolint:misspell // testing misspells in configuration
	t.Run("unknown field", func(t *testing.T) {
		t.Parallel()

		fileName := t.TempDir() + "file.yml"
		setFileWithContent(fileName, []byte("threshhold: 100\n"))

		cfg := Config{}
		err := ConfigFromFile(&cfg, fileName)
		assert.ErrorContains(t, err, "field threshhold not found")
		assert.Equal(t, Config{}, cfg)
	})

	t.Run("ok file", func(t *testing.T) {
		t.Parallel()

		savedCfg := nonZeroConfig()
		data, err := yaml.Marshal(savedCfg)
		assert.NoError(t, err)

		fileName := t.TempDir() + "file.yml"
		setFileWithContent(fileName, data)

		cfg := Config{}
		err = ConfigFromFile(&cfg, fileName)
		assert.NoError(t, err)
		assert.Equal(t, savedCfg, cfg)
	})

	t.Run("example file", func(t *testing.T) {
		t.Parallel()

		cfg := Config{}
		filename := "../../.testcoverage.example.yml"
		err := ConfigFromFile(&cfg, filename)
		assert.NoError(t, err)
	})
}

func TestConfigYamlParse(t *testing.T) {
	t.Parallel()

	zeroCfg := nonZeroConfig()
	data, err := yaml.Marshal(zeroCfg)
	assert.NoError(t, err)
	assert.YAMLEq(t, string(data), nonZeroYaml())

	cfg := Config{}
	err = yaml.Unmarshal([]byte(nonZeroYaml()), &cfg)
	assert.NoError(t, err)
	assert.Equal(t, nonZeroConfig(), cfg)
}

func nonZeroConfig() Config {
	return Config{
		Profile:   "cover.out",
		Threshold: Threshold{100, 100, 100},
		Override:  []Override{{Path: "pathToFile", Threshold: 99}},
		Exclude: Exclude{
			Paths:                   []string{"path1", "path2"},
			SingleReturnErrorChecks: true,
		},
		BreakdownFileName: "breakdown.testcoverage",
		Diff: Diff{
			BaseBreakdownFileName: "breakdown.testcoverage",
			Threshold:             ptr(-1.01),
		},
		GithubActionOutput:     true,
		ForceAnnotationComment: false,
	}
}

func nonZeroYaml() string {
	return `
profile: cover.out
threshold:
    file: 100
    package: 100
    total: 100
override:
    - threshold: 99
      path: pathToFile
force-annotation-comment: false
exclude:
  paths:
    - path1
    - path2
  single-return-error-checks: true
breakdown-file-name: 'breakdown.testcoverage'
diff:
  base-breakdown-file-name: 'breakdown.testcoverage'
  threshold: -1.01
github-action-output: true`
}

func newValidCfg() Config {
	return Config{Profile: "cover.out"}
}
