package param

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo017SourceContract(t *testing.T) {
    source, err := os.ReadFile("encoder.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "presentIdx := -1") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "presentIdx := + 1") {
        t.Fatalf("mutated source contract is still present")
    }
}
