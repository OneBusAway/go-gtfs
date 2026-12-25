package gtfs

import (
	"testing"
)

func TestDuplicateTranslationSelectors(t *testing.T) {
	out := parseTranslationsFeed(t, "table_name,field_name,language,translation,record_id",
		"stops,stop_name,fr,Gare,stop_1", "stops,stop_name,fr,Quai,stop_1", "stops,stop_name,en,Station,stop_1")
	got, ok := NewTranslator(out.Translations).Translate(TranslationLookup{TableName: "stops", FieldName: "stop_name", Language: "fr", RecordId: "stop_1"})
	if len(out.Translations) != 2 || len(out.Warnings) != 1 || !ok || got != "Gare" {
		t.Fatalf("want first French value plus English and one warning, got %q, rows=%v, warnings=%v", got, out.Translations, out.Warnings)
	}
}
