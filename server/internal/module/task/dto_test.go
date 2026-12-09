package task

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestEmptyBoardHasEveryColumnWithNoCards(t *testing.T) {
	b := newBoardResponse(nil)
	keys := make([]string, len(b.Columns))
	for i, c := range b.Columns {
		keys[i] = c.Key
	}
	if !slices.Equal(keys, columns) {
		t.Errorf("columns = %v, want %v", keys, columns)
	}
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	// An empty column is [], never null, so the web app can map over it.
	if n := strings.Count(string(raw), `"cards":[]`); n != len(columns) {
		t.Errorf("empty card lists = %d, want %d: %s", n, len(columns), raw)
	}
}
