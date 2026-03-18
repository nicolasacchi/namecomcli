package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestParseFormat(t *testing.T) {
	tests := []struct {
		input   string
		want    Format
		wantErr bool
	}{
		{"json", FormatJSON, false},
		{"JSON", FormatJSON, false},
		{"table", FormatTable, false},
		{"TABLE", FormatTable, false},
		{"yaml", FormatYAML, false},
		{"Yaml", FormatYAML, false},
		{"wide", FormatWide, false},
		{"Wide", FormatWide, false},
		{"xml", FormatJSON, true},
		{"csv", FormatJSON, true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseFormat(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseFormat(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseFormat(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestPrintJSON(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatJSON, false, true)

	data := map[string]string{"name": "test", "html": "<b>bold</b>"}
	if err := p.Print(data, nil); err != nil {
		t.Fatal(err)
	}

	output := out.String()
	// HTML should NOT be escaped
	if strings.Contains(output, `\u003c`) {
		t.Errorf("HTML was escaped: %s", output)
	}
	if !strings.Contains(output, "<b>bold</b>") {
		t.Errorf("HTML not preserved: %s", output)
	}
}

func TestPrintYAML(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatYAML, false, true)

	data := map[string]string{"key": "value"}
	if err := p.Print(data, nil); err != nil {
		t.Fatal(err)
	}

	var parsed map[string]string
	if err := yaml.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid YAML: %v", err)
	}
	if parsed["key"] != "value" {
		t.Errorf("key = %q, want value", parsed["key"])
	}
}

func TestPrintTable_Slice(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatTable, false, true)

	data := []map[string]interface{}{
		{"id": 1, "name": "first"},
		{"id": 2, "name": "second"},
	}
	cols := []Column{
		{Name: "ID", Field: "id"},
		{Name: "NAME", Field: "name"},
	}
	if err := p.Print(data, cols); err != nil {
		t.Fatal(err)
	}

	output := out.String()
	if !strings.Contains(output, "ID") || !strings.Contains(output, "NAME") {
		t.Errorf("missing headers: %s", output)
	}
	if !strings.Contains(output, "first") || !strings.Contains(output, "second") {
		t.Errorf("missing rows: %s", output)
	}
}

func TestPrintTable_EmptySlice(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	p := NewPrinter(out, errOut, FormatTable, false, true)

	data := []map[string]interface{}{}
	cols := []Column{{Name: "ID", Field: "id"}}
	p.Print(data, cols)

	if !strings.Contains(errOut.String(), "No results found") {
		t.Errorf("expected 'No results found', got %q", errOut.String())
	}
}

func TestPrintTable_WideOnly(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatTable, false, true)

	data := []map[string]interface{}{
		{"id": 1, "extra": "hidden"},
	}
	cols := []Column{
		{Name: "ID", Field: "id"},
		{Name: "EXTRA", Field: "extra", WideOnly: true},
	}
	p.Print(data, cols)

	output := out.String()
	if strings.Contains(output, "EXTRA") {
		t.Errorf("WideOnly column should be hidden in table mode: %s", output)
	}
}

func TestPrintWide_IncludesWideOnly(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatWide, false, true)

	data := []map[string]interface{}{
		{"id": 1, "extra": "visible"},
	}
	cols := []Column{
		{Name: "ID", Field: "id"},
		{Name: "EXTRA", Field: "extra", WideOnly: true},
	}
	p.Print(data, cols)

	output := out.String()
	if !strings.Contains(output, "EXTRA") {
		t.Errorf("WideOnly column should be visible in wide mode: %s", output)
	}
	if !strings.Contains(output, "visible") {
		t.Errorf("WideOnly value missing: %s", output)
	}
}

func TestPrintTable_ColumnFormat(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatTable, false, true)

	data := []map[string]interface{}{
		{"active": true},
	}
	cols := []Column{
		{Name: "STATUS", Field: "active", Format: func(v interface{}) string {
			if b, ok := v.(bool); ok && b {
				return "YES"
			}
			return "NO"
		}},
	}
	p.Print(data, cols)

	if !strings.Contains(out.String(), "YES") {
		t.Errorf("Format function not applied: %s", out.String())
	}
}

func TestGetField_FloatToInt(t *testing.T) {
	row := map[string]interface{}{
		"id":    float64(1000),
		"price": float64(99.95),
	}
	id := getField(row, "id")
	if _, ok := id.(int64); !ok {
		t.Errorf("id type = %T, want int64", id)
	}
	if id.(int64) != 1000 {
		t.Errorf("id = %v, want 1000", id)
	}

	price := getField(row, "price")
	if _, ok := price.(float64); !ok {
		t.Errorf("price type = %T, want float64", price)
	}
}

func TestGetField_Missing(t *testing.T) {
	row := map[string]interface{}{"name": "test"}
	v := getField(row, "missing")
	if v != "" {
		t.Errorf("missing field = %v, want empty string", v)
	}
}

func TestGetField_CaseInsensitive(t *testing.T) {
	row := map[string]interface{}{"DomainName": "example.com"}
	v := getField(row, "domainname")
	if v != "example.com" {
		t.Errorf("case-insensitive lookup = %v, want example.com", v)
	}
}

func TestAgentEnvelope_Success(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatJSON, true, true)
	p.SetCommand("namectl dns list example.com")

	data := map[string]string{"key": "value"}
	p.Print(data, nil)

	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if !env.Success {
		t.Error("Success = false, want true")
	}
	if env.Command != "namectl dns list example.com" {
		t.Errorf("Command = %q", env.Command)
	}
	if env.Data == nil {
		t.Error("Data is nil")
	}
	if env.Error != nil {
		t.Errorf("Error = %v, want nil", *env.Error)
	}
}

func TestAgentEnvelope_WithHint(t *testing.T) {
	out := &bytes.Buffer{}
	p := NewPrinter(out, &bytes.Buffer{}, FormatJSON, true, true)

	p.PrintWithHint("data", nil, "use dns list to see records")

	var env Envelope
	json.Unmarshal(out.Bytes(), &env)
	if env.Hint == nil || *env.Hint != "use dns list to see records" {
		t.Errorf("Hint = %v", env.Hint)
	}
}

func TestAgentEnvelope_Error(t *testing.T) {
	// Covered by TestAgentErrorEnvelope below
}

func TestAgentErrorEnvelope(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	p := NewPrinter(out, errOut, FormatJSON, true, true)
	p.SetCommand("namectl domains get bad.com")

	err := &testError{"not found"}
	p.PrintError(err, "check domain")

	var env Envelope
	if jsonErr := json.Unmarshal(out.Bytes(), &env); jsonErr != nil {
		t.Fatal(jsonErr)
	}
	if env.Success {
		t.Error("Success = true, want false")
	}
	if env.Error == nil || *env.Error != "not found" {
		t.Errorf("Error = %v", env.Error)
	}
	if env.Hint == nil || *env.Hint != "check domain" {
		t.Errorf("Hint = %v", env.Hint)
	}
}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

func TestAgentMode_ForcesJSON(t *testing.T) {
	out := &bytes.Buffer{}
	// Format is set to table, but agent mode should force JSON
	p := NewPrinter(out, &bytes.Buffer{}, FormatTable, true, true)

	data := []map[string]interface{}{{"id": 1}}
	p.Print(data, []Column{{Name: "ID", Field: "id"}})

	// Should be JSON (agent envelope), not table
	var env Envelope
	if err := json.Unmarshal(out.Bytes(), &env); err != nil {
		t.Fatalf("agent mode should produce JSON, got: %s", out.String())
	}
	if !env.Success {
		t.Error("Success = false")
	}
}

func TestPrintError_NonAgent(t *testing.T) {
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	p := NewPrinter(out, errOut, FormatJSON, false, true)

	err := &testError{"something broke"}
	p.PrintError(err, "try again")

	if !strings.Contains(errOut.String(), "something broke") {
		t.Errorf("error not written: %s", errOut.String())
	}
	if !strings.Contains(errOut.String(), "try again") {
		t.Errorf("hint not written: %s", errOut.String())
	}
}
