package agent

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisGops004SourceContract(t *testing.T) {
    source, err := os.ReadFile("agent.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "target = 1 << uint(10*(i+1))") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "target = 1 >> uint(10*(i+1))") {
        t.Fatalf("mutated source contract is still present")
    }
}
