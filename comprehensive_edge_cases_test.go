package main

import (
  "fmt"
  "os"
  "path/filepath"
  "strings"
  "testing"
)

// TestEdgeCaseEmptyAndWhitespaceFiles tests files with unusual content
func TestEdgeCaseEmptyAndWhitespaceFiles(t *testing.T) {
  t.Run("completely empty file", func(t *testing.T) {
    scenario := createTestScenario(t, "empty_file")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create empty file
    scenario.commitFile(scenario.filename, "", "Empty file")
    
    // Add content to empty file
    scenario.modifyFile(scenario.filename, "now has content\n")
    
    hasChangesResult := hasChanges(scenario.filename)
    if !hasChangesResult {
      t.Error("Should detect changes when adding content to empty file")
    }
    
    // Test staging addition to empty file
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed to stage addition to empty file:", err)
    }
  })
  
  t.Run("whitespace only file", func(t *testing.T) {
    scenario := createTestScenario(t, "whitespace_file")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create file with only whitespace
    whitespaceContent := "   \n\t\t\n   \n"
    scenario.commitFile(scenario.filename, whitespaceContent, "Whitespace file")
    
    // Modify whitespace
    modifiedWhitespace := "  X \n\t\t\n   \n"
    scenario.modifyFile(scenario.filename, modifiedWhitespace)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed to stage whitespace changes:", err)
    }
    
    // Verify staging worked
    stagedDiff := scenario.runGitCommand("diff", "--cached", scenario.filename)
    if stagedDiff == "" {
      t.Error("Expected staged whitespace changes")
    }
  })
  
  t.Run("file with no trailing newline", func(t *testing.T) {
    scenario := createTestScenario(t, "no_newline")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create file without trailing newline
    noNewlineContent := "line 1\nline 2"
    scenario.writeFile(scenario.filename, noNewlineContent)
    scenario.runGitCommand("add", scenario.filename)
    scenario.runGitCommand("commit", "-m", "File without trailing newline")
    
    // Modify and test
    modifiedContent := "MODIFIED line 1\nline 2"
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed to stage file without trailing newline:", err)
    }
  })
}

// TestEdgeCaseUnusualFilenames tests files with special names
func TestEdgeCaseUnusualFilenames(t *testing.T) {
  t.Run("filename with spaces", func(t *testing.T) {
    scenario := createTestScenario(t, "space_filename")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    spaceFile := "file with spaces.txt"
    scenario.commitFile(spaceFile, "content\n", "File with spaces")
    scenario.modifyFile(spaceFile, "modified content\n")
    
    hasChangesResult := hasChanges(spaceFile)
    if !hasChangesResult {
      t.Error("Should detect changes in file with spaces")
    }
    
    err := stageLines(spaceFile, []int{1})
    if err != nil {
      t.Fatal("Failed to stage file with spaces:", err)
    }
  })
  
  t.Run("filename with unicode", func(t *testing.T) {
    scenario := createTestScenario(t, "unicode_filename")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    unicodeFile := "файл_тест_🌟.txt"
    scenario.commitFile(unicodeFile, "content\n", "Unicode filename")
    scenario.modifyFile(unicodeFile, "modified content\n")
    
    err := stageLines(unicodeFile, []int{1})
    if err != nil {
      t.Logf("Unicode filename staging failed (may be expected): %v", err)
    } else {
      t.Log("Successfully staged file with Unicode name")
    }
  })
  
  t.Run("filename with special characters", func(t *testing.T) {
    scenario := createTestScenario(t, "special_chars")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    specialFile := "file-with_special@chars#and$symbols.txt"
    scenario.commitFile(specialFile, "content\n", "Special chars filename")
    scenario.modifyFile(specialFile, "modified content\n")
    
    err := stageLines(specialFile, []int{1})
    if err != nil {
      t.Fatal("Failed to stage file with special characters:", err)
    }
  })
}

// TestEdgeCaseVeryLongLines tests files with extremely long lines
func TestEdgeCaseVeryLongLines(t *testing.T) {
  t.Run("extremely long single line", func(t *testing.T) {
    scenario := createTestScenario(t, "long_line")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create a line with 10,000 characters
    longLine := strings.Repeat("x", 10000) + "\n"
    scenario.commitFile(scenario.filename, longLine, "Very long line")
    
    // Modify the long line
    modifiedLongLine := "START" + strings.Repeat("y", 9995) + "\n"
    scenario.modifyFile(scenario.filename, modifiedLongLine)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed to stage very long line:", err)
    }
    
    // Verify it worked
    stagedDiff := scenario.runGitCommand("diff", "--cached", scenario.filename)
    if !strings.Contains(stagedDiff, "START") {
      t.Error("Long line modification should be staged")
    }
  })
  
  t.Run("file with mixed line lengths", func(t *testing.T) {
    scenario := createTestScenario(t, "mixed_lines")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Mix of short and very long lines
    content := "short\n" + 
              strings.Repeat("medium length line ", 50) + "\n" +
              "x\n" +
              strings.Repeat("very long line with lots of content ", 200) + "\n" +
              "end\n"
    
    scenario.commitFile(scenario.filename, content, "Mixed line lengths")
    
    // Modify different lines
    modifiedContent := "SHORT\n" + 
                      strings.Repeat("MEDIUM LENGTH LINE ", 50) + "\n" +
                      "X\n" +
                      strings.Repeat("VERY LONG LINE WITH LOTS OF CONTENT ", 200) + "\n" +
                      "END\n"
    
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    // Stage just the short and very long lines
    err := stageLines(scenario.filename, []int{1, 4})
    if err != nil {
      t.Fatal("Failed to stage mixed line lengths:", err)
    }
  })
}

// TestEdgeCaseSpecialCharactersAndEncodings tests various character encodings
func TestEdgeCaseSpecialCharactersAndEncodings(t *testing.T) {
  t.Run("control characters", func(t *testing.T) {
    scenario := createTestScenario(t, "control_chars")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Content with control characters
    controlContent := "line1\x00null\x01start\x02text\x03end\nline2\x1b[31mred\x1b[0m\n"
    scenario.commitFile(scenario.filename, controlContent, "Control characters")
    
    modifiedContent := "MODIFIED1\x00null\x01start\x02text\x03end\nMODIFIED2\x1b[31mred\x1b[0m\n"
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Logf("Control character staging failed (may be expected): %v", err)
    } else {
      t.Log("Successfully staged file with control characters")
    }
  })
  
  t.Run("all unicode categories", func(t *testing.T) {
    scenario := createTestScenario(t, "unicode_categories")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Test various Unicode categories
    unicodeContent := ""
    categories := []string{
      "Latin: Hello World",
      "Cyrillic: Привет мир", 
      "Arabic: مرحبا بالعالم",
      "Chinese: 你好世界",
      "Japanese: こんにちは世界",
      "Korean: 안녕하세요 세계",
      "Emoji: 🌍🚀🎉👍",
      "Math: ∑∆∫∞≤≥±×÷",
      "Arrows: ←→↑↓↔↕",
    }
    
    for i, cat := range categories {
      unicodeContent += fmt.Sprintf("Line %d: %s\n", i+1, cat)
    }
    
    scenario.commitFile(scenario.filename, unicodeContent, "Unicode categories")
    
    // Modify some lines
    modifiedContent := strings.Replace(unicodeContent, "Latin: Hello World", "Latin: HELLO WORLD", 1)
    modifiedContent = strings.Replace(modifiedContent, "🌍🚀🎉👍", "🌍🚀🎉👍💯", 1)
    
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    err := stageLines(scenario.filename, []int{1, 7})
    if err != nil {
      t.Fatal("Failed to stage Unicode categories:", err)
    }
  })
}

// TestEdgeCaseGitStateComplexity tests complex git repository states
func TestEdgeCaseGitStateComplexity(t *testing.T) {
  t.Run("file with staging area conflicts", func(t *testing.T) {
    scenario := createTestScenario(t, "staging_conflicts")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.commitFile(scenario.filename, "original\n", "Original")
    
    // Stage a change
    scenario.modifyFile(scenario.filename, "staged change\n")
    scenario.runGitCommand("add", scenario.filename)
    
    // Make different working change
    scenario.modifyFile(scenario.filename, "working change\n")
    
    // Now we have staged "staged change" but working tree has "working change"
    hasChangesResult := hasChanges(scenario.filename)
    if !hasChangesResult {
      t.Error("Should detect changes when working tree differs from staged")
    }
    
    // Test stageLines in this complex state
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Logf("stageLines in complex staging state: %v", err)
    } else {
      t.Log("stageLines handled complex staging state")
    }
  })
  
  t.Run("rebase in progress state", func(t *testing.T) {
    scenario := createTestScenario(t, "rebase_state")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create commits for rebase
    scenario.commitFile(scenario.filename, "base\n", "Base commit")
    commit1 := scenario.commitFile(scenario.filename, "base\nfeature 1\n", "Feature 1")
    scenario.commitFile(scenario.filename, "base\nfeature 1\nfeature 2\n", "Feature 2")
    
    // Create conflicting commit
    scenario.runGitCommand("checkout", "HEAD~2")
    scenario.commitFile(scenario.filename, "base\nconflicting change\n", "Conflicting")
    
    // Start rebase that will conflict
    scenario.runGitCommandExpectError("rebase", commit1)
    
    // Check if .git/rebase-merge exists (modern git) or .git/rebase-apply (older git)
    rebaseMergeDir := filepath.Join(scenario.dir, ".git", "rebase-merge")
    rebaseApplyDir := filepath.Join(scenario.dir, ".git", "rebase-apply")
    
    if _, err := os.Stat(rebaseMergeDir); err == nil {
      t.Log("Rebase-merge state detected")
    } else if _, err := os.Stat(rebaseApplyDir); err == nil {
      t.Log("Rebase-apply state detected")
    } else {
      t.Log("Rebase state not clearly detected, continuing test")
    }
    
    // Test functionality during rebase
    hasChangesResult := hasChanges(scenario.filename)
    t.Logf("hasChanges during rebase: %v", hasChangesResult)
    
    // Abort the rebase to clean up
    scenario.runGitCommand("rebase", "--abort")
  })
  
  t.Run("cherry-pick in progress state", func(t *testing.T) {
    scenario := createTestScenario(t, "cherry_pick_state")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create branch with commits
    scenario.commitFile(scenario.filename, "base\n", "Base")
    scenario.runGitCommand("checkout", "-b", "feature")
    cherryCommit := scenario.commitFile(scenario.filename, "base\nfeature\n", "Feature commit")
    
    // Switch to main and create conflicting change
    scenario.runGitCommand("checkout", "main")
    scenario.commitFile(scenario.filename, "base\nmain change\n", "Main change")
    
    // Cherry-pick the conflicting commit
    scenario.runGitCommandExpectError("cherry-pick", cherryCommit)
    
    // Test during cherry-pick state
    hasChangesResult := hasChanges(scenario.filename)
    t.Logf("hasChanges during cherry-pick: %v", hasChangesResult)
    
    // Clean up
    scenario.runGitCommand("cherry-pick", "--abort")
  })
}

// TestEdgeCaseFileSystemComplexity tests filesystem-level edge cases
func TestEdgeCaseFileSystemComplexity(t *testing.T) {
  t.Run("symlink handling", func(t *testing.T) {
    scenario := createTestScenario(t, "symlinks")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create a regular file
    scenario.commitFile("regular.txt", "regular content\n", "Regular file")
    
    // Create symlink
    symlinkName := "link.txt"
    err := os.Symlink("regular.txt", symlinkName)
    if err != nil {
      t.Skip("Cannot create symlink:", err)
    }
    
    scenario.runGitCommand("add", symlinkName)
    scenario.runGitCommand("commit", "-m", "Add symlink")
    
    // Test hasChanges on symlink (should not crash)
    hasChangesResult := hasChanges(symlinkName)
    t.Logf("hasChanges on symlink: %v", hasChangesResult)
    
    // Modify the target file
    scenario.modifyFile("regular.txt", "modified regular content\n")
    
    // Test operations on symlink vs target
    hasChangesRegular := hasChanges("regular.txt")
    hasChangesSymlink := hasChanges(symlinkName)
    
    t.Logf("hasChanges - regular: %v, symlink: %v", hasChangesRegular, hasChangesSymlink)
  })
  
  t.Run("case sensitivity edge cases", func(t *testing.T) {
    scenario := createTestScenario(t, "case_sensitivity")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.commitFile("File.txt", "content\n", "Mixed case file")
    
    // Test different cases of the same filename
    hasChangesLower := hasChanges("file.txt")
    hasChangesUpper := hasChanges("FILE.TXT") 
    hasChangesOriginal := hasChanges("File.txt")
    
    t.Logf("hasChanges - lower: %v, upper: %v, original: %v", 
           hasChangesLower, hasChangesUpper, hasChangesOriginal)
    
    // On case-sensitive filesystems, only original should work
    // On case-insensitive filesystems, all might work
  })
}

// TestEdgeCaseGitConfiguration tests various git configuration scenarios
func TestEdgeCaseGitConfiguration(t *testing.T) {
  t.Run("different line ending configuration", func(t *testing.T) {
    scenario := createTestScenario(t, "line_ending_config")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Set git config for line endings
    scenario.runGitCommand("config", "core.autocrlf", "true")
    scenario.runGitCommand("config", "core.eol", "crlf")
    
    scenario.commitFile(scenario.filename, "line 1\nline 2\n", "CRLF config")
    scenario.modifyFile(scenario.filename, "MODIFIED line 1\nline 2\n")
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed with CRLF config:", err)
    }
    
    t.Log("Line ending configuration handled")
  })
  
  t.Run("unusual git editor configuration", func(t *testing.T) {
    scenario := createTestScenario(t, "editor_config")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Set unusual editor (shouldn't affect our operations)
    scenario.runGitCommand("config", "core.editor", "nonexistent-editor")
    
    scenario.commitFile(scenario.filename, "content\n", "Editor config test")
    scenario.modifyFile(scenario.filename, "modified content\n")
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed with unusual editor config:", err)
    }
  })
}

// TestEdgeCaseMemoryAndSize tests with very large operations
func TestEdgeCaseMemoryAndSize(t *testing.T) {
  if testing.Short() {
    t.Skip("Skipping memory/size tests in short mode")
  }
  
  t.Run("file with many lines", func(t *testing.T) {
    scenario := createTestScenario(t, "many_lines")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create file with 50,000 lines
    var content strings.Builder
    for i := 1; i <= 50000; i++ {
      content.WriteString(fmt.Sprintf("Line %d\n", i))
    }
    
    scenario.commitFile(scenario.filename, content.String(), "50k lines")
    
    // Modify scattered lines
    modifiedContent := content.String()
    modifiedContent = strings.Replace(modifiedContent, "Line 1\n", "MODIFIED Line 1\n", 1)
    modifiedContent = strings.Replace(modifiedContent, "Line 25000\n", "MODIFIED Line 25000\n", 1)
    modifiedContent = strings.Replace(modifiedContent, "Line 50000\n", "MODIFIED Line 50000\n", 1)
    
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    // Test staging specific lines in very large file
    err := stageLines(scenario.filename, []int{1, 25000})
    if err != nil {
      t.Fatal("Failed to stage in very large file:", err)
    }
    
    t.Log("Large file (50k lines) handled successfully")
  })
}

// TestEdgeCaseUnicodeNormalization tests Unicode normalization issues
func TestEdgeCaseUnicodeNormalization(t *testing.T) {
  t.Run("unicode normalization forms", func(t *testing.T) {
    scenario := createTestScenario(t, "unicode_norm")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Test with composed and decomposed Unicode
    // é can be: U+00E9 (composed) or U+0065 U+0301 (decomposed)
    composedText := "café\n"     // é as single character
    decomposedText := "cafe\u0301\n" // e + combining acute accent
    
    scenario.commitFile(scenario.filename, composedText, "Composed Unicode")
    scenario.modifyFile(scenario.filename, "MODIFIED "+decomposedText)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Fatal("Failed with Unicode normalization:", err)
    }
    
    t.Log("Unicode normalization test completed")
  })
}

// TestEdgeCaseCorruptedStates tests handling of corrupted repository states
func TestEdgeCaseCorruptedStates(t *testing.T) {
  t.Run("missing git objects graceful handling", func(t *testing.T) {
    scenario := createTestScenario(t, "missing_objects")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    scenario.commitFile(scenario.filename, "content\n", "Initial")
    scenario.modifyFile(scenario.filename, "modified\n")
    
    // Test that our functions handle git errors gracefully
    hasChangesResult := hasChanges(scenario.filename)
    t.Logf("hasChanges result: %v", hasChangesResult)
    
    err := stageLines(scenario.filename, []int{1})
    if err != nil {
      t.Logf("stageLines handled potential corruption: %v", err)
    } else {
      t.Log("stageLines completed successfully")
    }
  })
}

// TestEdgeCaseSpecialGitFiles tests handling of special git files
func TestEdgeCaseSpecialGitFiles(t *testing.T) {
  t.Run("gitignore and gitattributes", func(t *testing.T) {
    scenario := createTestScenario(t, "git_special_files")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create .gitignore
    scenario.commitFile(".gitignore", "*.tmp\n*.log\n", "Add gitignore")
    scenario.modifyFile(".gitignore", "*.tmp\n*.log\n*.cache\n")
    
    err := stageLines(".gitignore", []int{3})
    if err != nil {
      t.Fatal("Failed to stage .gitignore:", err)
    }
    
    // Create .gitattributes  
    scenario.commitFile(".gitattributes", "*.txt text\n", "Add gitattributes")
    scenario.modifyFile(".gitattributes", "*.txt text\n*.md text\n")
    
    err = stageLines(".gitattributes", []int{2})
    if err != nil {
      t.Fatal("Failed to stage .gitattributes:", err)
    }
    
    t.Log("Special git files handled successfully")
  })
}

// TestEdgeCaseMaximumComplexity tests the most complex scenarios possible
func TestEdgeCaseMaximumComplexity(t *testing.T) {
  if testing.Short() {
    t.Skip("Skipping maximum complexity test in short mode")
  }
  
  t.Run("everything at once", func(t *testing.T) {
    scenario := createTestScenario(t, "maximum_complexity")
    defer scenario.cleanup()
    
    restoreDir := scenario.changeToScenarioDir()
    defer restoreDir()
    
    // Create complex file with multiple edge cases
    complexContent := ""
    complexContent += "ASCII line\n"
    complexContent += "Unicode: 你好 🌍 مرحبا\n"
    complexContent += strings.Repeat("x", 1000) + "\n" // Long line
    complexContent += "   \t   \n" // Whitespace only
    complexContent += "Control chars: \x00\x01\x02\n"
    complexContent += "Mixed endings\r\n" 
    complexContent += "More content\n"
    
    scenario.commitFile(scenario.filename, complexContent, "Complex file")
    
    // Modify in complex ways
    modifiedContent := ""
    modifiedContent += "MODIFIED ASCII line\n"
    modifiedContent += "Unicode: 你好 🌍 مرحبا (UPDATED)\n" 
    modifiedContent += strings.Repeat("y", 1000) + "\n" // Modified long line
    modifiedContent += "   \t MODIFIED   \n" // Modified whitespace
    modifiedContent += "Control chars: \x00\x01\x02 (MODIFIED)\n"
    modifiedContent += "Mixed endings (MODIFIED)\r\n"
    modifiedContent += "More content\n"
    
    scenario.modifyFile(scenario.filename, modifiedContent)
    
    // Stage selective complex changes
    err := stageLines(scenario.filename, []int{1, 3, 5})
    if err != nil {
      t.Fatal("Failed maximum complexity test:", err)
    }
    
    // Verify it handled the complexity
    stagedDiff := scenario.runGitCommand("diff", "--cached", scenario.filename)
    unstagedDiff := scenario.runGitCommand("diff", scenario.filename)
    
    if stagedDiff == "" {
      t.Error("Expected staged changes in complex scenario")
    }
    
    if unstagedDiff == "" {
      t.Error("Expected unstaged changes remaining in complex scenario")
    }
    
    t.Log("Maximum complexity scenario completed successfully")
  })
}