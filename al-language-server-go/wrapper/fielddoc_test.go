package wrapper

import (
	"encoding/json"
	"testing"
)

// Issue #19: the AL server fences its hover in ```al, and the fallback took
// the fence itself as the action name.
func TestExtractSimpleIdentifier_SkipsCodeFence(t *testing.T) {
	cases := map[string]string{
		"```al\nPost\n```":                          "Post",
		"```al\n\"Release Order\"\n```":             "Release Order",
		"```al\nTable \"Job Task\"\n```":            "",
		"```al\n(local) JobTask: Record \"x\"\n```": "",
		"Post": "Post",
	}
	for in, want := range cases {
		if got := extractSimpleIdentifier(in); got != want {
			t.Errorf("extractSimpleIdentifier(%q) = %q, want %q", in, got, want)
		}
	}
}

// Issue #19: a symbol-package definition is an al-preview:// URI, which
// al-sem cannot read; it used to be sent as file://al-preview://...
func TestResolveDefinitionURI_SkipsPreviewURIs(t *testing.T) {
	m := newMockWrapper()
	m.lspResponder = func(string, interface{}) (*Message, error) {
		return &Message{Result: json.RawMessage(`{"uri":"al-preview://allang/app/Table/1001/Job%20Task.dal","range":{"start":{"line":0,"character":0},"end":{"line":0,"character":0}}}`)}, nil
	}
	params := TextDocumentPositionParams{TextDocument: TextDocumentIdentifier{URI: "file:///c:/p/a.al"}}
	if got := resolveDefinitionURI(m, params); got != "" {
		t.Errorf("resolveDefinitionURI = %q, want \"\"", got)
	}
}
