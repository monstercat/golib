package logger

import (
	"encoding/json"
	"reflect"
	"testing"

	"cloud.google.com/go/logging"
)

// captureGoogleLogger keeps the entries a Google logger hands on.
type captureGoogleLogger struct {
	entries []logging.Entry
}

func (c *captureGoogleLogger) Log(entry logging.Entry) {
	c.entries = append(c.entries, entry)
}

// TestGoogleLog_ContextKeyedByName logs through Google alone, with no other
// logger touching the entry first, and checks the payload it sends: the log,
// and every named context under its name.
func TestGoogleLog_ContextKeyedByName(t *testing.T) {
	capture := &captureGoogleLogger{}
	var l Logger = &Google{Logger: capture}
	l = &Contextual{Logger: l, Context: NewContext("Machine", map[string]interface{}{
		"Environment": "test",
	})}
	l = &Contextual{Logger: l, Context: NewContext("ServeHTTP", map[string]interface{}{
		"Path": "/releases",
	})}
	l.Log(SeverityNotice, "test log")

	if len(capture.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(capture.entries))
	}
	// The Cloud Logging client turns a payload into JSON the same way.
	b, err := json.Marshal(capture.entries[0].Payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	var got map[string]interface{}
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	want := map[string]interface{}{
		"Log": "test log",
		"Context": map[string]interface{}{
			"Machine":   map[string]interface{}{"Environment": "test"},
			"ServeHTTP": map[string]interface{}{"Path": "/releases"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("payload:\n got %s\nwant %v", b, want)
	}
}
