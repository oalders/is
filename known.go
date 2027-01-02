// package main contains the logic for the "known" command
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"runtime"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/x/term"
	"github.com/oalders/is/attr"
	"github.com/oalders/is/audio"
	"github.com/oalders/is/battery"
	is_os "github.com/oalders/is/os"
	"github.com/oalders/is/parser"
	"github.com/oalders/is/types"
	"github.com/oalders/is/version"
)

const (
	manpath       = "MANPATH"
	path          = "PATH"
	xdgConfigDirs = "XDG_CONFIG_DIRS"
	xdgDataDirs   = "XDG_DATA_DIRS"
	trueStr       = "true"
	falseStr      = "false"
	colValue      = "Value"
	keyCount      = "count"
)

var secretEnvName = regexp.MustCompile(
	`(?i)(token|secret|key|pass|credential|auth|private|dsn|session|cookie)`,
)

// rawControl matches the control characters that encoding/json leaves unescaped.
var rawControl = regexp.MustCompile(`[\x{7f}-\x{9f}]`)

// Run "is known ...".
//
//nolint:cyclop
func (r *KnownCmd) Run(ctx *types.Context) error {
	result := ""
	{
		var err error

		switch {
		case r.Summary.Attr != "":
			return summary(
				ctx, r.Summary.Attr, r.Summary.Nth, r.Summary.JSON, r.Summary.MD, r.Summary.ShowSecrets,
			)
		case r.OS.Attr != "":
			result, err = is_os.Info(ctx, r.OS.Attr)
		case r.CLI.Attr != "":
			result, err = runCLI(ctx, r.CLI.Name)
		case r.Var.Name != "":
			result, err = getEnv(ctx, r.Var.Name, r.Var.JSON)
		case r.Audio.Attr != "":
			if r.Audio.Attr == "level" { //nolint:nestif
				level, levelErr := audio.Level(ctx)
				if levelErr != nil {
					return levelErr
				}
				result = fmt.Sprintf("%d", level)
			} else {
				muted, mutedErr := audio.IsMuted(ctx)
				if mutedErr != nil {
					return mutedErr
				}
				if muted {
					result = trueStr
				} else {
					result = falseStr
				}
			}
		case r.Battery.Attr != "":
			result, err = battery.GetAttrAsString(
				ctx,
				r.Battery.Attr,
				r.Battery.Round,
				r.Battery.Nth,
			)
		case r.Arch.Attr != "":
			success(ctx, runtime.GOARCH)
			return nil
		}
		if err != nil {
			return err
		}
	}

	if result != "" {
		isVersion, segment, versionErr := isVersion(r)
		if versionErr != nil {
			return versionErr
		}

		if isVersion {
			got, versionErr := version.NewVersion(result)
			if versionErr != nil {
				return fmt.Errorf("parse value as version: %w", versionErr)
			}
			segments := got.Segments()
			result = fmt.Sprintf("%d", segments[segment])
		}
	}

	if r.Var.Name == "" && result != "" {
		ctx.Success = true
	}

	//nolint:forbidigo
	fmt.Println(sanitize(result))
	return nil
}

//nolint:cyclop
func isVersion(r *KnownCmd) (bool, uint, error) { //nolint:varnamelen
	if r.OS.Attr == attr.Version || r.CLI.Attr == attr.Version {
		switch {
		case r.OS.Major || r.CLI.Major:
			return true, 0, nil
		case r.OS.Minor || r.CLI.Minor:
			return true, 1, nil
		case r.OS.Patch || r.CLI.Patch:
			return true, 2, nil
		}
	}
	if r.OS.Major || r.OS.Minor || r.OS.Patch || r.CLI.Major || r.CLI.Minor || r.CLI.Patch {
		return false, 0, errors.New("--major, --minor and --patch can only be used with version")
	}
	return false, 0, nil
}

func runCLI(ctx *types.Context, cliName string) (string, error) {
	result, err := parser.CLIOutput(ctx, cliName)
	if err != nil {
		re := regexp.MustCompile(`executable file not found`)
		if re.MatchString(err.Error()) {
			if ctx.Debug {
				log.Printf("executable file \"%s\" not found", cliName)
			}

			ctx.Success = false
			return "", nil
		}

		return "", err
	}
	if len(result) > 0 {
		result = strings.TrimRight(result, "\n")
	}
	return result, err
}

func tabular(headers []string, rows [][]string, asMarkdown bool) string {
	// Sanitizing the rendered table instead would break lipgloss's own styling.
	for _, row := range append([][]string{headers}, rows...) {
		for i := range row {
			row[i] = sanitize(row[i])
		}
	}
	if asMarkdown {
		return markdown(headers, rows)
	}
	renderer := lipgloss.NewRenderer(os.Stdout)

	// Get terminal width, default to 80 if unavailable
	width, _, err := term.GetSize(os.Stdout.Fd())
	if err != nil || width == 0 {
		width = 80
	}

	return table.New().
		Headers(headers...).
		Rows(rows...).
		Border(lipgloss.ThickBorder()).
		BorderStyle(renderer.NewStyle().Foreground(lipgloss.Color("238"))).
		BorderRow(true).
		Width(width).
		Wrap(true).
		StyleFunc(func(_, _ int) lipgloss.Style {
			return renderer.NewStyle().Padding(0, 1)
		}).String()
}

func markdown(headers []string, rows [][]string) string {
	var buf strings.Builder

	// Replace once so only line breaks produce HTML, never a literal "<br>".
	escape := strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;",
		`\`, `\\`, "|", `\|`,
		"\r\n", "<br>", "\r", "<br>", "\n", "<br>",
	)
	writeRow := func(cells []string) {
		buf.WriteString("| ")
		for i, cell := range cells {
			if i > 0 {
				buf.WriteString(" | ")
			}
			buf.WriteString(escape.Replace(cell))
		}
		buf.WriteString(" |\n")
	}

	writeRow(headers)

	// Separator row.
	buf.WriteString("|")
	for range headers {
		buf.WriteString("---|")
	}
	buf.WriteString("\n")

	// Data rows.
	for _, row := range rows {
		writeRow(row)
	}

	return buf.String()
}

func success(ctx *types.Context, msg string) {
	fmt.Println(msg) //nolint:forbidigo
	ctx.Success = true
}

func summary(
	ctx *types.Context, attr string, nth int, asJSON, asMarkdown, showSecrets bool,
) error {
	if attr == "os" {
		return osSummary(ctx, asJSON, asMarkdown)
	}
	if attr == "battery" {
		batt, err := batterySummary(ctx, nth, asJSON, asMarkdown)
		if err != nil {
			return err
		}
		success(ctx, batt)
		return nil
	}
	if attr == "var" {
		return envSummary(ctx, asJSON, asMarkdown, showSecrets)
	}
	return fmt.Errorf("unknown attribute: %s", attr)
}

func toJSON(record any) (string, error) {
	data, err := json.MarshalIndent(record, "", "    ")
	if err != nil {
		return "", fmt.Errorf("could not marshal indented JSON (%+v): %w", record, err)
	}

	return rawControl.ReplaceAllStringFunc(string(data), func(s string) string {
		return fmt.Sprintf(`\u%04x`, []rune(s)[0])
	}), nil
}

func osSummary(ctx *types.Context, asJSON bool, asMarkdown bool) error {
	summary, err := is_os.ReleaseSummary(ctx)
	if err != nil {
		return err
	}
	if asJSON {
		result, err := toJSON(summary)
		if err != nil {
			return err
		}
		success(ctx, result)
		return nil
	}
	headers := []string{
		"Attribute",
		colValue,
	}

	rows := [][]string{
		{"name", summary.Name},
		{attr.Version, summary.Version},
	}

	if summary.VersionCodeName != "" {
		rows = append(rows, []string{"version-codename", summary.VersionCodeName})
	}
	if summary.ID != "" {
		rows = append(rows, []string{"id", summary.ID})
	}
	if summary.IDLike != "" {
		rows = append(rows, []string{"id-like", summary.IDLike})
	}
	if summary.PrettyName != "" {
		rows = append(rows, []string{"pretty-name", summary.PrettyName})
	}
	success(ctx, tabular(headers, rows, asMarkdown))
	return nil
}

func batterySummary(ctx *types.Context, nth int, asJSON bool, asMarkdown bool) (string, error) {
	summary, err := battery.Get(ctx, nth)
	if err != nil {
		return "", err
	}
	if asJSON {
		if summary.Count == 0 {
			result, err := toJSON(map[string]int{keyCount: 0})
			if err != nil {
				return "", err
			}
			return result, nil
		}
		result, err := toJSON(summary)
		if err != nil {
			return "", err
		}
		return result, nil
	}

	headers := []string{
		"Attribute",
		colValue,
	}

	var rows [][]string

	if summary.Count > 0 {
		rows = [][]string{
			{"battery-number", fmt.Sprintf("%d", summary.BatteryNumber)},
			{"charge-rate", fmt.Sprintf("%v mW", summary.ChargeRate)},
			{keyCount, fmt.Sprintf("%d", summary.Count)},
			{"current-capacity", fmt.Sprintf("%v mWh", summary.CurrentCapacity)},
			{"current-charge", fmt.Sprintf("%v %%", summary.CurrentCharge)},
			{"design-capacity", fmt.Sprintf("%v mWh", summary.DesignCapacity)},
			{"design-voltage", fmt.Sprintf("%v mWh", summary.DesignVoltage)},
			{"last-full-capacity", fmt.Sprintf("%v mWh", summary.LastFullCapacity)},
			{"state", fmt.Sprintf("%v", summary.State)},
			{"voltage", fmt.Sprintf("%v V", summary.Voltage)},
		}
	} else {
		rows = append(rows, []string{keyCount, "0"})
	}
	return tabular(headers, rows, asMarkdown), nil
}

func shouldSplitEnvVar(name string) bool {
	return name == path || name == manpath || name == xdgConfigDirs || name == xdgDataDirs
}

func envSummary(ctx *types.Context, asJSON, asMarkdown, showSecrets bool) error {
	envMap := make(map[string]any)
	rows := make([][]string, 0, len(os.Environ()))

	envVars := os.Environ()
	sort.Strings(envVars)

	for _, entry := range envVars {
		parts := strings.SplitN(entry, "=", 2)
		if len(parts) != 2 {
			continue
		}

		name, value := parts[0], parts[1]

		if !showSecrets && secretEnvName.MatchString(name) {
			value = "[REDACTED]"
		} else if shouldSplitEnvVar(name) {
			pathParts := strings.Split(value, ":")
			if asJSON {
				envMap[name] = pathParts
			} else {
				rows = append(rows, []string{name, strings.Join(pathParts, "\n")})
			}
			continue
		}

		// Handle regular environment variables
		if asJSON {
			envMap[name] = value
		} else {
			rows = append(rows, []string{name, value})
		}
	}

	if asJSON {
		result, err := toJSON(envMap)
		if err != nil {
			return err
		}
		success(ctx, result)
		return nil
	}

	// Tabular output
	headers := []string{"Name", colValue}
	success(ctx, tabular(headers, rows, asMarkdown))
	return nil
}

func getEnv(ctx *types.Context, name string, asJSON bool) (string, error) {
	value, set := os.LookupEnv(name)
	ctx.Success = set

	if !asJSON {
		return value, nil
	}

	values := []string{}

	switch {
	case set && shouldSplitEnvVar(name):
		values = strings.Split(value, ":")
	case set:
		values = append(values, value)
	default:
		values = nil
	}

	result, err := toJSON(values)
	if err != nil {
		return "", err
	}

	return result, nil
}
