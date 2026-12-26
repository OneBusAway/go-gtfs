package gtfs

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/OneBusAway/go-gtfs/csv"
	"github.com/OneBusAway/go-gtfs/warnings"
)

// Translation is one row of translations.txt: the translation of one field
// into one language. It selects what it translates either by RecordId (and,
// for stop_times, RecordSubId, the stop_sequence) or by FieldValue, the
// field's exact original value. Rows for feed_info set neither.
//
// The IDs are kept as strings, since a row may refer to a table this package
// does not read. Use a Translator to look translations up.
type Translation struct {
	TableName   string
	FieldName   string
	Language    string
	Translation string
	RecordId    string
	RecordSubId string
	FieldValue  string
}

// parseTranslations reads translations.txt. A row is skipped with a warning
// if a required value is missing or it does not select its record in exactly
// one of the ways GTFS allows. Every value is interned: a large feed repeats
// most of them across many rows, such as one headsign for each trip using it.
func parseTranslations(csv *csv.File) ([]Translation, []warnings.StaticWarning) {
	tableNameColumn := csv.RequiredColumn("table_name")
	fieldNameColumn := csv.RequiredColumn("field_name")
	languageColumn := csv.RequiredColumn("language")
	translationColumn := csv.RequiredColumn("translation")
	recordIDColumn := csv.OptionalColumn("record_id")
	recordSubIDColumn := csv.OptionalColumn("record_sub_id")
	fieldValueColumn := csv.OptionalColumn("field_value")

	if w := checkForMissingColumns(csv); len(w) > 0 {
		return nil, w
	}

	var translations []Translation
	var w []warnings.StaticWarning
	values := stringInterner{}
	seen := make(map[translationKey]bool)
	for csv.NextRow() {
		t := Translation{
			TableName:   tableNameColumn.Read(),
			FieldName:   fieldNameColumn.Read(),
			Language:    languageColumn.Read(),
			Translation: translationColumn.Read(),
			RecordId:    recordIDColumn.Read(),
			RecordSubId: recordSubIDColumn.Read(),
			FieldValue:  fieldValueColumn.Read(),
		}
		var reason string
		switch missingKeys := csv.MissingRowKeys(); {
		case len(missingKeys) > 0:
			reason = fmt.Sprintf("missing values %s", missingKeys)
		case t.TableName == "feed_info":
			if t.RecordId != "" || t.RecordSubId != "" || t.FieldValue != "" {
				reason = "feed_info rows cannot set record_id, record_sub_id or field_value"
			}
		case t.RecordId != "" && t.FieldValue != "":
			reason = "record_id and field_value are both set"
		case t.RecordId == "" && t.FieldValue == "":
			reason = "neither record_id nor field_value is set"
		case t.FieldValue != "" && t.RecordSubId != "":
			reason = "record_sub_id is set with field_value"
		case t.TableName == "stop_times" && t.RecordId != "" && t.RecordSubId == "":
			reason = "stop_times record_id needs a record_sub_id"
		}
		if reason != "" {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TranslationInvalid{Reason: reason}))
			continue
		}
		key := translationKey{
			table: t.TableName, field: t.FieldName, language: strings.ToLower(t.Language), recordID: t.RecordId,
			recordSubID: translationRecordSubID(t.TableName, t.RecordSubId), value: t.FieldValue,
		}
		if seen[key] {
			w = append(w, warnings.NewStaticWarning(csv, warnings.TranslationInvalid{Reason: "duplicate translation selector"}))
			continue
		}
		seen[key] = true
		for _, f := range []*string{&t.TableName, &t.FieldName, &t.Language, &t.Translation, &t.RecordId, &t.RecordSubId, &t.FieldValue} {
			*f = values.intern(*f)
		}
		translations = append(translations, t)
	}
	// Drop the slack append left, which on a large file is many megabytes.
	return slices.Clone(translations), w
}

// Translator looks up translations by the record and value they apply to.
type Translator struct {
	translations map[translationKey]string
}

// translationKey selects by record IDs, or by a non-empty value with empty
// IDs, so the two kinds of key never collide.
type translationKey struct {
	table, field, language       string
	recordID, recordSubID, value string
}

// NewTranslator indexes translations for lookup. If two translations select
// the same record or value, the first is used.
func NewTranslator(translations []Translation) *Translator {
	t := &Translator{translations: make(map[translationKey]string, len(translations))}
	for _, tr := range translations {
		key := translationKey{table: tr.TableName, field: tr.FieldName, language: strings.ToLower(tr.Language)}
		if tr.FieldValue != "" {
			key.value = tr.FieldValue
		} else {
			key.recordID = tr.RecordId
			key.recordSubID = translationRecordSubID(tr.TableName, tr.RecordSubId)
		}
		if _, ok := t.translations[key]; !ok {
			t.translations[key] = tr.Translation
		}
	}
	return t
}

// translationRecordSubID normalizes the numeric stop_sequence on both sides
// of a lookup. Record keys for other tables retain their original spelling.
func translationRecordSubID(table, subID string) string {
	if table == "stop_times" {
		if sequence, err := strconv.Atoi(strings.TrimSpace(subID)); err == nil && sequence >= 0 {
			return strconv.Itoa(sequence)
		}
	}
	return subID
}

// TranslationLookup names the field of one record to translate.
type TranslationLookup struct {
	TableName string
	FieldName string
	Language  string
	// RecordId and RecordSubId identify the record as translations.txt
	// does: for stop_times, the trip_id and stop_sequence; for feed_info,
	// both empty.
	RecordId    string
	RecordSubId string
	// FieldValue is the field's original value, for translations that
	// select by value.
	FieldValue string
}

// Translate returns the translation that applies to the field in q. A
// translation selected by record ID takes precedence over one selected by
// value. BCP 47 language tags are matched case-insensitively.
func (t *Translator) Translate(q TranslationLookup) (string, bool) {
	language := strings.ToLower(q.Language)
	key := translationKey{table: q.TableName, field: q.FieldName, language: language, recordID: q.RecordId, recordSubID: translationRecordSubID(q.TableName, q.RecordSubId)}
	if s, ok := t.translations[key]; ok {
		return s, true
	}
	if q.FieldValue == "" {
		return "", false
	}
	s, ok := t.translations[translationKey{table: q.TableName, field: q.FieldName, language: language, value: q.FieldValue}]
	return s, ok
}

// TranslatePreferred looks for a translation in the requested BCP 47
// languages, in order. Each preference tries the exact tag, then less
// specific forms such as fr for fr-CA. If none match, it tries q.Language
// as an exact default. Record and value selection follow Translate.
func (t *Translator) TranslatePreferred(q TranslationLookup, preferences ...string) (string, bool) {
	request := q
	for _, preference := range preferences {
		for tag := range languageTagFallbacks(preference) {
			request.Language = tag
			if translated, ok := t.Translate(request); ok {
				return translated, true
			}
		}
	}
	return t.Translate(q)
}

// BoardingHeadsign returns the destination displayed at a particular stop
// time of this trip, in the requested language when available. Pass nil for
// translator to use the source text.
func (trip ScheduledTrip) BoardingHeadsign(stop ScheduledStopTime, translator *Translator, language string) string {
	lookup := TranslationLookup{TableName: "trips", FieldName: "trip_headsign", Language: language, RecordId: trip.ID, FieldValue: trip.Headsign}
	if stop.Headsign != "" {
		lookup.TableName = "stop_times"
		lookup.FieldName = "stop_headsign"
		lookup.RecordSubId = strconv.Itoa(stop.StopSequence)
		lookup.FieldValue = stop.Headsign
	}
	if translator != nil {
		if text, ok := translator.Translate(lookup); ok {
			return text
		}
	}
	return lookup.FieldValue
}
