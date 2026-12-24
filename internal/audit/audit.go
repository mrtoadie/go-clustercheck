// Package audit defines the check interface and result types.
//
// Design principle: checks produce DATA, rendering happens separately
// (internal/report), and scoring is a pure aggregation (internal/score).
package audit

import (
	"context"
	"fmt"

	"github.com/mrtoadie/go-clustercheck/internal/kube"
)

// Status classifies a check outcome.
type Status int

const (
	StatusOK Status = iota
	StatusWarn
	StatusFail
	StatusInfo
)

// Line is one key/value detail row within a check result.
type Line struct {
	Key    string
	Value  string
	Status Status // coloring hint for the terminal renderer
}

// ScoreImpact describes how a result contributes to the production
// readiness score. Passed/Failed is decided HERE by the check (which has
// full context), the score package only sums up and renders.
type ScoreImpact struct {
	CheckName string
	Passed    bool
	Detail    string
	Weight    int

	// Partial credit (optional): if OutOf > 0, this criterion earns
	// Weight * Achieved / OutOf points instead of the binary Passed
	// value. Use for coverage-style checks (alive services, labeled
	// namespaces, NP-covered namespaces). Keep hard criteria binary.
	Achieved int
	OutOf    int
}

// Result is the structured outcome of a single check.
type Result struct {
	Title  string
	Status Status
	Lines  []Line
	Err    error
	Scored bool          // participates in the readiness score
	Scores []ScoreImpact // one entry per scored criterion (a check may contribute several)
}

// Check is one audit function.
type Check interface {
	Name() string
	Run(ctx context.Context, c *kube.Client) Result
}

// Check plural
func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %ss", n, word)
}
