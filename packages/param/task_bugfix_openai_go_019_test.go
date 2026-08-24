package param

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo019SourceContract(t *testing.T) {
    source, err := os.ReadFile("option.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return o.status == included || o != empty && o.status != null") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return o.status == included || o != empty || o.status != null") {
        t.Fatalf("mutated source contract is still present")
    }
}
