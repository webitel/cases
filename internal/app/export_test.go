package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"google.golang.org/grpc/codes"

	"github.com/webitel/cases/api/cases"
	"github.com/webitel/cases/auth"
	"github.com/webitel/cases/internal/errors"
	"github.com/webitel/cases/internal/server/interceptor"
)

const utf8BOM = "\xEF\xBB\xBF"

func TestEscapeFormula(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "empty", in: "", want: ""},
		{name: "plain text", in: "a=1+1", want: "a=1+1"},
		{name: "non latin text", in: "тест", want: "тест"},
		{name: "equals", in: "=1+1", want: "'=1+1"},
		{name: "plus", in: "+1+1", want: "'+1+1"},
		{name: "minus", in: "-1+1", want: "'-1+1"},
		{name: "at", in: "@SUM(1)", want: "'@SUM(1)"},
		{name: "tab", in: "\t=1", want: "'\t=1"},
		{name: "carriage return", in: "\r=1", want: "'\r=1"},
		{name: "line feed", in: "\n=1", want: "'\n=1"},
		{name: "sign only", in: "-", want: "'-"},
		{name: "phone", in: "+380000000000", want: "+380000000000"},
		{name: "negative integer", in: "-15", want: "-15"},
		{name: "negative decimal", in: "-1.5", want: "-1.5"},
		{name: "negative decimal with comma", in: "-1,5", want: "-1,5"},
		{name: "number with trailing line", in: "-1\n=1", want: "'-1\n=1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, escapeFormula(tt.in))
		})
	}
}

func TestCSVEscaper(t *testing.T) {
	tests := []struct {
		name      string
		separator string
		in        string
		want      string
	}{
		{name: "plain text", separator: ",", in: "a, b; c", want: "a, b; c"},
		{name: "cell start", separator: ",", in: "=1+1", want: "'=1+1"},
		{name: "after separator", separator: ",", in: "a,=1+1", want: "a,'=1+1"},
		{name: "after other delimiter", separator: ",", in: "a;=1+1", want: "a;'=1+1"},
		{name: "comma with other separator", separator: ";", in: "a,=1+1", want: "a,'=1+1"},
		{name: "after tab", separator: ",", in: "a\t=1", want: "a\t'=1"},
		{name: "after carriage return", separator: ",", in: "a\r=1", want: "a\r'=1"},
		{name: "several quotes", separator: ",", in: `a,""=1+1`, want: `a,'""=1+1`},
		{name: "after word separator", separator: "coma", in: "acoma=1+1", want: "acoma'=1+1"},
		{name: "separator with regexp syntax", separator: "|", in: "a|=1+1", want: "a|'=1+1"},
		{name: "after line break", separator: ",", in: "a\r\n@b\n\nc", want: "a\r\n'@b\n\nc"},
		{name: "quoted cell", separator: ",", in: `a,"=1+1"`, want: `a,'"=1+1"`},
		{name: "quoted cell start", separator: ",", in: `"=1+1"`, want: `'"=1+1"`},
		{name: "leading tab", separator: ",", in: "\t=1", want: "'\t'=1"},
		{name: "phone", separator: ",", in: "+380000000000,-5", want: "'+380000000000,-5"},
		{name: "no separator, cell start", in: "=1+1", want: "'=1+1"},
		{name: "no separator, after locale delimiter", in: "a;=1+1", want: "a;'=1+1"},
		{name: "no separator, after line break", in: "a\n=1+1", want: "a\n'=1+1"},
		{name: "no separator, after tab", in: "a\t=1", want: "a\t'=1"},
		{name: "no separator, after carriage return", in: "a\r=1", want: "a\r'=1"},
		{name: "no separator, comma is quoted", in: `{"a":[1,-5]}`, want: `{"a":[1,-5]}`},
		{name: "single phone", separator: ",", in: "+380000000000", want: "+380000000000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, newCSVEscaper(tt.separator)(tt.in))
		})
	}
}

type exportAuther struct {
	auth.Auther
}

func (exportAuther) HasPermission(string) bool { return true }

type exportStream struct {
	cases.Cases_ExportCasesServer
}

func (exportStream) Context() context.Context {
	//nolint:staticcheck // the auth interceptor stores the session under a plain string key
	return context.WithValue(context.Background(), interceptor.SessionHeader, exportAuther{})
}

func TestExportCasesRejectsFormulaSeparator(t *testing.T) {
	for _, separator := range []string{"=", "+", "-", "@", ";="} {
		req := &cases.ExportCasesRequest{Format: "csv", Separator: separator}

		err := new(CaseService).ExportCases(req, exportStream{})
		require.Equal(t, codes.InvalidArgument, errors.Code(err), "separator %q", separator)
	}
}

func TestGenerateCSVChunkEscapesFormulas(t *testing.T) {
	headers := []string{"subject", "=header"}
	rows := [][]string{{"=1+1", "a;b"}, {"-5", "text"}}

	for _, separator := range []string{"", ",", ";"} {
		t.Run("separator "+separator, func(t *testing.T) {
			got, err := generateCSVChunk(headers, rows, 1, separator)
			require.NoError(t, err)

			sep := separator
			if sep == "" {
				sep = ","
			}

			want := utf8BOM + strings.Join([]string{
				"subject" + sep + "'=header",
				"'=1+1" + sep + "a;b",
				"-5" + sep + "text",
				"",
			}, "\n")
			require.Equal(t, want, string(got))
		})
	}

	require.Equal(t, "=1+1", rows[0][0], "source rows must stay untouched")
}

func TestGenerateXLSXEscapesFormulas(t *testing.T) {
	data, err := generateXLSXStreamWriter([]string{"subject", "=header"}, [][]string{{"=1+1", "-5"}})
	require.NoError(t, err)

	f, err := excelize.OpenReader(bytes.NewReader(data))
	require.NoError(t, err)
	t.Cleanup(func() { _ = f.Close() })

	rows, err := f.GetRows(f.GetSheetName(0))
	require.NoError(t, err)
	require.Equal(t, [][]string{{"subject", "'=header"}, {"'=1+1", "-5"}}, rows)
}
