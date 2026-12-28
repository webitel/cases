package app

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"

	"github.com/webitel/webitel-go-kit/pkg/etag"

	"github.com/webitel/cases/api/cases"
	"github.com/webitel/cases/auth"
	"github.com/webitel/cases/internal/errors"
	"github.com/webitel/cases/internal/model"
	"github.com/webitel/cases/internal/model/options"
	"github.com/webitel/cases/internal/store"
)

func TestValidateLinkURL(t *testing.T) {
	const base = "https://example.com/"

	tests := []struct {
		name  string
		url   string
		valid bool
	}{
		{name: "https", url: "https://example.com/path?q=1#top", valid: true},
		{name: "http with port", url: "http://example.com:8080", valid: true},
		{name: "ftp", url: "ftp://files.example.com/report.pdf", valid: true},
		{name: "upper case scheme", url: "HTTPS://example.com", valid: true},
		{name: "ipv6 host", url: "http://[::1]:8080/", valid: true},
		{name: "longest allowed", url: base + strings.Repeat("a", maxLinkURLLength-len(base)), valid: true},
		{name: "one byte too long", url: base + strings.Repeat("a", maxLinkURLLength-len(base)+1)},
		{name: "empty", url: ""},
		{name: "javascript", url: "javascript:void(0)"},
		{name: "mixed case javascript", url: "JaVaScRiPt:void(0)"},
		{name: "javascript with authority", url: "javascript://example.com/%0Avoid(0)"},
		{name: "leading space", url: " javascript:void(0)"},
		{name: "control character in scheme", url: "java\tscript:void(0)"},
		{name: "data", url: "data:text/html,test"},
		{name: "vbscript", url: "vbscript:test"},
		{name: "file", url: "file:///tmp/test"},
		{name: "scheme relative", url: "//example.com"},
		{name: "no scheme", url: "example.com/path"},
		{name: "no host", url: "https:///path"},
		{name: "port without host", url: "https://:443/path"},
		{name: "opaque", url: "https:example.com"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLinkURL(tt.url)
			if tt.valid {
				require.NoError(t, err)

				return
			}

			require.Equal(t, codes.InvalidArgument, errors.Code(err))
		})
	}
}

type linkCreateOptions struct {
	options.Creator
}

func (linkCreateOptions) GetParentID() int64 { return 1 }

func TestCreateCaseLinkRejectsURLScheme(t *testing.T) {
	_, err := new(App).CreateCaseLink(linkCreateOptions{}, &model.CaseLink{Url: "javascript:void(0)"})
	require.Equal(t, codes.InvalidArgument, errors.Code(err))
}

type linkUpdateOptions struct {
	options.Updator

	mask []string
}

func (linkUpdateOptions) GetEtags() []*etag.Tid { return []*etag.Tid{{}} }
func (linkUpdateOptions) GetParentID() int64    { return 1 }
func (o linkUpdateOptions) GetMask() []string   { return o.mask }

func TestUpdateCaseLinkRejectsURLScheme(t *testing.T) {
	opts := linkUpdateOptions{mask: []string{"name", "url"}}

	_, err := new(App).UpdateCaseLink(opts, &model.CaseLink{Url: "javascript:void(0)"})
	require.Equal(t, codes.InvalidArgument, errors.Code(err))
}

type rbacAuther struct {
	auth.Auther
}

func (rbacAuther) IsRbacCheckRequired(string, auth.AccessMode) bool { return true }

func (linkUpdateOptions) GetAuthOpts() auth.Auther { return rbacAuther{} }

type denyingStore struct {
	store.Store
	store.CaseStore
}

func (s denyingStore) Case() store.CaseStore { return s }

func (denyingStore) CheckRbacAccess(context.Context, auth.Auther, auth.AccessMode, int64) (bool, error) {
	return false, nil
}

func TestUpdateCaseLinkIgnoresURLOutsideMask(t *testing.T) {
	opts := linkUpdateOptions{mask: []string{"name"}}

	_, err := (&App{Store: denyingStore{}}).UpdateCaseLink(opts, &model.CaseLink{})
	require.Equal(t, codes.PermissionDenied, errors.Code(err), "must get past the url check to the access check")
}

func TestCreateCaseLinkRequiresInput(t *testing.T) {
	_, err := new(App).CreateCaseLink(linkCreateOptions{}, nil)
	require.Equal(t, codes.InvalidArgument, errors.Code(err))
}

func TestValidateCreateInputRejectsLinkURLScheme(t *testing.T) {
	input := &cases.InputCreateCase{
		Subject:  "subject",
		Source:   &cases.Lookup{Id: 1},
		Service:  &cases.Lookup{Id: 1},
		Reporter: &cases.Lookup{Id: 1},
		Links: []*cases.InputCaseLink{
			{Url: "https://example.com"},
			{Url: "javascript:void(0)"},
		},
	}

	err := new(CaseService).ValidateCreateInput(context.Background(), input)
	require.Equal(t, codes.InvalidArgument, errors.Code(err))
	require.ErrorContains(t, err, "link url")
}
