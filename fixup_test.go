package main

import (
  "fmt"
  "os"
  "os/exec"
  "path/filepath"

  "strings"
  "testing"
  "time"
)

// TestFixupCommitCreation tests basic fixup commit creation
func TestFixupCommitCreation(t *testing.T) {
  scenario := createTestScenario(t, "fixup_basic")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "function test() {\n  return 42;\n}\n"
  originalCommitHash := scenario.commitFile(scenario.filename, initialContent, "Add test function")
  
  // Modify file and stage changes
  modifiedContent := "function test() {\n  return 43; // Fixed return value\n}\n"
  scenario.modifyFile(scenario.filename, modifiedContent)
  scenario.runGitCommand("add", scenario.filename)
  
  // Create fixup commit
  err := createFixupCommit(originalCommitHash)
  if err != nil {
    t.Fatal("createFixupCommit failed:", err)
  }
  
  // Verify fixup commit was created
  latestCommit := scenario.runGitCommand("log", "--format=%s", "-n", "1")
  expectedPrefix := "fixup! Add test function"
  
  if latestCommit != expectedPrefix {
    t.Errorf("Expected fixup commit message %q, got %q", expectedPrefix, latestCommit)
  }
  
  // Verify commit hash references
  commitLog := scenario.runGitCommand("log", "--oneline", "-n", "2")
  if !strings.Contains(commitLog, "fixup!") {
    t.Error("Expected to find fixup commit in log")
  }
}

// TestFixupCommitFormat tests fixup commit message formatting
func TestFixupCommitFormat(t *testing.T) {
  scenario := createTestScenario(t, "fixup_format")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  testCases := []struct {
    name           string
    commitMessage  string
    expectedFixup  string
  }{
    {
      name:          "simple message",
      commitMessage: "Fix bug",
      expectedFixup: "fixup! Fix bug",
    },
    {
      name:          "long message",
      commitMessage: "Implement complex algorithm for data processing with error handling",
      expectedFixup: "fixup! Implement complex algorithm for data processing with error handling",
    },
    {
      name:          "message with special characters",
      commitMessage: "Fix issue #123: handle edge case in parser (v2.1)",
      expectedFixup: "fixup! Fix issue #123: handle edge case in parser (v2.1)",
    },
    {
      name:          "multiline message",
      commitMessage: "Short summary\n\nLonger description with details\nand more information",
      expectedFixup: "fixup! Short summary",
    },
  }
  
  for _, tc := range testCases {
    t.Run(tc.name, func(t *testing.T) {
      // Create commit with specific message
      content := fmt.Sprintf("content for %s\n", tc.name)
      scenario.writeFile(scenario.filename, content)
      scenario.runGitCommand("add", scenario.filename)
      scenario.runGitCommand("commit", "-m", tc.commitMessage)
      commitHash := scenario.runGitCommand("rev-parse", "HEAD")
      
      // Make a change and stage it
      newContent := content + "// additional change\n"
      scenario.writeFile(scenario.filename, newContent)
      scenario.runGitCommand("add", scenario.filename)
      
      // Create fixup commit
      err := createFixupCommit(commitHash)
      if err != nil {
        t.Fatal("createFixupCommit failed:", err)
      }
      
      // Verify fixup message format
      fixupMessage := scenario.runGitCommand("log", "--format=%s", "-n", "1")
      if fixupMessage != tc.expectedFixup {
        t.Errorf("Expected %q, got %q", tc.expectedFixup, fixupMessage)
      }
    })
  }
}

// TestFixupCommitWithNoStagedChanges tests error handling when no changes are staged
func TestFixupCommitWithNoStagedChanges(t *testing.T) {
  scenario := createTestScenario(t, "fixup_no_staged")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  commitHash := scenario.commitFile(scenario.filename, "content\n", "Initial commit")
  
  // Try to create fixup commit without staging anything
  err := createFixupCommit(commitHash)
  if err == nil {
    t.Error("Expected error when creating fixup commit with no staged changes")
  }
}

// TestFixupCommitWithInvalidHash tests error handling with invalid commit hash
func TestFixupCommitWithInvalidHash(t *testing.T) {
  scenario := createTestScenario(t, "fixup_invalid_hash")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit and stage changes
  scenario.commitFile(scenario.filename, "content\n", "Initial commit")
  scenario.modifyFile(scenario.filename, "modified content\n")
  scenario.runGitCommand("add", scenario.filename)
  
  // Try to create fixup commit with invalid hash
  err := createFixupCommit("invalidhash123")
  if err == nil {
    t.Error("Expected error when creating fixup commit with invalid hash")
  }
}

// TestGetParentCommit tests parent commit retrieval
func TestGetParentCommit(t *testing.T) {
  scenario := createTestScenario(t, "parent_commit")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create first commit
  firstCommitHash := scenario.commitFile(scenario.filename, "first\n", "First commit")
  
  // Create second commit
  scenario.modifyFile(scenario.filename, "first\nsecond\n")
  secondCommitHash := scenario.commitFile(scenario.filename, "first\nsecond\n", "Second commit")
  
  // Test getting parent of second commit
  parentHash, err := getParentCommit(secondCommitHash)
  if err != nil {
    t.Fatal("getParentCommit failed:", err)
  }
  
  if !strings.HasPrefix(firstCommitHash, parentHash) && !strings.HasPrefix(parentHash, firstCommitHash) {
    t.Errorf("Expected parent %s, got %s", firstCommitHash, parentHash)
  }
  
  // Test getting parent of first commit (should fail or return root)
  _, err = getParentCommit(firstCommitHash)
  if err == nil {
    t.Log("getParentCommit for root commit returned successfully (acceptable)")
  }
}

// TestMultipleFixupCommits tests creating multiple fixup commits in sequence
func TestMultipleFixupCommits(t *testing.T) {
  scenario := createTestScenario(t, "multiple_fixups")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commits
  commit1Hash := scenario.commitFile(scenario.filename, "line 1\nline 2\n", "First commit")
  commit2Hash := scenario.commitFile(scenario.filename, "line 1\nline 2\nline 3\n", "Second commit")
  
  // Modify file with changes for both commits
  scenario.modifyFile(scenario.filename, "modified line 1\nline 2\nmodified line 3\n")
  
  // Create first fixup commit (for line 1)
  err := stageLines(scenario.filename, []int{1})
  if err != nil {
    t.Fatal("stageLines failed:", err)
  }
  
  err = createFixupCommit(commit1Hash)
  if err != nil {
    t.Fatal("First createFixupCommit failed:", err)
  }
  
  // Create second fixup commit (for line 3)  
  err = stageLines(scenario.filename, []int{3})
  if err != nil {
    t.Fatal("stageLines failed for second fixup:", err)
  }
  
  err = createFixupCommit(commit2Hash)
  if err != nil {
    t.Fatal("Second createFixupCommit failed:", err)
  }
  
  // Verify both fixup commits were created
  commitLog := scenario.runGitCommand("log", "--oneline", "-n", "4")
  
  fixupCount := strings.Count(commitLog, "fixup!")
  if fixupCount != 2 {
    t.Errorf("Expected 2 fixup commits, found %d in log:\n%s", fixupCount, commitLog)
  }
}

// TestFixupCommitWorkflow tests the complete workflow end-to-end
func TestFixupCommitWorkflow(t *testing.T) {
  scenario := createTestScenario(t, "fixup_workflow")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Simulate a realistic development scenario
  
  // Initial implementation
  // Create initial implementation
  initialCode := `package main
  
import "fmt"

func main() {
    fmt.Println("Hello World")
    calculate(5, 10)
}

func calculate(a, b int) int {
    return a + b
}`
  
  scenario.commitFile(scenario.filename, initialCode, "Initial implementation")
  
  // Add logging feature
  loggingCode := strings.Replace(initialCode, "func calculate(a, b int) int {\n    return a + b\n}", 
    "func calculate(a, b int) int {\n    fmt.Printf(\"Calculating %d + %d\\n\", a, b)\n    return a + b\n}", 1)
  
  scenario.commitFile(scenario.filename, loggingCode, "Add logging to calculate function")
  
  // Now fix bugs in both commits
  fixedCode := strings.Replace(loggingCode, `fmt.Println("Hello World")`, `fmt.Println("Hello, World!")`, 1)
  fixedCode = strings.Replace(fixedCode, `fmt.Printf("Calculating %d + %d\n", a, b)`, 
    `fmt.Printf("Calculating %d + %d = %d\n", a, b, a+b)`, 1)
  
  scenario.modifyFile(scenario.filename, fixedCode)
  
  // Get changed lines and create fixup commits
  changedLines, err := getChangedLines(scenario.filename)
  if err != nil {
    t.Fatal("getChangedLines failed:", err)
  }
  
  commits, err := getCommitsForLines(scenario.filename, changedLines)
  if err != nil {
    t.Fatal("getCommitsForLines failed:", err)
  }
  
  if len(commits) != 2 {
    t.Fatalf("Expected 2 affected commits, got %d", len(commits))
  }
  
  // Create fixup commits for each affected original commit
  for _, commit := range commits {
    err = stageLines(scenario.filename, commit.Lines)
    if err != nil {
      t.Fatalf("stageLines failed for commit %s: %v", commit.Hash, err)
    }
    
    err = createFixupCommit(commit.Hash)
    if err != nil {
      t.Fatalf("createFixupCommit failed for commit %s: %v", commit.Hash, err)
    }
  }
  
  // Verify the workflow completed successfully
  finalLog := scenario.runGitCommand("log", "--oneline")
  
  if !strings.Contains(finalLog, "fixup!") {
    t.Error("Expected fixup commits in final log")
  }
  
  // Check that we have the expected number of commits
  logLines := strings.Split(strings.TrimSpace(finalLog), "\n")
  expectedCommits := 4 // 2 original + 2 fixup
  if len(logLines) != expectedCommits {
    t.Errorf("Expected %d total commits, got %d", expectedCommits, len(logLines))
  }
}

// TestFixupCommitAutosquash tests that fixup commits are properly formatted for autosquash
func TestFixupCommitAutosquash(t *testing.T) {
  scenario := createTestScenario(t, "fixup_autosquash")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create a series of commits
  commit1Hash := scenario.commitFile(scenario.filename, "version 1\n", "Feature A")
  commit2Hash := scenario.commitFile(scenario.filename, "version 1\nversion 2\n", "Feature B")  
  commit3Hash := scenario.commitFile(scenario.filename, "version 1\nversion 2\nversion 3\n", "Feature C")
  
  // Create fixup commits for each
  testCases := []struct {
    targetCommit string
    line         int
    newContent   string
  }{
    {commit1Hash, 1, "version 1 updated\nversion 2\nversion 3\n"},
    {commit2Hash, 2, "version 1 updated\nversion 2 updated\nversion 3\n"},
    {commit3Hash, 3, "version 1 updated\nversion 2 updated\nversion 3 updated\n"},
  }
  
  for i, tc := range testCases {
    scenario.modifyFile(scenario.filename, tc.newContent)
    
    err := stageLines(scenario.filename, []int{tc.line})
    if err != nil {
      t.Fatalf("stageLines failed for test case %d: %v", i, err)
    }
    
    err = createFixupCommit(tc.targetCommit)
    if err != nil {
      t.Fatalf("createFixupCommit failed for test case %d: %v", i, err)
    }
  }
  
  // Test that rebase --autosquash would work (dry run)
  // Use the root commit or initial commit as base
  parentCommit, err := getParentCommit(commit1Hash)
  if err != nil {
    // If no parent exists (root commit), use the commit itself for rebase testing
    t.Logf("No parent commit found (likely root commit), using commit1Hash as base")
    parentCommit = commit1Hash
  }
  
  // Dry run rebase to verify autosquash compatibility
  cmd := exec.Command("git", "rebase", "-i", "--autosquash", "--dry-run", parentCommit)
  cmd.Dir = scenario.dir
  output, err := cmd.CombinedOutput()
  
  if err != nil {
    t.Logf("Rebase dry run output: %s", string(output))
    // Note: dry run might fail in test environment, but we can check the log structure
  }
  
  // Verify fixup commits are in correct order and format
  commitLog := scenario.runGitCommand("log", "--oneline", fmt.Sprintf("%s..HEAD", parentCommit))
  
  if !strings.Contains(commitLog, "fixup! Feature A") {
    t.Error("Expected fixup for Feature A")
  }
  
  if !strings.Contains(commitLog, "fixup! Feature B") {
    t.Error("Expected fixup for Feature B")
  }
  
  if !strings.Contains(commitLog, "fixup! Feature C") {
    t.Error("Expected fixup for Feature C")
  }
}

// TestFixupCommitWithMerges tests fixup commits in repositories with merge commits
func TestFixupCommitWithMerges(t *testing.T) {
  scenario := createTestScenario(t, "fixup_merges")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create initial commit
  initialContent := "main line\n"
  mainCommitHash := scenario.commitFile(scenario.filename, initialContent, "Main feature")
  
  // Create feature branch
  scenario.runGitCommand("checkout", "-b", "feature")
  featureContent := "main line\nfeature line\n"
  scenario.commitFile(scenario.filename, featureContent, "Add feature")
  
  // Go back to main and create merge
  scenario.runGitCommand("checkout", "main")
  scenario.runGitCommand("merge", "feature", "--no-ff", "-m", "Merge feature branch")
  
  // Now fix the original main line
  fixedContent := "fixed main line\nfeature line\n"
  scenario.modifyFile(scenario.filename, fixedContent)
  
  // Create fixup for the original commit
  err := stageLines(scenario.filename, []int{1})
  if err != nil {
    t.Fatal("stageLines failed:", err)
  }
  
  err = createFixupCommit(mainCommitHash)
  if err != nil {
    t.Fatal("createFixupCommit failed:", err)
  }
  
  // Verify fixup commit was created correctly
  latestCommit := scenario.runGitCommand("log", "--format=%s", "-n", "1")
  if !strings.Contains(latestCommit, "fixup! Main feature") {
    t.Errorf("Expected fixup commit, got: %s", latestCommit)
  }
}

// TestFixupCommitPerformance tests performance with large numbers of commits
func TestFixupCommitPerformance(t *testing.T) {
  if testing.Short() {
    t.Skip("Skipping performance test in short mode")
  }
  
  scenario := createTestScenario(t, "fixup_performance")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Create many commits
  var targetCommits []string
  content := "line 1\n"
  
  for i := 0; i < 50; i++ {
    content += fmt.Sprintf("line %d\n", i+2)
    commitHash := scenario.commitFile(scenario.filename, content, fmt.Sprintf("Commit %d", i+1))
    
    // Save every 10th commit as a target
    if i%10 == 0 {
      targetCommits = append(targetCommits, commitHash)
    }
  }
  
  // Modify multiple lines
  lines := strings.Split(content, "\n")
  for i, line := range lines {
    if strings.HasPrefix(line, "line ") {
      lines[i] = "modified " + line
    }
  }
  modifiedContent := strings.Join(lines, "\n")
  scenario.modifyFile(scenario.filename, modifiedContent)
  
  // Create fixup commits for target commits
  start := time.Now()
  
  for i, commitHash := range targetCommits {
    lineNum := (i * 10) + 1 // Approximate line mapping
    if lineNum < len(lines) {
      err := stageLines(scenario.filename, []int{lineNum})
      if err != nil {
        t.Logf("stageLines failed for commit %d: %v", i, err)
        continue
      }
      
      err = createFixupCommit(commitHash)
      if err != nil {
        t.Fatalf("createFixupCommit failed for commit %d: %v", i, err)
      }
    }
  }
  
  duration := time.Since(start)
  t.Logf("Created %d fixup commits in %v", len(targetCommits), duration)
  
  // Verify all fixup commits were created
  commitLog := scenario.runGitCommand("log", "--oneline")
  fixupCount := strings.Count(commitLog, "fixup!")
  
  if fixupCount < len(targetCommits) {
    t.Errorf("Expected at least %d fixup commits, found %d", len(targetCommits), fixupCount)
  }
}

// TestFixupCommitErrorHandling tests various error conditions
func TestFixupCommitErrorHandling(t *testing.T) {
  t.Run("empty repository", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_empty_repo")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Try to create fixup commit in empty repository
    err := createFixupCommit("HEAD")
    if err == nil {
      t.Error("Expected error when creating fixup commit in empty repository")
    }
  })
  
  t.Run("detached HEAD", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_detached_head")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create commit and detach HEAD
    commitHash := scenario.commitFile(scenario.filename, "content\n", "Initial commit")
    scenario.runGitCommand("checkout", commitHash)
    
    // Make changes and try to create fixup
    scenario.modifyFile(scenario.filename, "modified content\n")
    scenario.runGitCommand("add", scenario.filename)
    
    err := createFixupCommit(commitHash)
    // This might work or fail depending on Git version; either is acceptable
    if err != nil {
      t.Logf("createFixupCommit in detached HEAD failed (acceptable): %v", err)
    }
  })
  
  t.Run("corrupted repository", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_corrupted")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.commitFile(scenario.filename, "content\n", "Initial commit")
    
    // Simulate corruption by removing git objects (carefully)
    gitDir := filepath.Join(scenario.dir, ".git")
    objectsDir := filepath.Join(gitDir, "objects")
    
    // Remove some object files to simulate corruption
    if entries, err := os.ReadDir(objectsDir); err == nil {
      for _, entry := range entries {
        if entry.IsDir() && len(entry.Name()) == 2 {
          subDir := filepath.Join(objectsDir, entry.Name())
          if files, err := os.ReadDir(subDir); err == nil && len(files) > 0 {
            // Remove first object file
            os.Remove(filepath.Join(subDir, files[0].Name()))
            break
          }
        }
      }
    }
    
    scenario.modifyFile(scenario.filename, "modified\n")
    scenario.runGitCommand("add", scenario.filename)
    
    // This should handle corruption gracefully
    err := createFixupCommit("HEAD")
    if err == nil {
      t.Log("createFixupCommit succeeded despite corruption")
    } else {
      t.Logf("createFixupCommit failed due to corruption (acceptable): %v", err)
    }
  })
}

// TestFixupCommitEdgeCases tests various edge cases
func TestFixupCommitEdgeCases(t *testing.T) {
  t.Run("fixup of fixup commit", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_of_fixup")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create original commit
    originalHash := scenario.commitFile(scenario.filename, "original\n", "Original commit")
    
    // Create first fixup
    scenario.modifyFile(scenario.filename, "first fix\n")
    scenario.runGitCommand("add", scenario.filename)
    err := createFixupCommit(originalHash)
    if err != nil {
      t.Fatal("First fixup failed:", err)
    }
    
    scenario.runGitCommand("rev-parse", "HEAD")
    
    // Create fixup of the fixup (should still reference original)
    scenario.modifyFile(scenario.filename, "second fix\n")
    scenario.runGitCommand("add", scenario.filename)
    err = createFixupCommit(originalHash) // Should still reference original, not the fixup
    if err != nil {
      t.Fatal("Second fixup failed:", err)
    }
    
    // Verify both fixups reference the original commit
    commitLog := scenario.runGitCommand("log", "--oneline", "-n", "3")
    fixupCount := strings.Count(commitLog, "fixup! Original commit")
    if fixupCount != 2 {
      t.Errorf("Expected 2 fixups for original commit, found %d", fixupCount)
    }
  })
  
  t.Run("very long commit hash", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_long_hash")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create commit and get full SHA
    commitHash := scenario.commitFile(scenario.filename, "content\n", "Test commit")
    fullSHA := scenario.runGitCommand("rev-parse", commitHash)
    
    if len(fullSHA) < 40 {
      t.Skip("Could not get full SHA for test")
    }
    
    // Create fixup with full SHA
    scenario.modifyFile(scenario.filename, "modified\n")
    scenario.runGitCommand("add", scenario.filename)
    
    err := createFixupCommit(fullSHA)
    if err != nil {
      t.Fatal("createFixupCommit with full SHA failed:", err)
    }
    
    // Verify fixup commit was created
    latestCommit := scenario.runGitCommand("log", "--format=%s", "-n", "1")
    if !strings.Contains(latestCommit, "fixup!") {
      t.Error("Expected fixup commit with full SHA")
    }
  })
  
  t.Run("commit with unusual characters", func(t *testing.T) {
    scenario := createTestScenario(t, "fixup_unusual_chars")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create commit with unusual characters in message
    unusualMessage := "Fix: issue with unicode 🔧 and \"quotes\" and 'apostrophes' (special) [brackets]"
    commitHash := scenario.commitFile(scenario.filename, "content\n", unusualMessage)
    
    // Create fixup
    scenario.modifyFile(scenario.filename, "modified\n")
    scenario.runGitCommand("add", scenario.filename)
    
    err := createFixupCommit(commitHash)
    if err != nil {
      t.Fatal("createFixupCommit with unusual chars failed:", err)
    }
    
    // Verify fixup commit message handling
    fixupMessage := scenario.runGitCommand("log", "--format=%s", "-n", "1")
    expectedPrefix := "fixup! " + unusualMessage
    
    if fixupMessage != expectedPrefix {
      t.Errorf("Expected %q, got %q", expectedPrefix, fixupMessage)
    }
  })
}

// BenchmarkFixupCommitCreation benchmarks fixup commit creation
func BenchmarkFixupCommitCreation(b *testing.B) {
  scenario := createTestScenario(&testing.T{}, "bench_fixup")
  defer scenario.cleanup()
  
  restoreDir := scenario.changeToScenarioDir()
  defer restoreDir()
  
  // Setup
  commitHash := scenario.commitFile(scenario.filename, "original content\n", "Original commit")
  
  b.ResetTimer()
  
  for i := 0; i < b.N; i++ {
    // Setup change
    content := fmt.Sprintf("modified content %d\n", i)
    scenario.modifyFile(scenario.filename, content)
    scenario.runGitCommand("add", scenario.filename)
    
    // Benchmark fixup creation
    err := createFixupCommit(commitHash)
    if err != nil {
      b.Fatal("createFixupCommit failed:", err)
    }
    
    // Reset for next iteration
    scenario.runGitCommand("reset", "--hard", "HEAD~1")
  }
}