package agent

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixGops009SourceContract(t *testing.T) {
    source, err := os.ReadFile("agent.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer mu.Unlock()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "mu.Unlock()") {
        t.Fatalf("mutated source contract is still present")
    }
}
