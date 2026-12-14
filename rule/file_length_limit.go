package rule

import (
	"bytes"
	"fmt"
	"go/token"
	"strings"

	"github.com/mgechev/revive/lint"
)

const (
	defaultFileLengthLimit               = 0     // thus the rule is disabled
	defaultFileLengthLimitSkipComments   = false // thus comment lines are counted
	defaultFileLengthLimitSkipBlankLines = false // thus blank lines are counted
)

// FileLengthLimitRule lints the number of lines in a file.
type FileLengthLimitRule struct {
	// max is the maximum number of lines allowed in a file. 0 means the rule is disabled.
	max int
	// skipComments indicates whether to skip comment lines when counting lines.
	skipComments bool
	// skipBlankLines indicates whether to skip blank lines when counting lines.
	skipBlankLines bool
}

// Apply applies the rule to given file.
func (r *FileLengthLimitRule) Apply(file *lint.File, _ lint.Arguments) []lint.Failure {
	if r.max <= 0 {
		// when max is negative or 0 the rule is disabled
		return nil
	}

	counts := r.countLines(file)

	if counts.counted <= r.max {
		return nil
	}

	return []lint.Failure{
		{
			Category:   lint.FailureCategoryStyle,
			Confidence: 1,
			Position: lint.FailurePosition{
				Start: token.Position{
					Filename: file.Name,
					Line:     counts.total,
				},
			},
			Failure: fmt.Sprintf("file length is %d lines, which exceeds the limit of %d", counts.counted, r.max),
		},
	}
}

type fileLineCounts struct {
	total   int
	counted int
}

func (r *FileLengthLimitRule) countLines(file *lint.File) fileLineCounts {
	content := file.Content()
	if !r.skipComments {
		all, counted := 0, 0
		for line := range bytes.Lines(content) {
			all++
			if !r.skipBlankLines || len(bytes.TrimSpace(line)) > 0 {
				counted++
			}
		}
		return fileLineCounts{total: all, counted: counted}
	}

	excluded := map[int]struct{}{}
	markCommentLines(content, file, excluded)

	all := 0
	for line := range bytes.Lines(content) {
		all++
		if r.skipBlankLines && len(bytes.TrimSpace(line)) == 0 {
			excluded[all] = struct{}{}
		}
	}

	return fileLineCounts{total: all, counted: all - len(excluded)}
}

// markCommentLines records 1-based physical line numbers covered by comments.
// Using byte offsets and counting newlines in comment.Text avoids line-directive
// adjustments (//line, /*line*/) and CRLF end-position drift.
func markCommentLines(content []byte, file *lint.File, excluded map[int]struct{}) {
	prevOffset := 0
	prevLine := 1
	for _, cg := range file.AST.Comments {
		for _, comment := range cg.List {
			offset := file.ToPosition(comment.Pos()).Offset
			if offset < 0 || offset > len(content) {
				continue
			}
			if offset < prevOffset {
				prevOffset = 0
				prevLine = 1
			}
			start := prevLine + bytes.Count(content[prevOffset:offset], []byte{'\n'})
			prevOffset = offset
			prevLine = start

			end := start + strings.Count(comment.Text, "\n")
			for line := start; line <= end; line++ {
				excluded[line] = struct{}{}
			}
		}
	}
}

var _ lint.ConfigurableRule = (*FileLengthLimitRule)(nil)

// Configure validates the rule configuration, and configures the rule accordingly.
//
// Configuration implements the [lint.ConfigurableRule] interface.
func (r *FileLengthLimitRule) Configure(arguments lint.Arguments) error {
	r.max = defaultFileLengthLimit
	r.skipComments = defaultFileLengthLimitSkipComments
	r.skipBlankLines = defaultFileLengthLimitSkipBlankLines

	if len(arguments) < 1 {
		return nil // use default
	}

	argKV, ok := arguments[0].(map[string]any)
	if !ok {
		return fmt.Errorf(`invalid argument to the "file-length-limit" rule. Expecting a k,v map, got %T`, arguments[0])
	}
	for k, v := range argKV {
		switch {
		case isRuleOption(k, "max"):
			maxLines, ok := v.(int64)
			if !ok || maxLines < 0 {
				return fmt.Errorf(`invalid configuration value for max lines in "file-length-limit" rule; need positive int64 but got %T`, v)
			}
			r.max = int(maxLines)
		case isRuleOption(k, "skipComments"):
			skipComments, ok := v.(bool)
			if !ok {
				return fmt.Errorf(`invalid configuration value for skip comments in "file-length-limit" rule; need bool but got %T`, v)
			}
			r.skipComments = skipComments
		case isRuleOption(k, "skipBlankLines"):
			skipBlankLines, ok := v.(bool)
			if !ok {
				return fmt.Errorf(`invalid configuration value for skip blank lines in "file-length-limit" rule; need bool but got %T`, v)
			}
			r.skipBlankLines = skipBlankLines
		}
	}
	return nil
}

// Name returns the rule name.
func (*FileLengthLimitRule) Name() string {
	return "file-length-limit"
}
