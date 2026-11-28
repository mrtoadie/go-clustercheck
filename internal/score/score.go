// Package score aggregates check results into a production readiness
// score. Criteria carry explicit weights: fundamental health (nodes,
// crashloops) outweighs hardening items (policies, hygiene).
//
// It is intentionally dumb: checks decide pass/fail (they own the
// context), the score package counts weighted points and renders.
//
// Partial credit: ScoreImpact may carry Achieved/OutOf for coverage-style
// criteria (e.g. alive services). Those earn Weight * Achieved/OutOf
// points instead of the binary Passed outcome.
package score

import (
	"fmt"
	"math"

	"github.com/mrtoadie/go-clustercheck/internal/audit"
)

// Report is the aggregated score output.
type Report struct {
	PassedPoints float64 // weighted points earned
	TotalPoints  float64 // weighted points possible
	Criteria     int     // number of scored criteria
	Percent      int
	Entries      []audit.ScoreImpact
}

// weight normalizes an unset weight to 1.
func weight(si audit.ScoreImpact) float64 {
	if si.Weight <= 0 {
		return 1
	}
	return float64(si.Weight)
}

// pointsFor converts one criterion into earned points. Coverage criteria
// (OutOf > 0) earn proportional credit; hard criteria stay binary via
// Passed. OutOf == 0 guards against division by zero.
func pointsFor(si audit.ScoreImpact) float64 {
	w := weight(si)
	if si.OutOf > 0 {
		switch {
		case si.Achieved >= si.OutOf:
			return w
		case si.Achieved <= 0:
			return 0
		default:
			return w * float64(si.Achieved) / float64(si.OutOf)
		}
	}
	if si.Passed {
		return w
	}
	return 0
}

// Aggregate collects all scored criteria from the results.
func Aggregate(results []audit.Result) Report {
	rep := Report{}
	for _, res := range results {
		for _, si := range res.Scores {
			if si.CheckName == "" {
				continue
			}
			rep.Criteria++
			rep.TotalPoints += weight(si)
			rep.PassedPoints += pointsFor(si)
			rep.Entries = append(rep.Entries, si)
		}
	}
	if rep.TotalPoints == 0 {
		return rep
	}
	rep.Percent = int(math.Round(rep.PassedPoints / rep.TotalPoints * 100))
	return rep
}

// Grade returns a color code per score band.
func (r Report) Grade() string {
	switch {
	case r.Percent >= 90:
		return "green"
	case r.Percent >= 70:
		return "yellow"
	default:
		return "red"
	}
}

// Line is the single-line summary for the terminal footer. Fractional
// points are shown with one decimal, clean integer totals stay integer.
func (r Report) Line() string {
	points := fmt.Sprintf("%d/%d", int(r.PassedPoints), int(r.TotalPoints))
	if r.PassedPoints != math.Trunc(r.PassedPoints) {
		points = fmt.Sprintf("%.1f/%d", r.PassedPoints, int(r.TotalPoints))
	}
	return fmt.Sprintf("Readiness Score: %d%% (%s weighted points, %d criteria) [grade: %s]",
		r.Percent, points, r.Criteria, r.Grade())
}
