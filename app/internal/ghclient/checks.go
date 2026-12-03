package ghclient

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v84/github"

	"github.com/fimskiy/evil-merge-detector/internal/models"
)

const checkName = "Evil Merge Detector"

const (
	// maxSummaryLen is GitHub's limit for a check run summary.
	maxSummaryLen = 65535
	// truncationReserve leaves room for the "not shown" notice.
	truncationReserve = 100
)

func CreateCheckRun(ctx context.Context, client *github.Client, owner, repo, headSHA string) (int64, error) {
	run, _, err := client.Checks.CreateCheckRun(ctx, owner, repo, github.CreateCheckRunOptions{
		Name:    checkName,
		HeadSHA: headSHA,
		Status:  github.Ptr("in_progress"),
	})
	if err != nil {
		return 0, fmt.Errorf("creating check run: %w", err)
	}
	return run.GetID(), nil
}

func UpdateCheckRun(ctx context.Context, client *github.Client, owner, repo string, runID int64, result *models.ScanResult) error {
	conclusion := "success"
	title := "No evil merges detected"
	summary := "All merge commits look clean."

	if result.EvilMerges > 0 {
		conclusion = "failure"
		title = fmt.Sprintf("Found %d evil merge(s)", result.EvilMerges)
		summary = buildSummary(result)
	}

	_, _, err := client.Checks.UpdateCheckRun(ctx, owner, repo, runID, github.UpdateCheckRunOptions{
		Name:       checkName,
		Status:     github.Ptr("completed"),
		Conclusion: github.Ptr(conclusion),
		Output: &github.CheckRunOutput{
			Title:   github.Ptr(title),
			Summary: github.Ptr(summary),
		},
	})
	if err != nil {
		return fmt.Errorf("updating check run: %w", err)
	}
	return nil
}

func FailCheckRun(ctx context.Context, client *github.Client, owner, repo string, runID int64, scanErr error) error {
	_, _, err := client.Checks.UpdateCheckRun(ctx, owner, repo, runID, github.UpdateCheckRunOptions{
		Name:       checkName,
		Status:     github.Ptr("completed"),
		Conclusion: github.Ptr("failure"),
		Output: &github.CheckRunOutput{
			Title:   github.Ptr("Scan failed"),
			Summary: github.Ptr(fmt.Sprintf("Evil Merge Detector encountered an error: %v", scanErr)),
		},
	})
	return err
}

func SkipCheckRun(ctx context.Context, client *github.Client, owner, repo string, runID int64) error {
	_, _, err := client.Checks.UpdateCheckRun(ctx, owner, repo, runID, github.UpdateCheckRunOptions{
		Name:       checkName,
		Status:     github.Ptr("completed"),
		Conclusion: github.Ptr("neutral"),
		Output: &github.CheckRunOutput{
			Title:   github.Ptr("Scan skipped: rate limit"),
			Summary: github.Ptr("This repository is pushing faster than Evil Merge Detector can scan (each scan walks the full branch history). Skipping this push - it'll scan on the next one."),
		},
	})
	return err
}

func buildSummary(result *models.ScanResult) string {
	var sb strings.Builder
	total := countChanges(result)
	fmt.Fprintf(&sb, "Found **%d** evil merge commit(s) with **%d** suspicious change(s).\n\n",
		result.EvilMerges, total)
	fmt.Fprintf(&sb, "| Severity | Commit | File | Detail |\n")
	fmt.Fprintf(&sb, "|----------|--------|------|--------|\n")
	listed := 0
	for _, r := range result.Reports {
		for _, ec := range r.EvilChanges {
			sev := ec.Severity.String()
			row := fmt.Sprintf("| %s | `%s` | `%s` | %s |\n",
				sev, r.ShortHash, ec.FilePath, ec.Detail)
			if sb.Len()+len(row) > maxSummaryLen-truncationReserve {
				fmt.Fprintf(&sb, "\n...and %d more change(s) not shown.\n", total-listed)
				return sb.String()
			}
			sb.WriteString(row)
			listed++
		}
	}
	return sb.String()
}

func countChanges(result *models.ScanResult) int {
	n := 0
	for _, r := range result.Reports {
		n += len(r.EvilChanges)
	}
	return n
}
