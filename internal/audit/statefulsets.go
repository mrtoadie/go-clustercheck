package audit

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/mrtoadie/go-clustercheck/internal/kube"
)

// StatefulSets verifies that every StatefulSet has all replicas ready:
// desired (spec.replicas) vs readyReplicas. Additionally reports a
// rollout still in progress (currentRevision != updateRevision) -
// that's not necessarily a failure, but worth seeing in an audit.
type StatefulSets struct{}

// NewStatefulSets returns the check instance.
func NewStatefulSets() StatefulSets { return StatefulSets{} }

// Name implements Check.
func (StatefulSets) Name() string { return "StatefulSet Readiness" }

// Run implements Check.
func (StatefulSets) Run(ctx context.Context, c *kube.Client) Result {
	res := Result{Title: "StatefulSet Readiness"}

	sts, err := c.StatefulSetsAll(ctx)
	if err != nil {
		res.Err = err
		return res
	}

	incomplete := 0
	rolling := 0
	var details []string
	for _, s := range sts.Items {
		desired := 1
		if s.Spec.Replicas != nil {
			desired = int(*s.Spec.Replicas)
		}
		// scaled off on purpose - not a finding
		if desired == 0 {
			continue
		}
		if s.Status.ReadyReplicas < desired {
			incomplete++
			if len(details) < 8 {
				details = append(details, fmt.Sprintf("%s/%s: %d desired, %d ready",
					s.Meta.Namespace, s.Meta.Name, desired, s.Status.ReadyReplicas))
			}
		}
		if s.Status.UpdateRevision != "" && s.Status.CurrentRevision != s.Status.UpdateRevision {
			rolling++
		}
	}

	res.Lines = append(res.Lines, Line{
		Key:    "StatefulSets",
		Value:  fmt.Sprintf("%d total", len(sts.Items)),
		Status: StatusInfo,
	})

	switch {
	case incomplete > 0:
		res.Status = StatusWarn
		sort.Strings(details)
		res.Lines = append(res.Lines, Line{
			Key: "Incomplete",
			Value: fmt.Sprintf("%s with unready replicas: %s",
				plural(incomplete, "StatefulSet"), strings.Join(details, ", ")),
			Status: StatusWarn,
		})
	case len(sts.Items) > 0:
		res.Status = StatusOK
		res.Lines = append(res.Lines, Line{
			Key:    "Readiness",
			Value:  "all StatefulSets fully ready",
			Status: StatusOK,
		})
	}

	if rolling > 0 {
		res.Lines = append(res.Lines, Line{
			Key: "Rollout",
			Value: fmt.Sprintf("%s mid-rollout (currentRevision != updateRevision)",
				plural(rolling, "StatefulSet")),
			Status: StatusInfo,
		})
	}

	res.Scores = append(res.Scores, ScoreImpact{
		CheckName: "StatefulSet Readiness",
		Passed:    incomplete == 0 && len(sts.Items) > 0,
		Weight:    2,
		Detail:    fmt.Sprintf("%d incomplete of %s", incomplete, plural(len(sts.Items), "StatefulSet")),
	})

	return res
}
