package requestconfig

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisOpenaiGo012SourceContract(t *testing.T) {
    source, err := os.ReadFile("requestconfig.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "defer timer.Stop()") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "timer.Stop()") {
        t.Fatalf("mutated source contract is still present")
    }
}
