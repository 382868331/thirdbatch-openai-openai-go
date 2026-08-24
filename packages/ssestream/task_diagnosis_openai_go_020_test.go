package ssestream

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisOpenaiGo020SourceContract(t *testing.T) {
    source, err := os.ReadFile("ssestream.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if len(value) > 0 && value[0] == ' ' {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if len(value) > 0 && value[1] == ' ' {") {
        t.Fatalf("mutated source contract is still present")
    }
}
