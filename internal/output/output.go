package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/fatih/color"
	"golang.org/x/term"
	"gopkg.in/yaml.v3"
)

// Format is the output format type.
type Format int

const (
	FormatJSON Format = iota
	FormatTable
	FormatYAML
	FormatWide
)

// ParseFormat parses a format string.
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "json":
		return FormatJSON, nil
	case "table":
		return FormatTable, nil
	case "yaml":
		return FormatYAML, nil
	case "wide":
		return FormatWide, nil
	default:
		return FormatJSON, fmt.Errorf("unknown output format: %q (valid: json, table, yaml, wide)", s)
	}
}

// Column defines a column for table output.
type Column struct {
	Name     string
	Field    string
	WideOnly bool
	Format   func(interface{}) string
}

// Printer handles formatted output.
type Printer struct {
	out       io.Writer
	errOut    io.Writer
	format    Format
	agentMode bool
	noColor   bool
	command   string
	truncated bool
}

// NewPrinter creates a new Printer.
func NewPrinter(out, errOut io.Writer, format Format, agentMode, noColor bool) *Printer {
	if noColor || agentMode || !isTTY(out) {
		color.NoColor = true
	}
	return &Printer{
		out:       out,
		errOut:    errOut,
		format:    format,
		agentMode: agentMode,
		noColor:   noColor,
	}
}

// SetCommand sets the command string for agent-mode metadata.
func (p *Printer) SetCommand(cmd string) {
	p.command = cmd
}

// SetTruncated marks the next data as one page of a longer list: a note goes to
// stderr, and the agent envelope gets metadata.truncated.
func (p *Printer) SetTruncated() {
	p.truncated = true
	_, _ = fmt.Fprintln(p.errOut, "Note: this is one page, more results exist. Use --all to get everything.")
}

// Print outputs data in the configured format. In agent mode, always uses JSON with envelope.
func (p *Printer) Print(data interface{}, columns []Column) error {
	if p.agentMode {
		return p.printAgentEnvelope(data, columns, "")
	}

	switch p.format {
	case FormatJSON:
		return p.printJSON(data)
	case FormatYAML:
		return p.printYAML(data)
	case FormatTable:
		return p.printTable(data, columns, false)
	case FormatWide:
		return p.printTable(data, columns, true)
	default:
		return p.printJSON(data)
	}
}

// PrintWithHint outputs data with an agent-mode hint.
func (p *Printer) PrintWithHint(data interface{}, columns []Column, hint string) error {
	if p.agentMode {
		return p.printAgentEnvelope(data, columns, hint)
	}
	return p.Print(data, columns)
}

// PrintError outputs an error, using agent envelope if in agent mode.
func (p *Printer) PrintError(err error, hint string) error {
	if p.agentMode {
		env := Envelope{
			Success: false,
			Error:   strPtr(err.Error()),
			Command: p.command,
		}
		if hint != "" {
			env.Hint = strPtr(hint)
		}
		return p.printJSON(env)
	}

	red := color.New(color.FgRed, color.Bold)
	_, _ = fmt.Fprintf(p.errOut, "%s %s\n", red.Sprint("Error:"), err.Error())
	if hint != "" {
		yellow := color.New(color.FgYellow)
		_, _ = fmt.Fprintf(p.errOut, "%s %s\n", yellow.Sprint("Hint:"), hint)
	}
	return nil
}

// Info prints an informational message to stderr.
func (p *Printer) Info(format string, args ...interface{}) {
	if !p.agentMode {
		_, _ = fmt.Fprintf(p.errOut, format+"\n", args...)
	}
}

// Success prints a success message to stderr.
func (p *Printer) Success(format string, args ...interface{}) {
	if !p.agentMode {
		green := color.New(color.FgGreen)
		_, _ = fmt.Fprintf(p.errOut, "%s %s\n", green.Sprint("✓"), fmt.Sprintf(format, args...))
	}
}

// Envelope is the agent-mode JSON envelope.
type Envelope struct {
	Success  bool        `json:"success"`
	Data     interface{} `json:"data,omitempty"`
	Error    *string     `json:"error,omitempty"`
	Hint     *string     `json:"hint,omitempty"`
	Command  string      `json:"command,omitempty"`
	Metadata *Metadata   `json:"metadata,omitempty"`
}

// Metadata holds agent-mode metadata.
type Metadata struct {
	Count     int  `json:"count,omitempty"`
	Truncated bool `json:"truncated,omitempty"`
}

func (p *Printer) printAgentEnvelope(data interface{}, columns []Column, hint string) error {
	env := Envelope{
		Success: true,
		Data:    data,
		Command: p.command,
	}
	if hint != "" {
		env.Hint = strPtr(hint)
	}
	if p.truncated {
		env.Metadata = &Metadata{Truncated: true}
	}
	return p.printJSON(env)
}

func (p *Printer) printJSON(data interface{}) error {
	enc := json.NewEncoder(p.out)
	enc.SetEscapeHTML(false)
	if isTTY(p.out) && !p.agentMode {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(data)
}

func (p *Printer) printYAML(data interface{}) error {
	return yaml.NewEncoder(p.out).Encode(data)
}

func (p *Printer) printTable(data interface{}, columns []Column, wide bool) error {
	// For a single object, print as key-value pairs
	rows, isList := toRows(data)
	if !isList {
		return p.printJSON(data)
	}
	if len(rows) == 0 {
		_, _ = fmt.Fprintln(p.errOut, "No results found.")
		return nil
	}

	w := tabwriter.NewWriter(p.out, 0, 0, 2, ' ', 0)

	// Filter columns
	var cols []Column
	for _, c := range columns {
		if !c.WideOnly || wide {
			cols = append(cols, c)
		}
	}

	// Header
	headers := make([]string, len(cols))
	for i, c := range cols {
		headers[i] = c.Name
	}
	_, _ = fmt.Fprintln(w, strings.Join(headers, "\t"))

	// Rows
	for _, row := range rows {
		vals := make([]string, len(cols))
		for i, c := range cols {
			v := getField(row, c.Field)
			if c.Format != nil {
				vals[i] = c.Format(v)
			} else {
				vals[i] = fmt.Sprintf("%v", v)
			}
		}
		_, _ = fmt.Fprintln(w, strings.Join(vals, "\t"))
	}

	return w.Flush()
}

// toRows converts data to a slice of maps for table rendering.
func toRows(data interface{}) ([]map[string]interface{}, bool) {
	// Marshal then unmarshal to normalize to generic structure
	b, err := json.Marshal(data)
	if err != nil {
		return nil, false
	}

	// Try as array
	var arr []map[string]interface{}
	if json.Unmarshal(b, &arr) == nil {
		return arr, true
	}

	// Try as single object — wrap in array
	var obj map[string]interface{}
	if json.Unmarshal(b, &obj) == nil {
		return []map[string]interface{}{obj}, true
	}

	return nil, false
}

func getField(row map[string]interface{}, field string) interface{} {
	v, ok := row[field]
	if !ok {
		// Try case-insensitive match
		lower := strings.ToLower(field)
		for k, val := range row {
			if strings.ToLower(k) == lower {
				v = val
				ok = true
				break
			}
		}
	}
	if !ok {
		return ""
	}
	// JSON numbers unmarshal as float64; display whole numbers without decimal
	if f, isFloat := v.(float64); isFloat {
		if f == float64(int64(f)) {
			return int64(f)
		}
	}
	return v
}

// DefaultFormat is the format used when none was chosen: a table in a terminal,
// JSON for a pipe or a file.
func DefaultFormat(out io.Writer) Format {
	if isTTY(out) {
		return FormatTable
	}
	return FormatJSON
}

func isTTY(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		return term.IsTerminal(int(f.Fd()))
	}
	return false
}

func strPtr(s string) *string { return &s }
