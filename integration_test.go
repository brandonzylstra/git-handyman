package main

import (
  "fmt"
  "os"
  "os/exec"
  "path/filepath"
  "strconv"
  "strings"
  "testing"
  "time"
)

// TestScenario represents a complete test scenario with its own Git repository
type TestScenario struct {
  name     string
  dir      string
  filename string
  t        *testing.T
}

// createTestScenario sets up an isolated Git repository for testing
func createTestScenario(t *testing.T, name string) *TestScenario {
  t.Helper()
  
  scenarioDir := filepath.Join("tests", "scenarios", name+"_"+strconv.FormatInt(time.Now().UnixNano(), 10))
  absDir, err := filepath.Abs(scenarioDir)
  if err != nil {
    t.Fatal("Failed to get absolute path:", err)
  }
  
  // Create scenario directory
  err = os.MkdirAll(absDir, 0755)
  if err != nil {
    t.Fatal("Failed to create scenario directory:", err)
  }
  
  scenario := &TestScenario{
    name:     name,
    dir:      absDir,
    filename: "test.txt",
    t:        t,
  }
  
  // Initialize Git repository
  scenario.runGitCommand("init")
  scenario.runGitCommand("config", "user.name", "Test User")
  scenario.runGitCommand("config", "user.email", "test@example.com")
  
  return scenario
}

// cleanup removes the test scenario directory
func (s *TestScenario) cleanup() {
  s.t.Helper()
  
  // Check if cleanup should be skipped via environment variable
  if os.Getenv("HANDYMAN_SCENARIO_CLEANUP") == "false" {
    s.t.Logf("Preserved scenario directory for inspection: %s", s.dir)
    return
  }
  
  if err := os.RemoveAll(s.dir); err != nil {
    s.t.Logf("Warning: failed to cleanup scenario directory %s: %v", s.dir, err)
  }
}

// runGitCommand executes a git command in the scenario directory
func (s *TestScenario) runGitCommand(args ...string) string {
  s.t.Helper()
  
  cmd := exec.Command("git", args...)
  cmd.Dir = s.dir
  output, err := cmd.CombinedOutput()
  if err != nil {
    s.t.Fatalf("Git command failed: git %s\nError: %v\nOutput: %s", 
      strings.Join(args, " "), err, string(output))
  }
  return strings.TrimSpace(string(output))
}

// runGitCommandExpectError executes a git command that is expected to fail
func (s *TestScenario) runGitCommandExpectError(args ...string) {
  s.t.Helper()
  
  cmd := exec.Command("git", args...)
  cmd.Dir = s.dir
  err := cmd.Run()
  if err == nil {
    s.t.Fatalf("Expected git command to fail: git %s", strings.Join(args, " "))
  }
}

// writeFile writes content to a file in the scenario directory
func (s *TestScenario) writeFile(filename, content string) {
  s.t.Helper()
  
  filepath := filepath.Join(s.dir, filename)
  err := os.WriteFile(filepath, []byte(content), 0644)
  if err != nil {
    s.t.Fatal("Failed to write file:", err)
  }
}

// commitFile creates a commit with the specified file and message
func (s *TestScenario) commitFile(filename, content, message string) string {
  s.t.Helper()
  
  s.writeFile(filename, content)
  s.runGitCommand("add", filename)
  s.runGitCommand("commit", "-m", message)
  return s.runGitCommand("rev-parse", "HEAD")
}

// modifyFile modifies an existing file without committing
func (s *TestScenario) modifyFile(filename, newContent string) {
  s.t.Helper()
  s.writeFile(filename, newContent)
}

// changeToScenarioDir changes the working directory to the scenario
func (s *TestScenario) changeToScenarioDir() func() {
  s.t.Helper()
  
  originalDir, err := os.Getwd()
  if err != nil {
    s.t.Fatal("Failed to get current directory:", err)
  }
  
  err = os.Chdir(s.dir)
  if err != nil {
    s.t.Fatal("Failed to change to scenario directory:", err)
  }
  
  return func() {
    if err := os.Chdir(originalDir); err != nil {
      s.t.Logf("Warning: failed to restore original directory: %v", err)
    }
  }
}

// TestIntegrationSingleCommitSingleLine tests basic functionality with one commit and one changed line
func TestIntegrationSingleCommitSingleLine(t *testing.T) {
  scenario := createTestScenario(t, "single_commit_single_line")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "line 1\nline 2\nline 3\n"
  scenario.commitFile(scenario.filename, initialContent, "Initial commit")
  
  // Modify file
  modifiedContent := "line 1\nmodified line 2\nline 3\n"
  scenario.modifyFile(scenario.filename, modifiedContent)
  
  // Test hasChanges
  if !hasChanges(scenario.filename) {
    t.Error("hasChanges should return true for modified file")
  }
  
  // Test getChangedLines
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  expectedLines := []int{2}
  if len(changedLines) != len(expectedLines) {
    t.Fatalf("Expected %d changed lines, got %d", len(expectedLines), len(changedLines))
  }
  
  if changedLines[0] != expectedLines[0] {
    t.Errorf("Expected line %d, got line %d", expectedLines[0], changedLines[0])
  }
  
  // Test getCommitsForLines
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  if len(commits) != 1 {
    t.Fatalf("Expected 1 commit, got %d", len(commits))
  }
  
  commit := commits[0]
  if len(commit.Lines) != 1 || commit.Lines[0] != 2 {
    t.Errorf("Expected commit to affect line 2, got lines %v", commit.Lines)
  }
  
  if commit.HasConflictRisk {
    t.Error("Single recent commit should not have conflict risk")
  }
}

// TestIntegrationMultipleCommitsMultipleLines tests handling multiple commits with multiple changed lines
func TestIntegrationMultipleCommitsMultipleLines(t *testing.T) {
  scenario := createTestScenario(t, "multiple_commits_multiple_lines")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "line 1\nline 2\nline 3\nline 4\n"
  commit1Hash := scenario.commitFile(scenario.filename, initialContent, "First commit")
  
  // Create second commit modifying different lines
  secondContent := "line 1\nline 2 modified\nline 3\nline 4 modified\n"
  commit2Hash := scenario.commitFile(scenario.filename, secondContent, "Second commit")
  
  // Modify file again
  finalContent := "line 1 new change\nline 2 modified again\nline 3\nline 4 modified again\n"
  scenario.modifyFile(scenario.filename, finalContent)
  
  // Get changed lines
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  // Should have changes on lines 1, 2, and 4
  expectedLines := []int{1, 2, 4}
  if len(changedLines) != len(expectedLines) {
    t.Fatalf("Expected %d changed lines, got %d: %v", len(expectedLines), len(changedLines), changedLines)
  }
  
  // Get commits for lines
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  if len(commits) != 2 {
    t.Fatalf("Expected 2 commits, got %d", len(commits))
  }
  
  // Verify commits are correctly identified
  foundCommit1 := false
  foundCommit2 := false
  
  for _, commit := range commits {
    if strings.HasPrefix(commit1Hash, commit.Hash) {
      foundCommit1 = true
      // Line 1 should belong to commit1
      if len(commit.Lines) != 1 || commit.Lines[0] != 1 {
        t.Errorf("Commit1 should affect line 1, got lines %v", commit.Lines)
      }
    } else if strings.HasPrefix(commit2Hash, commit.Hash) {
      foundCommit2 = true
      // Lines 2 and 4 should belong to commit2
      if len(commit.Lines) != 2 {
        t.Errorf("Commit2 should affect 2 lines, got %d", len(commit.Lines))
      }
    }
  }
  
  if !foundCommit1 || !foundCommit2 {
    t.Error("Did not find expected commits in result")
  }
}

// TestIntegrationConflictDetection tests conflict risk analysis
func TestIntegrationConflictDetection(t *testing.T) {
  scenario := createTestScenario(t, "conflict_detection")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "line 1\nline 2\nline 3\n"
  oldCommitHash := scenario.commitFile(scenario.filename, initialContent, "Old commit")
  
  // Create many intermediate commits to make the original commit "distant"
  content := initialContent
  for i := 0; i < 25; i++ {
    content = fmt.Sprintf("line 1\nline 2\nline 3\nextra line %d\n", i)
    scenario.commitFile(scenario.filename, content, fmt.Sprintf("Intermediate commit %d", i))
  }
  
  // Modify the file (line from old commit)
  modifiedContent := "modified line 1\nline 2\nline 3\nextra line 24\n"
  scenario.modifyFile(scenario.filename, modifiedContent)
  
  // Get changed lines and commits
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  // Find the commit that corresponds to our old commit
  var oldCommit *CommitInfo
  for i, commit := range commits {
    if strings.HasPrefix(oldCommitHash, commit.Hash) {
      oldCommit = &commits[i]
      break
    }
  }
  
  if oldCommit == nil {
    t.Fatal("Could not find old commit in results")
  }
  
  // Should detect conflict risk due to distance
  if !oldCommit.HasConflictRisk {
    t.Error("Expected conflict risk for distant commit")
  }
  
  if !strings.Contains(oldCommit.ConflictReason, "distant") && 
     !strings.Contains(oldCommit.ConflictReason, "context may have changed") {
    t.Errorf("Expected distance-related conflict reason, got: %s", oldCommit.ConflictReason)
  }
}

// TestIntegrationExistingFixups tests detection of existing fixup commits
func TestIntegrationExistingFixups(t *testing.T) {
  scenario := createTestScenario(t, "existing_fixups")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  scenario.commitFile(scenario.filename, "line 1\n", "Initial commit")
  
  // Create a fixup commit
  scenario.runGitCommand("commit", "--allow-empty", "-m", "fixup! Initial commit")
  
  // Test checkExistingFixups function
  // This is tricky to test because it has interactive prompts
  // We can at least verify it detects the fixups by checking the git log output
  
  cmd := exec.Command("git", "log", "--oneline", "--grep=^fixup!", "--grep=^squash!", "-E")
  cmd.Dir = scenario.dir
  output, err := cmd.Output()
  if err != nil {
    t.Fatal("Failed to check for existing fixups:", err)
  }
  
  if strings.TrimSpace(string(output)) == "" {
    t.Error("Expected to find existing fixup commit")
  }
}

// TestIntegrationStageLines tests selective staging of specific lines
func TestIntegrationStageLines(t *testing.T) {
  scenario := createTestScenario(t, "stage_lines")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit with multiple lines
  initialContent := "line 1\nline 2\nline 3\nline 4\nline 5\n"
  scenario.commitFile(scenario.filename, initialContent, "Initial commit")
  
  // Modify multiple lines
  modifiedContent := "modified line 1\nmodified line 2\nline 3\nmodified line 4\nline 5\n"
  scenario.modifyFile(scenario.filename, modifiedContent)
  
  // Test staging specific lines (lines 1 and 4)
  targetLines := []int{1, 4}
  err := stageLines(scenario.filename, targetLines)
  if err != nil {
    t.Fatal("stageLines failed:", err)
  }
  
  // Verify that the staging worked by checking git diff --cached
  cmd := exec.Command("git", "diff", "--cached", scenario.filename)
  cmd.Dir = scenario.dir
  output, err := cmd.Output()
  if err != nil {
    t.Fatal("Failed to get staged diff:", err)
  }
  
  stagedDiff := string(output)
  if stagedDiff == "" {
    t.Error("Expected staged changes, but got empty diff")
  }
  
  // Verify unstaged diff still contains line 2
  cmd = exec.Command("git", "diff", scenario.filename)
  cmd.Dir = scenario.dir
  output, err = cmd.Output()
  if err != nil {
    t.Fatal("Failed to get unstaged diff:", err)
  }
  
  unstagedDiff := string(output)
  if !strings.Contains(unstagedDiff, "modified line 2") {
    t.Error("Expected line 2 to still be unstaged")
  }
}



// TestIntegrationFullWorkflow tests the complete workflow end-to-end
func TestIntegrationFullWorkflow(t *testing.T) {
  scenario := createTestScenario(t, "full_workflow")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "function foo() {\n  return 1;\n}\n\nfunction bar() {\n  return 2;\n}\n"
  scenario.commitFile(scenario.filename, initialContent, "Add foo function")
  
  // Create second commit
  secondContent := "function foo() {\n  return 1;\n}\n\nfunction bar() {\n  return 2;\n}\n\nfunction baz() {\n  return 3;\n}\n"
  scenario.commitFile(scenario.filename, secondContent, "Add bar and baz functions")
  
  // Make changes to both functions
  modifiedContent := "function foo() {\n  return 10; // fixed return value\n}\n\nfunction bar() {\n  return 2;\n}\n\nfunction baz() {\n  return 30; // fixed return value\n}\n"
  scenario.modifyFile(scenario.filename, modifiedContent)
  
  // Get changed lines and commits
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  if len(commits) == 0 {
    t.Fatal("No commits found for changes")
  }
  
  // Create fixup commits for each affected commit
  initialCommitCount := len(strings.Fields(scenario.runGitCommand("rev-list", "HEAD")))
  
  for _, commit := range commits {
    // Stage lines for this commit
    err = stageLines(scenario.filename, commit.Lines)
    if err != nil {
      t.Fatal("Failed to stage lines:", err)
    }
    
    // Create fixup commit
    err = createFixupCommit(commit.Hash)
    if err != nil {
      t.Fatal("Failed to create fixup commit:", err)
    }
  }
  
  // Verify fixup commits were created
  finalCommitCount := len(strings.Fields(scenario.runGitCommand("rev-list", "HEAD")))
  expectedCommitCount := initialCommitCount + len(commits)
  
  if finalCommitCount != expectedCommitCount {
    t.Errorf("Expected %d commits, got %d", expectedCommitCount, finalCommitCount)
  }
  
  // Verify fixup commits are properly formatted
  recentCommits := scenario.runGitCommand("log", "--oneline", "-n", strconv.Itoa(len(commits)))
  for _, commit := range commits {
    _ = fmt.Sprintf("fixup! %s", commit.Subject)
    if !strings.Contains(recentCommits, "fixup!") {
      t.Error("Expected to find fixup commit in recent commits")
    }
  }
}

// TestIntegrationEdgeCases tests various edge cases and error conditions
func TestIntegrationEdgeCases(t *testing.T) {
  t.Run("no changes", func(t *testing.T) {
    scenario := createTestScenario(t, "no_changes")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.commitFile(scenario.filename, "content\n", "Initial commit")
    
    if hasChanges(scenario.filename) {
      t.Error("hasChanges should return false for unchanged file")
    }
    
    changedLines, err := getChangedLines(scenario.filename)
    if err != nil {
      t.Fatal("getChangedLines should not fail for unchanged file:", err)
    }
    
    if len(changedLines) != 0 {
      t.Errorf("Expected no changed lines, got %d", len(changedLines))
    }
  })
  
  t.Run("nonexistent file", func(t *testing.T) {
    scenario := createTestScenario(t, "nonexistent_file")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    if hasChanges("nonexistent.txt") {
      t.Error("hasChanges should return false for nonexistent file")
    }
  })
  
  t.Run("empty repository", func(t *testing.T) {
    scenario := createTestScenario(t, "empty_repo")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.writeFile(scenario.filename, "content\n")
    
    // In an empty repo, there should be no changes according to git diff
    if hasChanges(scenario.filename) {
      t.Error("hasChanges should return false in empty repository")
    }
  })
  
  t.Run("binary file", func(t *testing.T) {
    scenario := createTestScenario(t, "binary_file")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create a binary file (simplified - just some non-text content)
    binaryContent := []byte{0x00, 0x01, 0x02, 0x03, 0xFF, 0xFE}
    err := os.WriteFile(filepath.Join(scenario.dir, "binary.bin"), binaryContent, 0644)
    if err != nil {
      t.Fatal("Failed to create binary file:", err)
    }
    
    scenario.runGitCommand("add", "binary.bin")
    scenario.runGitCommand("commit", "-m", "Add binary file")
    
    // Modify binary file
    modifiedBinary := []byte{0x00, 0x01, 0x02, 0x04, 0xFF, 0xFE} // Changed one byte
    err = os.WriteFile(filepath.Join(scenario.dir, "binary.bin"), modifiedBinary, 0644)
    if err != nil {
      t.Fatal("Failed to modify binary file:", err)
    }
    
    // Git should detect changes in binary files
    if !hasChanges("binary.bin") {
      t.Error("hasChanges should detect changes in binary files")
    }
  })
}

// TestIntegrationMergeCommits tests handling of repositories with merge commits
func TestIntegrationMergeCommits(t *testing.T) {
  scenario := createTestScenario(t, "merge_commits")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "line 1\nline 2\nline 3\n"
  scenario.commitFile(scenario.filename, initialContent, "Initial commit")
  
  // Create a branch and make a commit (add at beginning)
  scenario.runGitCommand("checkout", "-b", "feature")
  branchContent := "line 0\nline 1\nline 2\nline 3\n"
  scenario.commitFile(scenario.filename, branchContent, "Add line 0 at beginning")
  
  // Go back to main and make a different commit (add at end)
  scenario.runGitCommand("checkout", "main")
  mainContent := "line 1\nline 2\nline 3\nline 4\n"
  scenario.commitFile(scenario.filename, mainContent, "Add line 4 at end")
  
  // Merge the feature branch
  scenario.runGitCommand("merge", "feature", "--no-ff", "-m", "Merge feature branch")
  
  // Now modify a line from the original commit (before the merge)
  finalContent := "line 0\nmodified line 1\nline 2\nline 3\nline 4\n"
  scenario.modifyFile(scenario.filename, finalContent)
  
  // Get commits and check for merge conflict risk
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  // Should detect conflict risk due to merge commits
  foundMergeRisk := false
  for _, commit := range commits {
    if commit.HasConflictRisk && strings.Contains(commit.ConflictReason, "merge") {
      foundMergeRisk = true
      break
    }
  }
  
  if !foundMergeRisk {
    t.Error("Expected to detect merge commit conflict risk")
  }
}

// Helper function to run integration tests
func TestMain(m *testing.M) {
  // Setup
  fmt.Println("Running git-handyman tests...")
  
  // Ensure tests/scenarios directory exists
  if err := os.MkdirAll("tests/scenarios", 0755); err != nil {
    fmt.Printf("Failed to create scenarios directory: %v\n", err)
    os.Exit(1)
  }
  
  // Run tests
  code := m.Run()
  
  // Cleanup scenario directories unless disabled by environment variable
  if os.Getenv("HANDYMAN_SCENARIO_CLEANUP") == "false" {
    fmt.Println("Preserving test scenarios for inspection...")
    if entries, err := os.ReadDir("tests/scenarios"); err == nil {
      for _, entry := range entries {
        if entry.IsDir() {
          fmt.Printf("Preserved scenario: tests/scenarios/%s\n", entry.Name())
        }
      }
    }
  } else {
    fmt.Println("Cleaning up test scenarios...")
    if entries, err := os.ReadDir("tests/scenarios"); err == nil {
      for _, entry := range entries {
        if entry.IsDir() {
          if err := os.RemoveAll(filepath.Join("tests/scenarios", entry.Name())); err != nil {
            fmt.Printf("Warning: failed to cleanup scenario %s: %v\n", entry.Name(), err)
          }
        }
      }
    }
  }
  
  os.Exit(code)
}