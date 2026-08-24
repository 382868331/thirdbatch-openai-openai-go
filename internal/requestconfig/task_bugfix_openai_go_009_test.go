package requestconfig

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo009SourceContract(t *testing.T) {
    source, err := os.ReadFile("requestconfig.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return false") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return true") {
        t.Fatalf("mutated source contract is still present")
    }
}
