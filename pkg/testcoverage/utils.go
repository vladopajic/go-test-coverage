package testcoverage

import (
	"regexp"
)

type regRule struct {
	reg       *regexp.Regexp
	threshold int
}

func matches(regexps []regRule, str string) (int, bool) {
	for _, r := range regexps {
		if r.reg.MatchString(str) {
			return r.threshold, true
		}
	}

	return 0, false
}

func compileOverridePathRules(cfg Config) []regRule {
	if len(cfg.Override) == 0 {
		return nil
	}

	compiled := make([]regRule, 0, len(cfg.Override))

	for _, o := range cfg.Override {
		if o.Path == "" {
			continue
		}

		compiled = append(compiled, regRule{
			reg:       regexp.MustCompile(o.Path),
			threshold: o.Threshold,
		})
	}

	return compiled
}
