package ghclient

import (
	"fmt"
	"strings"
	"testing"

	"github.com/fimskiy/evil-merge-detector/internal/models"
)

func TestBuildSummary_RespectsGitHubLimit(t *testing.T) {
	tests := []struct {
		name          string
		findings      int
		wantTruncated bool
	}{
		{name: "few findings are all listed", findings: 3, wantTruncated: false},
		{name: "many findings are truncated", findings: 5000, wantTruncated: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			report := models.MergeReport{ShortHash: "abc1234"}
			for i := range tt.findings {
				report.EvilChanges = append(report.EvilChanges, models.EvilChange{
					FilePath: fmt.Sprintf("dir/file-%d.go", i),
					Detail:   "File unchanged in both branches but modified in merge commit",
				})
			}
			result := &models.ScanResult{EvilMerges: 1, Reports: []models.MergeReport{report}}

			summary := buildSummary(result)

			if len(summary) > maxSummaryLen {
				t.Errorf("summary length %d exceeds %d", len(summary), maxSummaryLen)
			}
			if got := strings.Contains(summary, "more change(s) not shown"); got != tt.wantTruncated {
				t.Errorf("truncation notice present = %v, want %v", got, tt.wantTruncated)
			}
			listed := strings.Count(summary, "`abc1234`")
			omitted := 0
			if i := strings.Index(summary, "...and "); i >= 0 {
				if _, err := fmt.Sscanf(summary[i:], "...and %d", &omitted); err != nil {
					t.Fatalf("parsing omitted count: %v", err)
				}
			}
			if listed+omitted != tt.findings {
				t.Errorf("listed %d + omitted %d != %d findings", listed, omitted, tt.findings)
			}
		})
	}
}
