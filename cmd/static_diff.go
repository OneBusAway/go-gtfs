package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/urfave/cli/v2"
)

type staticScheduleDiff struct {
	Added          []string      `json:"added_trips"`
	Removed        []string      `json:"removed_trips"`
	Changed        []changedTrip `json:"changed_trips"`
	BeforeWarnings int           `json:"before_warnings"`
	AfterWarnings  int           `json:"after_warnings"`
}

type changedTrip struct {
	ID     string   `json:"trip_id"`
	Fields []string `json:"fields"`
}

func staticDiffCommand() *cli.Command {
	return &cli.Command{
		Name:      "diff-static",
		Usage:     "compare scheduled trips in two GTFS feeds",
		ArgsUsage: "before.zip after.zip",
		Action: func(ctx *cli.Context) error {
			if ctx.Args().Len() != 2 {
				return fmt.Errorf("diff-static requires a before and after GTFS ZIP")
			}
			before, err := readStaticFeed(ctx.Args().Get(0), gtfs.ParseStaticOptions{SkipShapes: true})
			if err != nil {
				return fmt.Errorf("before feed: %w", err)
			}
			after, err := readStaticFeed(ctx.Args().Get(1), gtfs.ParseStaticOptions{SkipShapes: true})
			if err != nil {
				return fmt.Errorf("after feed: %w", err)
			}
			encoder := json.NewEncoder(ctx.App.Writer)
			encoder.SetIndent("", "  ")
			return encoder.Encode(compareSchedules(before, after))
		},
	}
}

func readStaticFeed(path string, options gtfs.ParseStaticOptions) (*gtfs.Static, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", path, err)
	}
	feed, err := gtfs.ParseStatic(b, options)
	if err != nil {
		return nil, fmt.Errorf("failed to parse GTFS static data: %w", err)
	}
	return feed, nil
}

func compareSchedules(before, after *gtfs.Static) staticScheduleDiff {
	result := staticScheduleDiff{
		Added: []string{}, Removed: []string{}, Changed: []changedTrip{},
		BeforeWarnings: len(before.Warnings), AfterWarnings: len(after.Warnings),
	}
	beforeCalendars, afterCalendars := canonicalCalendars(before), canonicalCalendars(after)
	beforeTrips := make(map[string]*gtfs.ScheduledTrip, len(before.Trips))
	for i := range before.Trips {
		trip := &before.Trips[i]
		beforeTrips[trip.ID] = trip
	}
	for i := range after.Trips {
		trip := &after.Trips[i]
		prior := beforeTrips[trip.ID]
		if prior == nil {
			result.Added = append(result.Added, trip.ID)
			continue
		}
		delete(beforeTrips, trip.ID)
		var changes []string
		if tripAttributes(prior) != tripAttributes(trip) {
			changes = append(changes, "trips")
		}
		if !reflect.DeepEqual(beforeCalendars[prior.Service.Id], afterCalendars[trip.Service.Id]) {
			changes = append(changes, "calendar")
		}
		if !slices.EqualFunc(prior.StopTimes, trip.StopTimes, func(a, b gtfs.ScheduledStopTime) bool {
			return reflect.DeepEqual(stopAttributes(a), stopAttributes(b))
		}) {
			changes = append(changes, "stop_times")
		}
		if !slices.Equal(sortedFrequencies(prior), sortedFrequencies(trip)) {
			changes = append(changes, "frequencies")
		}
		if len(changes) != 0 {
			result.Changed = append(result.Changed, changedTrip{ID: trip.ID, Fields: changes})
		}
	}
	for id := range beforeTrips {
		result.Removed = append(result.Removed, id)
	}
	slices.Sort(result.Added)
	slices.Sort(result.Removed)
	slices.SortFunc(result.Changed, func(a, b changedTrip) int { return cmp.Compare(a.ID, b.ID) })
	return result
}

func canonicalCalendars(feed *gtfs.Static) map[string]gtfs.Service {
	out := make(map[string]gtfs.Service, len(feed.Services))
	for _, service := range feed.Services {
		service.AddedDates = append([]time.Time(nil), service.AddedDates...)
		service.RemovedDates = append([]time.Time(nil), service.RemovedDates...)
		slices.SortFunc(service.AddedDates, time.Time.Compare)
		slices.SortFunc(service.RemovedDates, time.Time.Compare)
		out[service.Id] = service
	}
	return out
}

type tripScheduleAttributes struct {
	route, agency, timezone, headsign, shortName, block string
	direction                                           gtfs.DirectionID
}

func tripAttributes(trip *gtfs.ScheduledTrip) tripScheduleAttributes {
	attributes := tripScheduleAttributes{
		route: trip.Route.Id, headsign: trip.Headsign, shortName: trip.ShortName, block: trip.BlockID, direction: trip.DirectionId,
	}
	if agency := trip.Route.Agency; agency != nil {
		attributes.agency = agency.Id
		attributes.timezone = agency.Timezone
	}
	return attributes
}

type stopScheduleAttributes struct {
	stop, zone, group, headsign                          string
	sequence                                             int
	arrival, departure                                   time.Duration
	windowStart, windowEnd                               *time.Duration
	pickup, dropOff, continuousPickup, continuousDropOff gtfs.PickupDropOffPolicy
	exact                                                bool
}

func stopAttributes(visit gtfs.ScheduledStopTime) stopScheduleAttributes {
	attributes := stopScheduleAttributes{
		headsign: visit.Headsign, sequence: visit.StopSequence, arrival: visit.ArrivalTime, departure: visit.DepartureTime,
		windowStart: visit.StartPickupDropOffWindow(), windowEnd: visit.EndPickupDropOffWindow(),
		pickup: visit.PickupType, dropOff: visit.DropOffType, continuousPickup: visit.ContinuousPickup,
		continuousDropOff: visit.ContinuousDropOff, exact: visit.ExactTimes,
	}
	if visit.Stop != nil {
		attributes.stop = visit.Stop.Id
	}
	if location := visit.Location(); location != nil {
		attributes.zone = location.Id
	}
	if group := visit.LocationGroup(); group != nil {
		attributes.group = group.Id
	}
	return attributes
}

func sortedFrequencies(trip *gtfs.ScheduledTrip) []gtfs.Frequency {
	return slices.SortedFunc(slices.Values(trip.Frequencies), func(a, b gtfs.Frequency) int {
		return cmp.Or(cmp.Compare(a.StartTime, b.StartTime), cmp.Compare(a.EndTime, b.EndTime),
			cmp.Compare(a.Headway, b.Headway), cmp.Compare(a.ExactTimes, b.ExactTimes))
	})
}
