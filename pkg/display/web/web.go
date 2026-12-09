package web

import (
	"bytes"
	"fmt"
	"html"
	"html/template"
	"io"
	"regexp"
	"strings"

	"github.com/moov-io/ach"
	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/moov-io/ach/cmd/achcli/describe"
	"github.com/moov-io/ach/cmd/achcli/describe/mask"
)

const codeMark = '\x00'

var codeMarkPattern = regexp.MustCompile("\x00([^\x00]+)\x00")

func Contents(w io.Writer, cfg *service.DisplayConfig, file *filelist.File) error {
	if file == nil || file.Document == nil {
		return nil
	}
	if format(cfg) != "human-readable" {
		return nil
	}

	switch doc := file.Document.(type) {
	case *filelist.ACHFile:
		return File(w, cfg, doc.File)
	case filelist.HumanWriter:
		var buf bytes.Buffer
		if err := doc.WriteHuman(&buf); err != nil {
			return err
		}
		_, err := io.WriteString(w, html.EscapeString(buf.String()))
		return err
	}
	return nil
}

func File(w io.Writer, cfg *service.DisplayConfig, file *ach.File) error {
	if format(cfg) == "human-readable" {
		return achcliDescribe(w, cfg.Masking, file)
	}
	return nil
}

func format(cfg *service.DisplayConfig) string {
	if cfg == nil || cfg.Format == "" {
		return "human-readable"
	}
	return strings.ToLower(cfg.Format)
}

func achcliDescribe(w io.Writer, cfg service.MaskingConfig, file *ach.File) error {
	var buf bytes.Buffer
	describe.File(&buf, file, &describe.Opts{
		Options: mask.Options{
			MaskAccountNumbers: cfg.AccountNumbers,
			MaskCorrectedData:  cfg.CorrectedData,
			MaskNames:          cfg.Names,
		},
		PrettyAmounts: cfg.PrettyAmounts,
		CodeFormatter: markCode,
	})
	_, err := io.WriteString(w, string(RenderDescribedHTML(buf.String())))
	return err
}

func markCode(code string) string {
	return string(codeMark) + code + string(codeMark)
}

// RenderDescribedHTML HTML-escapes describe output and turns marked return and
// correction codes into hoverable spans. The rest of the text is escaped so
// formatter markup is the only HTML.
func RenderDescribedHTML(plain string) template.HTML {
	escaped := html.EscapeString(plain)
	//nolint:gosec // G203: describe text is escaped before code spans are inserted
	return template.HTML(codeMarkPattern.ReplaceAllStringFunc(escaped, func(match string) string {
		parts := codeMarkPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return match
		}
		return codeSpan(parts[1])
	}))
}

func codeSpan(code string) string {
	return fmt.Sprintf(`<span class="ach-code" title="%s">%s</span>`, html.EscapeString(codeTitle(code)), html.EscapeString(code))
}

func codeTitle(code string) string {
	if rc := ach.LookupReturnCode(code); rc != nil {
		return joinReason(rc.Reason, rc.Description)
	}
	if cc := ach.LookupChangeCode(code); cc != nil {
		return joinReason(cc.Reason, cc.Description)
	}
	return "Unknown ACH code"
}

func joinReason(reason, description string) string {
	switch {
	case reason != "" && description != "":
		return reason + ": " + description
	case reason != "":
		return reason
	default:
		return description
	}
}
