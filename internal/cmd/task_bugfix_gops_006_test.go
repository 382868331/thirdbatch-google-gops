package cmd

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGops006SourceContract(t *testing.T) {
    source, err := os.ReadFile("process.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if days > 0 || hours/time.Hour > 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if days > 0 && hours/time.Hour > 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
