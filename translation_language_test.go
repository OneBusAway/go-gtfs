package gtfs

import "testing"

func TestTranslatePreferred(t *testing.T) {
	feed := parseTranslationsFeed(t,
		translationsHeader,
		"stops,stop_name,en,Central,S1,,",
		"stops,stop_name,fr,Central en français,S1,,",
		"stops,stop_name,fr,Central par valeur,,,Central source",
		"stops,stop_name,fr-CA,Gare centrale,S1,,",
		"stops,stop_name,zh-Hant,中央車站,S1,,",
		"stops,stop_name,zh-Hans,中央车站,S1,,",
		"stops,stop_name,fr-CA-u,Extension incomplète,S1,,",
	)
	translator := NewTranslator(feed.Translations)
	lookup := TranslationLookup{TableName: "stops", FieldName: "stop_name", Language: "en", RecordId: "S1", FieldValue: "Central source"}
	for _, test := range []struct {
		name  string
		prefs []string
		want  string
	}{
		{"exact tag over general", []string{"fr-ca"}, "Gare centrale"},
		{"request order over specificity", []string{"fr-FR", "fr-CA", "en"}, "Central en français"},
		{"record precedence after fallback", []string{"fr-BE"}, "Central en français"},
		{"preserve script before falling back", []string{"zh-Hant-TW"}, "中央車站"},
		{"skip a bare extension", []string{"fr-CA-u-hc-h23"}, "Gare centrale"},
		{"explicit default on no match", []string{"de-AT", "it"}, "Central"},
		{"explicit default with no preferences", nil, "Central"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got, ok := translator.TranslatePreferred(lookup, test.prefs...); !ok || got != test.want {
				t.Fatalf("got %q, %v, want %q", got, ok, test.want)
			}
		})
	}
	lookup.RecordId = "missing"
	if got, ok := translator.TranslatePreferred(lookup, "fr-BE"); !ok || got != "Central par valeur" {
		t.Fatalf("value-based fallback = %q, %v", got, ok)
	}
	if _, ok := translator.TranslatePreferred(lookup, "zh-Hant-TW"); ok {
		t.Fatal("an unrelated field matched")
	}
}
