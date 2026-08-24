package auth

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo018SourceContract(t *testing.T) {
    source, err := os.ReadFile("workloadidentity.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if config.RefreshBufferSeconds < 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if config.RefreshBufferSeconds <= 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
