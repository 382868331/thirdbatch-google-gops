package cmd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGops011SourceContract(t *testing.T) {
    source, err := os.ReadFile("root.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return results[0]") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return results[1]") {
        t.Fatalf("mutated source contract is still present")
    }
}
