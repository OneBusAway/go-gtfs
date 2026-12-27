package gtfs

import (
	"testing"
)

func TestSelectAlertTranslation(t *testing.T) {
	texts := []AlertText{{Text: "English", Language: "en"}, {Text: "Français", Language: "fr"}, {Text: "Default"}}
	for _, c := range []struct {
		prefs []string
		want  string
	}{
		{[]string{"FR", "en"}, "Français"},
		{[]string{"fr-CA", "en"}, "Français"},
		{[]string{"FR-CA-u-HC-h23", "en"}, "Français"},
		{[]string{"de", "en"}, "English"},
		{[]string{"de"}, "Default"},
	} {
		if got, ok := SelectAlertText(texts, c.prefs...); !ok || got.Text != c.want {
			t.Errorf("prefs %v: got %v, %t, want %s", c.prefs, got, ok, c.want)
		}
	}
	if got, ok := SelectAlertText(texts[:2], "de"); !ok || got.Text != "English" {
		t.Errorf("first translation: %v, %t", got, ok)
	}
	if _, ok := SelectAlertText(nil, "fr"); ok {
		t.Error("empty list reported a match")
	}
}
