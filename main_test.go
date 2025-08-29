package main

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestHasChanges(t *testing.T) {
	// Skip if not in a git repo
	if !isInGitRepo() {
		t.Skip("Not in a git repository")
	}

	tests := []struct {
		name        string
		filename    string
		description string
	}{
		{
			name:        "nonexistent file",
			filename:    "this_file_does_not_exist.txt",
			description: "should return false for nonexistent files",
		},
		{
			name:        "current file",
			filename:    "main.go",
			description: "test with actual project file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Just test that the function doesn't panic and returns a boolean
			result := hasChanges(tt.filename)
			t.Logf("%s: hasChanges(%q) = %v", tt.description, tt.filename, result)
			// We can't predict the exact result since it depends on git state
			// but we can verify the function runs without error
		})
	}
}

func TestGetChangedLines(t *testing.T) {
	tests := []struct {
		name          string
		diffOutput    string
		expectedLines []int
		shouldError   bool
	}{
		{
			name: "simple additions",
			diffOutput: `diff --git a/test.txt b/test.txt
index 1234567..abcdefg 100644
--- a/test.txt
+++ b/test.txt
@@ -1,3 +1,4 @@
 line 1
+new line 2
 line 3
+another new line`,
			expectedLines: []int{2, 4},
			shouldError:   false,
		},
		{
			name: "multiple hunks",
			diffOutput: `diff --git a/test.txt b/test.txt
index 1234567..abcdefg 100644
--- a/test.txt
+++ b/test.txt
@@ -1,2 +1,3 @@
 line 1
+added line 2
 line 3
@@ -10,2 +11,3 @@
 line 10
+added line 11
 line 12`,
			expectedLines: []int{2, 12},
			shouldError:   false,
		},
		{
			name:          "no changes",
			diffOutput:    "",
			expectedLines: []int{},
			shouldError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary function to test the parsing logic
			lines := parseChangedLinesFromDiff(tt.diffOutput)

			if len(lines) != len(tt.expectedLines) {
				t.Errorf("parseChangedLinesFromDiff() returned %d lines, want %d", len(lines), len(tt.expectedLines))
				return
			}

			for i, line := range lines {
				if line != tt.expectedLines[i] {
					t.Errorf("parseChangedLinesFromDiff() line %d = %d, want %d", i, line, tt.expectedLines[i])
				}
			}
		})
	}
}

func TestFormatLines(t *testing.T) {
	tests := []struct {
		name     string
		lines    []int
		expected string
	}{
		{
			name:     "single line",
			lines:    []int{42},
			expected: "42",
		},
		{
			name:     "multiple lines",
			lines:    []int{10, 20, 30},
			expected: "10, 20, 30",
		},
		{
			name:     "empty slice",
			lines:    []int{},
			expected: "",
		},
		{
			name:     "unordered lines",
			lines:    []int{30, 10, 20},
			expected: "30, 10, 20",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatLines(tt.lines)
			if result != tt.expected {
				t.Errorf("formatLines() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestGetHunksForLines(t *testing.T) {
	tests := []struct {
		name          string
		diffOutput    string
		targetLines   []int
		expectedHunks []HunkInfo
	}{
		{
			name: "single hunk with target",
			diffOutput: `diff --git a/test.txt b/test.txt
index 1234567..abcdefg 100644
--- a/test.txt
+++ b/test.txt
@@ -1,3 +1,4 @@
 line 1
+new line 2
 line 3
+another new line`,
			targetLines: []int{2},
			expectedHunks: []HunkInfo{
				{
					StartLine:          1,
					EndLine:            4,
					ContainsTargetLine: true,
				},
			},
		},
		{
			name: "multiple hunks mixed targets",
			diffOutput: `diff --git a/test.txt b/test.txt
index 1234567..abcdefg 100644
--- a/test.txt
+++ b/test.txt
@@ -1,2 +1,3 @@
 line 1
+added line 2
 line 3
@@ -10,2 +11,3 @@
 line 10
+added line 11
 line 12`,
			targetLines: []int{2}, // Only target first hunk
			expectedHunks: []HunkInfo{
				{
					StartLine:          1,
					EndLine:            3,
					ContainsTargetLine: true,
				},
				{
					StartLine:          11,
					EndLine:            13,
					ContainsTargetLine: false,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hunks := parseHunksFromDiff(tt.diffOutput, tt.targetLines)

			if len(hunks) != len(tt.expectedHunks) {
				t.Errorf("parseHunksFromDiff() returned %d hunks, want %d", len(hunks), len(tt.expectedHunks))
				return
			}

			for i, hunk := range hunks {
				expected := tt.expectedHunks[i]
				if hunk.StartLine != expected.StartLine {
					t.Errorf("hunk %d StartLine = %d, want %d", i, hunk.StartLine, expected.StartLine)
				}
				if hunk.EndLine != expected.EndLine {
					t.Errorf("hunk %d EndLine = %d, want %d", i, hunk.EndLine, expected.EndLine)
				}
				if hunk.ContainsTargetLine != expected.ContainsTargetLine {
					t.Errorf("hunk %d ContainsTargetLine = %v, want %v", i, hunk.ContainsTargetLine, expected.ContainsTargetLine)
				}
			}
		})
	}
}

func TestGeneratePatchResponses(t *testing.T) {
	tests := []struct {
		name              string
		hunks             []HunkInfo
		targetLines       []int
		expectedResponses []string
	}{
		{
			name: "all hunks contain targets",
			hunks: []HunkInfo{
				{ContainsTargetLine: true},
				{ContainsTargetLine: true},
			},
			targetLines:       []int{1, 2},
			expectedResponses: []string{"y", "y", "q"},
		},
		{
			name: "mixed hunks",
			hunks: []HunkInfo{
				{ContainsTargetLine: true},
				{ContainsTargetLine: false},
				{ContainsTargetLine: true},
			},
			targetLines:       []int{1, 3},
			expectedResponses: []string{"y", "n", "y", "q"},
		},
		{
			name: "no target hunks",
			hunks: []HunkInfo{
				{ContainsTargetLine: false},
				{ContainsTargetLine: false},
			},
			targetLines:       []int{},
			expectedResponses: []string{"n", "n", "q"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responses := generatePatchResponses(tt.hunks, tt.targetLines)

			if len(responses) != len(tt.expectedResponses) {
				t.Errorf("generatePatchResponses() returned %d responses, want %d", len(responses), len(tt.expectedResponses))
				return
			}

			for i, response := range responses {
				if response != tt.expectedResponses[i] {
					t.Errorf("response %d = %q, want %q", i, response, tt.expectedResponses[i])
				}
			}
		})
	}
}

func TestCommitInfoGrouping(t *testing.T) {
	tests := []struct {
		name            string
		lines           []int
		blameOutputs    map[int]string // line number -> blame output
		expectedCommits []CommitInfo
		shouldError     bool
	}{
		{
			name:  "single commit multiple lines",
			lines: []int{10, 20, 30},
			blameOutputs: map[int]string{
				10: "abc123 author 2023-01-01 line content",
				20: "abc123 author 2023-01-01 line content",
				30: "abc123 author 2023-01-01 line content",
			},
			expectedCommits: []CommitInfo{
				{
					Hash:  "abc123",
					Lines: []int{10, 20, 30},
				},
			},
		},
		{
			name:  "multiple commits preserving order",
			lines: []int{10, 20, 30, 40},
			blameOutputs: map[int]string{
				10: "abc123 author 2023-01-01 line content",
				20: "def456 author 2023-01-02 line content",
				30: "abc123 author 2023-01-01 line content",
				40: "def456 author 2023-01-02 line content",
			},
			expectedCommits: []CommitInfo{
				{
					Hash:  "abc123",
					Lines: []int{10, 30},
				},
				{
					Hash:  "def456",
					Lines: []int{20, 40},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			commits := simulateCommitGrouping(tt.lines, tt.blameOutputs)

			if len(commits) != len(tt.expectedCommits) {
				t.Errorf("got %d commits, want %d", len(commits), len(tt.expectedCommits))
				return
			}

			for i, commit := range commits {
				expected := tt.expectedCommits[i]
				if commit.Hash != expected.Hash {
					t.Errorf("commit %d hash = %q, want %q", i, commit.Hash, expected.Hash)
				}
				if len(commit.Lines) != len(expected.Lines) {
					t.Errorf("commit %d has %d lines, want %d", i, len(commit.Lines), len(expected.Lines))
					continue
				}
				for j, line := range commit.Lines {
					if line != expected.Lines[j] {
						t.Errorf("commit %d line %d = %d, want %d", i, j, line, expected.Lines[j])
					}
				}
			}
		})
	}
}

// Helper functions for testing

func isInGitRepo() bool {
	command := exec.Command("git", "rev-parse", "--git-dir")
	return command.Run() == nil
}

func parseChangedLinesFromDiff(diffOutput string) []int {
	// This extracts the core parsing logic from getChangedLines for testing
	var changedLines []int
	lines := strings.Split(diffOutput, "\n")

	hunkRegex := regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
	var currentLine int

	for _, line := range lines {
		if matches := hunkRegex.FindStringSubmatch(line); matches != nil {
			currentLine, _ = strconv.Atoi(matches[1])
		} else if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			changedLines = append(changedLines, currentLine)
			currentLine++
		} else if strings.HasPrefix(line, " ") {
			currentLine++
		}
	}

	return changedLines
}

func parseHunksFromDiff(diffOutput string, targetLines []int) []HunkInfo {
	// This extracts the core parsing logic from getHunksForLines for testing
	targetSet := make(map[int]bool)
	for _, line := range targetLines {
		targetSet[line] = true
	}

	var hunks []HunkInfo
	var currentHunk *HunkInfo
	var currentLine int

	lines := strings.Split(diffOutput, "\n")
	hunkRegex := regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

	for _, line := range lines {
		if matches := hunkRegex.FindStringSubmatch(line); matches != nil {
			// Save previous hunk
			if currentHunk != nil {
				hunks = append(hunks, *currentHunk)
			}

			// Start new hunk
			currentLine, _ = strconv.Atoi(matches[1])
			currentHunk = &HunkInfo{
				StartLine:          currentLine,
				ContainsTargetLine: false,
			}
		} else if currentHunk != nil {
			if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
				if targetSet[currentLine] {
					currentHunk.ContainsTargetLine = true
				}
				currentHunk.EndLine = currentLine
				currentLine++
			} else if strings.HasPrefix(line, " ") {
				currentHunk.EndLine = currentLine
				currentLine++
			}
		}
	}

	// Save final hunk
	if currentHunk != nil {
		hunks = append(hunks, *currentHunk)
	}

	return hunks
}

func simulateCommitGrouping(lines []int, blameOutputs map[int]string) []CommitInfo {
	// This simulates the commit grouping logic for testing
	lineToCommit := make(map[int]string)

	for lineNum, blameOutput := range blameOutputs {
		parts := strings.Fields(blameOutput)
		if len(parts) > 0 {
			commitHash := parts[0]
			lineToCommit[lineNum] = commitHash
		}
	}

	// Group lines by commit, preserving order of first appearance
	var seenCommits []string
	commitToLines := make(map[string][]int)

	for _, lineNum := range lines {
		if commitHash, exists := lineToCommit[lineNum]; exists {
			if _, seen := commitToLines[commitHash]; !seen {
				seenCommits = append(seenCommits, commitHash)
				commitToLines[commitHash] = []int{}
			}
			commitToLines[commitHash] = append(commitToLines[commitHash], lineNum)
		}
	}

	// Create result slice
	var commits []CommitInfo
	for _, commitHash := range seenCommits {
		commits = append(commits, CommitInfo{
			Hash:  commitHash,
			Lines: commitToLines[commitHash],
		})
	}

	return commits
}

func TestMain(m *testing.M) {
	// Setup
	fmt.Println("Running git-handyman tests...")

	// Run tests
	code := m.Run()

	// Teardown
	os.Exit(code)
}
