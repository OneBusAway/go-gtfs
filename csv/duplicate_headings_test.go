package csv

import (
	"io"
	"strings"
	"testing"

	"github.com/OneBusAway/go-gtfs/constants"
)

func TestRejectDuplicateHeaders(t *testing.T) {
	input := io.NopCloser(strings.NewReader("stop_id, stop_id ,stop_name\nA,B,Platform\n"))
	file, err := New(constants.StopsFile, input)
	if file != nil {
		_ = file.Close()
	}
	if err == nil || !strings.Contains(err.Error(), "duplicate column") {
		t.Fatalf("want a duplicate stop_id error, got %v", err)
	}
}
