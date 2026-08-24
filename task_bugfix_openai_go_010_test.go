package openai

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixOpenaiGo010SourceContract(t *testing.T) {
    source, err := os.ReadFile("adminorganizationcertificate.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if err != nil {") {
        t.Fatalf("expected source contract is missing")
    }
}
