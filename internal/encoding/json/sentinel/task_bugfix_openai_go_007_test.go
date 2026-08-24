package sentinel

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo007SourceContract(t *testing.T) {
    source, err := os.ReadFile("null.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "return ok && v.Pointer() == null.(cacheEntry).ptr") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "return ok && v.Pointer() != null.(cacheEntry).ptr") {
        t.Fatalf("mutated source contract is still present")
    }
}
