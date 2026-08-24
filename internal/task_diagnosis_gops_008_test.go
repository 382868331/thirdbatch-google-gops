package internal

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGops008SourceContract(t *testing.T) {
    source, err := os.ReadFile("internal.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if homeDir == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if homeDir != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
