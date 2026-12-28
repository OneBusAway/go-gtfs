package main

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/csv"
	"github.com/urfave/cli/v2"
)

type stopDiff struct {
	Added          []string      `json:"added_stops"`
	Removed        []string      `json:"removed_stops"`
	Changed        []changedStop `json:"changed_stops"`
	BeforeWarnings int           `json:"before_warnings"`
	AfterWarnings  int           `json:"after_warnings"`
}

type changedStop struct {
	ID     string   `json:"stop_id"`
	Fields []string `json:"fields"`
}

func stopDiffCommand() *cli.Command {
	return &cli.Command{
		Name:      "diff-stops",
		Usage:     "compare stops and station hierarchy in two GTFS feeds",
		ArgsUsage: "before.zip after.zip",
		Action: func(ctx *cli.Context) error {
			if ctx.Args().Len() != 2 {
				return fmt.Errorf("diff-stops requires a before and after GTFS ZIP")
			}
			before, err := readStopDiffFeed(ctx.Args().Get(0))
			if err != nil {
				return fmt.Errorf("before feed: %w", err)
			}
			after, err := readStopDiffFeed(ctx.Args().Get(1))
			if err != nil {
				return fmt.Errorf("after feed: %w", err)
			}
			encoder := json.NewEncoder(ctx.App.Writer)
			encoder.SetIndent("", "  ")
			return encoder.Encode(compareStops(before, after))
		},
	}
}

type stopDiffFeed struct {
	*gtfs.Static
	references map[string]stopReferences
}

type stopReferences struct {
	parent string
	level  string
}

func readStopDiffFeed(path string) (stopDiffFeed, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return stopDiffFeed{}, err
	}
	references, err := readStopReferences(data)
	if err != nil {
		return stopDiffFeed{}, err
	}
	feed, err := gtfs.ParseStatic(data, gtfs.ParseStaticOptions{SkipShapes: true, StopTimes: gtfs.StopTimesNone})
	if err != nil {
		return stopDiffFeed{}, fmt.Errorf("failed to parse GTFS static data: %w", err)
	}
	return stopDiffFeed{Static: feed, references: references}, nil
}

func readStopReferences(data []byte) (map[string]stopReferences, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	// Match ParseStatic's choice of the last zip entry with this name.
	for _, entry := range slices.Backward(archive.File) {
		if entry.Name == string(constants.StopsFile) {
			// ParseStatic accepts a missing or empty stop table in a Flex feed.
			if entry.UncompressedSize64 == 0 {
				break
			}
			refs, err := parseStopReferences(entry)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", entry.Name, err)
			}
			return refs, nil
		}
	}
	return nil, nil
}

func parseStopReferences(entry *zip.File) (map[string]stopReferences, error) {
	stream, err := entry.Open()
	if err != nil {
		return nil, err
	}
	file, err := csv.New(constants.StopsFile, stream)
	if err != nil {
		return nil, err
	}
	idColumn := file.RequiredColumn("stop_id")
	if file.MissingRequiredColumns() != nil {
		_ = file.Close()
		return nil, fmt.Errorf("missing required stop_id column")
	}
	parentColumn := file.OptionalColumn("parent_station")
	levelColumn := file.OptionalColumn("level_id")
	file.PadShortRows()
	references := make(map[string]stopReferences)
	for file.NextRow() {
		id := idColumn.Read()
		// As in parseStops, skip blank IDs and keep the first occurrence.
		if _, exists := references[id]; id == "" || exists {
			continue
		}
		references[id] = stopReferences{parent: parentColumn.Read(), level: levelColumn.Read()}
	}
	return references, file.Close()
}

func compareStops(before, after stopDiffFeed) stopDiff {
	result := stopDiff{
		Added: []string{}, Removed: []string{}, Changed: []changedStop{},
		BeforeWarnings: len(before.Warnings), AfterWarnings: len(after.Warnings),
	}
	prior := make(map[string]*gtfs.Stop, len(before.Stops))
	for i := range before.Stops {
		stop := &before.Stops[i]
		prior[stop.Id] = stop
	}
	for i := range after.Stops {
		stop := &after.Stops[i]
		if old := prior[stop.Id]; old == nil {
			result.Added = append(result.Added, stop.Id)
		} else if fields := changedStopFields(old, stop, before.references[stop.Id], after.references[stop.Id]); len(fields) > 0 {
			result.Changed = append(result.Changed, changedStop{ID: stop.Id, Fields: fields})
		}
		delete(prior, stop.Id)
	}
	for id := range prior {
		result.Removed = append(result.Removed, id)
	}
	slices.Sort(result.Added)
	slices.Sort(result.Removed)
	slices.SortFunc(result.Changed, func(a, b changedStop) int { return cmp.Compare(a.ID, b.ID) })
	return result
}

func changedStopFields(a, b *gtfs.Stop, rawA, rawB stopReferences) []string {
	var fields []string
	for _, attribute := range []struct {
		name    string
		changed bool
	}{
		{"name", a.Name != b.Name},
		{"position", !sameOptionalCoordinate(a.Latitude, b.Latitude) || !sameOptionalCoordinate(a.Longitude, b.Longitude)},
		{"location_type", a.Type != b.Type},
		{"parent_station", rawA.parent != rawB.parent || parentStationID(a) != parentStationID(b)},
		{"platform_code", a.PlatformCode != b.PlatformCode},
		{"wheelchair_boarding", a.WheelchairBoarding != b.WheelchairBoarding},
		{"stop_access", a.Access != b.Access},
		{"stop_timezone", a.Timezone != b.Timezone},
		{"zone_id", a.ZoneId != b.ZoneId},
		{"stop_code", a.Code != b.Code},
		{"stop_desc", a.Description != b.Description},
		{"tts_stop_name", a.TtsName != b.TtsName},
		{"stop_url", a.Url != b.Url},
		{"level_id", rawA.level != rawB.level || stopLevelID(a) != stopLevelID(b)},
		{"direction", a.Direction != b.Direction},
	} {
		if attribute.changed {
			fields = append(fields, attribute.name)
		}
	}
	return fields
}

func sameOptionalCoordinate(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func parentStationID(stop *gtfs.Stop) string {
	if stop.Parent != nil {
		return stop.Parent.Id
	}
	return ""
}

func stopLevelID(stop *gtfs.Stop) string {
	if stop.Level != nil {
		return stop.Level.Id
	}
	return ""
}
