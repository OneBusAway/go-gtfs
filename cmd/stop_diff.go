package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/OneBusAway/go-gtfs"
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
			options := gtfs.ParseStaticOptions{SkipShapes: true, StopTimes: gtfs.StopTimesNone}
			before, err := readStaticFeed(ctx.Args().Get(0), options)
			if err != nil {
				return fmt.Errorf("before feed: %w", err)
			}
			after, err := readStaticFeed(ctx.Args().Get(1), options)
			if err != nil {
				return fmt.Errorf("after feed: %w", err)
			}
			encoder := json.NewEncoder(ctx.App.Writer)
			encoder.SetIndent("", "  ")
			return encoder.Encode(compareStops(before, after))
		},
	}
}

func compareStops(before, after *gtfs.Static) stopDiff {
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
		} else if fields := changedStopFields(old, stop); len(fields) > 0 {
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

func changedStopFields(a, b *gtfs.Stop) []string {
	var fields []string
	for _, attribute := range []struct {
		name    string
		changed bool
	}{
		{"name", a.Name != b.Name},
		{"position", !sameOptionalCoordinate(a.Latitude, b.Latitude) || !sameOptionalCoordinate(a.Longitude, b.Longitude)},
		{"location_type", a.Type != b.Type},
		{"parent_station", parentStationID(a) != parentStationID(b)},
		{"platform_code", a.PlatformCode != b.PlatformCode},
		{"wheelchair_boarding", a.WheelchairBoarding != b.WheelchairBoarding},
		{"stop_access", a.Access != b.Access},
		{"stop_timezone", a.Timezone != b.Timezone},
		{"zone_id", a.ZoneId != b.ZoneId},
		{"stop_code", a.Code != b.Code},
		{"stop_desc", a.Description != b.Description},
		{"tts_stop_name", a.TtsName != b.TtsName},
		{"stop_url", a.Url != b.Url},
		{"level_id", stopLevelID(a) != stopLevelID(b)},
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
