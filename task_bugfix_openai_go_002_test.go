package openai

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo002SourceContract(t *testing.T) {
    source, err := os.ReadFile("vectorstorefile.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if vectorStoreID == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if vectorStoreID != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
