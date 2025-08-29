package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// ANSI color codes
const (
	RED     = "\033[31m"
	GREEN   = "\033[32m"
	YELLOW  = "\033[33m"
	BLUE    = "\033[34m"
	MAGENTA = "\033[35m"
	CYAN    = "\033[36m"
	RESET   = "\033[0m"
)

// - ❌ Red: Error indicators
// - ✅ Green: Success indicators
// - 🟡 Yellow: Commit hashes and important values
// - 🔷 Blue: Line numbers and supplementary info
// - 📋 Magenta: Summary information
// - 🔍 Cyan: Analysis phase
// - 🔧 Cyan: Processing phase

type ChangedLine struct {
	LineNumber int
	Content    string
}

type CommitInfo struct {
	Hash    string
	Subject string
	Lines   []int
}

// The tool will exit with an error if:
// - No filename is provided
// - The specified file doesn't exist
// - No changes are found in the file
// - Git commands fail
// - No commits can be identified for the changed lines

func main() {
	if len(os.Args) < 2 {
		fmt.Printf("%sUsage: %s <filename>%s\n", RED, os.Args[0], RESET)
		os.Exit(1)
	}

	filename := os.Args[1]

	if _, failure := os.Stat(filename); os.IsNotExist(failure) {
		fmt.Printf("%sError: %s does not exist%s\n", RED, filename, RESET)
		os.Exit(1)
	}

	fmt.Printf("%s🔍 Analyzing changes...%s\n", CYAN, RESET)

	// Check if there are changes
	if !hasChanges(filename) {
		fmt.Printf("%sNo changes found in %s%s\n", YELLOW, filename, RESET)
		os.Exit(0)
	}

	// Get changed lines from diff
	changedLines, failure := getChangedLines(filename)
	if failure != nil {
		fmt.Printf("%sError getting changed lines: %v%s\n", RED, failure, RESET)
		os.Exit(1)
	}

	if len(changedLines) == 0 {
		fmt.Printf("%sNo changed lines found%s\n", YELLOW, RESET)
		os.Exit(0)
	}

	fmt.Printf("%sChanged lines: %s%s\n", BLUE, formatLines(changedLines), RESET)

	// Get commit info for each line
	commits, failure := getCommitsForLines(filename, changedLines)
	if failure != nil {
		fmt.Printf("%sError getting commit info: %v%s\n", RED, failure, RESET)
		os.Exit(1)
	}

	if len(commits) == 0 {
		fmt.Printf("%sNo commits found for changed lines%s\n", YELLOW, RESET)
		os.Exit(0)
	}

	fmt.Printf("\n%s📋 Found changes affecting %d commit(s):%s\n", MAGENTA, len(commits), RESET)
	for _, commit := range commits {
		fmt.Printf("  %s%s%s: %s %s(lines %s)%s\n",
			YELLOW, commit.Hash[:8], RESET,
			commit.Subject,
			BLUE, formatLines(commit.Lines), RESET)
	}

	// Process each commit
	for i, commit := range commits {
		fmt.Printf("\n%s🔧 Creating fixup %d/%d for %s%s\n",
			CYAN, i+1, len(commits), commit.Hash[:8], RESET)
		fmt.Printf("  %sStaging lines: %s%s\n",
			BLUE, formatLines(commit.Lines), RESET)

		// Stage the specific lines for this commit using git add -p with automation
		if failure := stageLines(filename, commit.Lines); failure != nil {
			fmt.Printf("  %s✗ Failed to stage lines: %v%s\n", RED, failure, RESET)
			os.Exit(1)
		}

		// Create fixup commit
		if failure := createFixupCommit(commit.Hash); failure != nil {
			fmt.Printf("  %s✗ Failed to create fixup commit: %v%s\n", RED, failure, RESET)
			os.Exit(1)
		}

		fmt.Printf("  %s✓ Created fixup commit%s\n", GREEN, RESET)
	}

	fmt.Printf("\n%s🎉 All fixup commits created!%s\n", GREEN, RESET)

	// Show rebase command
	if len(commits) > 0 {
		parentCommit, failure := getParentCommit(commits[0].Hash)
		if failure == nil && parentCommit != "" {
			fmt.Printf("\n%sTo apply them:%s\n", CYAN, RESET)
			fmt.Printf("%sgit rebase -i --autosquash %s%s\n", YELLOW, parentCommit, RESET)
		}
	}
}

func hasChanges(filename string) bool {
	command := exec.Command("git", "diff", "--name-only", filename)
	output, failure := command.Output()
	return failure == nil && strings.TrimSpace(string(output)) != ""
}

func getChangedLines(filename string) ([]int, error) {
	command := exec.Command("git", "diff", filename)
	output, failure := command.Output()
	if failure != nil {
		return nil, failure
	}

	var changedLines []int
	scanner := bufio.NewScanner(strings.NewReader(string(output)))

	hunkRegex := regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
	var currentLine int

	for scanner.Scan() {
		line := scanner.Text()

		if matches := hunkRegex.FindStringSubmatch(line); matches != nil {
			currentLine, _ = strconv.Atoi(matches[1])
		} else if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			changedLines = append(changedLines, currentLine)
			currentLine++
		} else if strings.HasPrefix(line, " ") {
			currentLine++
		}
	}

	return changedLines, nil
}

func getCommitsForLines(filename string, lines []int) ([]CommitInfo, error) {
	lineToCommit := make(map[int]string)
	commitToSubject := make(map[string]string)

	// Get commit hash for each line using git blame
	for _, lineNum := range lines {
		command := exec.Command("git", "blame", "-L", fmt.Sprintf("%d,%d", lineNum, lineNum), "HEAD", "--", filename)
		output, failure := command.Output()
		if failure != nil {
			continue
		}

		line := strings.TrimSpace(string(output))
		if line == "" {
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		commitHash := parts[0]
		if strings.HasPrefix(commitHash, "00000000") || strings.HasPrefix(commitHash, "^") {
			continue
		}

		lineToCommit[lineNum] = commitHash

		// Get commit subject if we haven't already
		if _, exists := commitToSubject[commitHash]; !exists {
			command := exec.Command("git", "log", "--format=%s", "-n", "1", commitHash)
			output, failure := command.Output()
			if failure == nil {
				commitToSubject[commitHash] = strings.TrimSpace(string(output))
			}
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
			Hash:    commitHash,
			Subject: commitToSubject[commitHash],
			Lines:   commitToLines[commitHash],
		})
	}

	return commits, nil
}

func stageLines(filename string, targetLines []int) error {
	// Reset staging area first
	command := exec.Command("git", "reset", "HEAD", filename)
	command.Run()

	// Get the diff hunks and determine which ones contain our target lines
	hunks, failure := getHunksForLines(filename, targetLines)
	if failure != nil {
		return fmt.Errorf("failed to analyze hunks: %v", failure)
	}

	// Use git add -p with automated responses for each hunk
	responses := generatePatchResponses(hunks, targetLines)

	if len(responses) == 0 {
		return fmt.Errorf("no hunks found for target lines")
	}

	// Stage using git add -p with automated responses
	command = exec.Command("git", "add", "-p", filename)
	command.Stdin = strings.NewReader(strings.Join(responses, "\n") + "\n")

	// Suppress stdout since we don't want to see the interactive prompts
	command.Stdout = nil
	command.Stderr = nil

	return command.Run()
}

type HunkInfo struct {
	StartLine          int
	EndLine            int
	ContainsTargetLine bool
}

func getHunksForLines(filename string, targetLines []int) ([]HunkInfo, error) {
	command := exec.Command("git", "diff", filename)
	output, failure := command.Output()
	if failure != nil {
		return nil, failure
	}

	targetSet := make(map[int]bool)
	for _, line := range targetLines {
		targetSet[line] = true
	}

	var hunks []HunkInfo
	var currentHunk *HunkInfo
	var currentLine int

	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	hunkRegex := regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

	for scanner.Scan() {
		line := scanner.Text()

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

	return hunks, nil
}

func generatePatchResponses(hunks []HunkInfo, targetLines []int) []string {
	var responses []string

	for _, hunk := range hunks {
		if hunk.ContainsTargetLine {
			responses = append(responses, "y") // Stage this hunk
		} else {
			responses = append(responses, "n") // Skip this hunk
		}
	}

	responses = append(responses, "q") // Quit when done
	return responses
}

func createFixupCommit(commitHash string) error {
	command := exec.Command("git", "commit", "--fixup="+commitHash)
	return command.Run()
}

func getParentCommit(commitHash string) (string, error) {
	command := exec.Command("git", "rev-parse", commitHash+"^")
	output, failure := command.Output()
	if failure != nil {
		return "", failure
	}
	return strings.TrimSpace(string(output)), nil
}

func formatLines(lines []int) string {
	if len(lines) == 0 {
		return ""
	}

	strLines := make([]string, len(lines))
	for i, line := range lines {
		strLines[i] = strconv.Itoa(line)
	}
	return strings.Join(strLines, ", ")
}
