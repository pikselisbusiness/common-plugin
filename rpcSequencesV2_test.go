package shared

import (
	"errors"
	"testing"

	v2 "github.com/pikselisbusiness/common-plugin/v2"
)

type sequenceProbe struct {
	API
	context RequestContext
	table   string
	column  string
}

func (h *sequenceProbe) NextPluginSequenceId(context RequestContext, table string, column string) (int64, error) {
	h.context, h.table, h.column = context, table, column
	if table == "other_rows" {
		return 0, errors.New("sequenceTableNotOwned")
	}
	return 42, nil
}

func TestSequencesV2RoundTrip(t *testing.T) {
	host := &sequenceProbe{}
	sequences := featureReadClient(t, host).V2().Sequences()

	nextId, err := sequences.NextId(RequestContext{OrganizationId: 7}, "example_rows", "row_id")
	if err != nil || nextId != 42 {
		t.Fatalf("next id %d %v", nextId, err)
	}
	if host.context.OrganizationId != 7 || host.table != "example_rows" || host.column != "row_id" {
		t.Fatalf("arguments lost: %+v", host)
	}
	if nextId, err := sequences.NextId(RequestContext{OrganizationId: 7}, "other_rows", "row_id"); err == nil || err.Error() != "sequenceTableNotOwned" || nextId != 0 {
		t.Fatalf("refusal lost: %d %v", nextId, err)
	}
}

// A host without the method answers ErrUnsupported instead of failing the call.
func TestSequencesV2Unsupported(t *testing.T) {
	sequences := featureReadClient(t, &unsupportedFeatureProbe{}).V2().Sequences()
	if _, err := sequences.NextId(RequestContext{}, "example_rows", "row_id"); err == nil || err.Error() != v2.ErrUnsupported.Error() {
		t.Fatalf("want unsupported, got %v", err)
	}
}
