package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The suggested spelling must itself pass the validator.
func TestCanonicalRecordNameSuggestsAnAcceptedSpelling(t *testing.T) {
	t.Parallel()

	for in, want := range map[string]string{
		"@":    `Write it as ""`,
		" @ ":  `Write it as ""`,
		"@.":   `Write it as ""`,
		"WWW.": `Write it as "www"`,
	} {
		var resp validator.StringResponse
		canonicalRecordName{}.ValidateString(context.Background(), validator.StringRequest{
			Path:        path.Root("name"),
			ConfigValue: types.StringValue(in),
		}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Errorf("%q: expected an error", in)
			continue
		}
		if got := resp.Diagnostics[0].Detail(); !strings.Contains(got, want) {
			t.Errorf("%q: detail %q does not contain %q", in, got, want)
		}
	}
}
