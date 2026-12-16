package porkbun

import (
	"slices"
	"testing"
)

func TestRecordTypesIncludeSpecAdditions(t *testing.T) {
	t.Parallel()

	for _, want := range []string{"DS", "SMIMEA", "OPENPGPKEY"} {
		if !slices.Contains(RecordTypes, want) {
			t.Errorf("RecordTypes is missing %s", want)
		}
	}
}
