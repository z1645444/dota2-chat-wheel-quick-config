package vdf

import (
	"bytes"
	"strings"
	"testing"
)

const sampleVcfg = "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"chat_sound\"\t\t\"true\"\n\t\t\"chat_wheel_phrase_0\"\t\t\"7\"\n\t\t\"chat_wheel_phrase_1\"\t\t\"1\"\n\t\t\"chat_wheel_phrase_10\"\t\t\"79\"\n\t\t\"zoom_sensitivity_ratio\"\t\t\"1.000000\"\n\t}\n}\n"

func TestParseConvarsAndRoundTrip(t *testing.T) {
	convars, eol, err := ParseConvars([]byte(sampleVcfg))
	if err != nil {
		t.Fatal(err)
	}
	if eol != "\n" {
		t.Fatalf("eol = %q", eol)
	}
	if len(convars) != 5 || convars["chat_wheel_phrase_10"] != "79" {
		t.Fatalf("unexpected convars: %v", convars)
	}
	if got := string(FormatConvars(convars, eol)); got != sampleVcfg {
		t.Fatalf("round trip mismatch:\n%q\nvs\n%q", got, sampleVcfg)
	}
}

func TestFormatSortsASCIIAndKeepsCRLF(t *testing.T) {
	crlf := strings.ReplaceAll(sampleVcfg, "\n", "\r\n")
	convars, eol, err := ParseConvars([]byte(crlf))
	if err != nil {
		t.Fatal(err)
	}
	if eol != "\r\n" {
		t.Fatalf("eol = %q", eol)
	}
	// "_10" sorts before "_1x"? ASCII: "chat_wheel_phrase_1" < "chat_wheel_phrase_10".
	out := string(FormatConvars(convars, eol))
	if out != crlf {
		t.Fatalf("CRLF round trip mismatch")
	}
}

func TestParseBOMCommentsAndEscapes(t *testing.T) {
	src := "\xef\xbb\xbf// header\n\"libraryfolders\"\n{\n\t\"0\"\n\t{\n\t\t\"path\"\t\t\"C:\\\\Program Files (x86)\\\\Steam\"\n\t\t\"apps\"\n\t\t{\n\t\t\t\"570\"\t\t\"123\"\n\t\t}\n\t}\n}\n"
	root, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	lib := root.FindChild("libraryfolders").FindChild("0")
	if got := lib.ChildValue("PATH"); got != `C:\Program Files (x86)\Steam` {
		t.Fatalf("path = %q", got)
	}
	if lib.FindChild("apps").FindChild("570") == nil {
		t.Fatal("missing app 570")
	}
}

func TestParseUnquotedTokensAndErrors(t *testing.T) {
	root, err := Parse([]byte("a b\nc { d e }"))
	if err != nil {
		t.Fatal(err)
	}
	if root.ChildValue("a") != "b" || root.FindChild("c").ChildValue("d") != "e" {
		t.Fatal("unquoted parse failed")
	}
	for _, bad := range []string{"\"a\" {", "}", "\"a\"", "\"unterminated"} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestParseLiteralBackslashKey(t *testing.T) {
	src := "\"Keys\"\n{\n\t\"Console\" { \"Key\" \"\\\" }\n\t\"ChatWheel2\" { \"Key\" \"MOUSE5\" }\n}\n"
	root, err := ParseLiteral([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	keys := root.FindChild("Keys")
	if keys.FindChild("Console").ChildValue("Key") != `\` {
		t.Fatalf("console key = %q", keys.FindChild("Console").ChildValue("Key"))
	}
	if keys.FindChild("ChatWheel2").ChildValue("Key") != "MOUSE5" {
		t.Fatalf("chatwheel2 = %q", keys.FindChild("ChatWheel2").ChildValue("Key"))
	}
}

func TestParseConvarsMissingBlocks(t *testing.T) {
	if _, _, err := ParseConvars([]byte("\"config\" { }")); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := ParseConvars([]byte("\"x\" { }")); err == nil {
		t.Fatal("expected error")
	}
}

func TestConvarsEscapedRoundTrip(t *testing.T) {
	want := "line1\nline2\t\"q\"\\b"
	in := map[string]string{"k": want}
	out := FormatConvars(in, "\n")
	if bytes.Contains(out, []byte("line1\nline2")) {
		t.Fatalf("formatted output contains literal unescaped newline inside quotes:\n%q", string(out))
	}
	got, eol, err := ParseConvars(out)
	if err != nil {
		t.Fatalf("ParseConvars: %v", err)
	}
	if eol != "\n" {
		t.Fatalf("eol = %q, want %q", eol, "\n")
	}
	if got["k"] != want {
		t.Fatalf("got %q, want %q", got["k"], want)
	}
}

func TestParseMaxDepthAndDanglingEscape(t *testing.T) {
	okSrc := strings.Repeat("\"a\" { ", 64) + "\"k\" \"v\"" + strings.Repeat(" }", 64)
	if _, err := Parse([]byte(okSrc)); err != nil {
		t.Fatalf("depth 64 should succeed: %v", err)
	}
	tooDeepSrc := strings.Repeat("\"a\" { ", 65) + "\"k\" \"v\"" + strings.Repeat(" }", 65)
	if _, err := Parse([]byte(tooDeepSrc)); err == nil {
		t.Fatal("expected maxDepth (>64) error")
	}
	if _, err := Parse([]byte("\"k\" \"abc\\")); err == nil {
		t.Fatal("expected dangling escape error at EOF")
	}
}

func TestParseConvarsWithSiblingBlocks(t *testing.T) {
	src := "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"chat_wheel_phrase_0\"\t\t\"7\"\n\t}\n\t\"bindings\"\n\t{\n\t\t\"x\"\t\t\"y\"\n\t}\n}\n\"other\"\n{\n\t\"foo\"\t\t\"bar\"\n}\n"
	root, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	cfg := root.FindChild("config")
	if cfg == nil || !cfg.IsBlock {
		t.Fatal("missing config block")
	}
	if got := cfg.FindChild("bindings").ChildValue("x"); got != "y" {
		t.Fatalf("bindings.x = %q, want %q", got, "y")
	}
	if got := root.FindChild("other").ChildValue("foo"); got != "bar" {
		t.Fatalf("other.foo = %q, want %q", got, "bar")
	}
	convars, eol, err := ParseConvars([]byte(src))
	if err != nil {
		t.Fatalf("ParseConvars: %v", err)
	}
	if eol != "\n" || len(convars) != 1 || convars["chat_wheel_phrase_0"] != "7" {
		t.Fatalf("convars = %v, eol = %q", convars, eol)
	}
}

func TestUpdateConvarsPreservesSiblingsAndCaseVariants(t *testing.T) {
	src := "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"Chat_Wheel_Phrase_0\"\t\t\"7\"\n\t\t\"chat_sound\"\t\t\"true\"\n\t}\n\t\"bindings\"\n\t{\n\t\t\"x\"\t\t\"y\"\n\t}\n}\n\"other\"\n{\n\t\"foo\"\t\t\"bar\"\n}\n"
	out, err := UpdateConvars([]byte(src), map[string]string{
		"chat_wheel_phrase_0": "42",
		"chat_wheel_phrase_1": "9",
	}, "\n")
	if err != nil {
		t.Fatalf("UpdateConvars: %v", err)
	}
	root, err := Parse(out)
	if err != nil {
		t.Fatalf("Parse(out): %v", err)
	}
	cfg := root.FindChild("config")
	if cfg == nil || !cfg.IsBlock {
		t.Fatal("missing config block")
	}
	if got := cfg.FindChild("bindings").ChildValue("x"); got != "y" {
		t.Fatalf("bindings.x = %q, want %q", got, "y")
	}
	if got := root.FindChild("other").ChildValue("foo"); got != "bar" {
		t.Fatalf("other.foo = %q, want %q", got, "bar")
	}
	if count := strings.Count(strings.ToLower(string(out)), "chat_wheel_phrase_0"); count != 1 {
		t.Fatalf("expected 1 chat_wheel_phrase_0 key, got %d:\n%s", count, string(out))
	}
	convars, _, err := ParseConvars(out)
	if err != nil {
		t.Fatalf("ParseConvars(out): %v", err)
	}
	if convars["chat_sound"] != "true" || convars["chat_wheel_phrase_1"] != "9" {
		t.Fatalf("unexpected convars: %v", convars)
	}
	if convars["Chat_Wheel_Phrase_0"] != "42" && convars["chat_wheel_phrase_0"] != "42" {
		t.Fatalf("phrase 0 not updated: %v", convars)
	}
}
