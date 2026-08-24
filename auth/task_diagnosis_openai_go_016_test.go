package auth

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisOpenaiGo016SourceContract(t *testing.T) {
    source, err := os.ReadFile("subjecttokenprovider.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if p.config.ObjectID != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if p.config.ObjectID == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
