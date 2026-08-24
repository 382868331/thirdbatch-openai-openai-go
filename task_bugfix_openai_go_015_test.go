package openai

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo015SourceContract(t *testing.T) {
    source, err := os.ReadFile("container.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if containerID == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if containerID != \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
