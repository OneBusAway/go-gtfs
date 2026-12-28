package gtfs

import (
	"testing"

	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"google.golang.org/protobuf/proto"
)

func TestEffectiveVehicleAccessibilityCombinesScheduleAndRealtime(t *testing.T) {
	file := newZipBuilderWithDefaults().add("trips.txt",
		"route_id,service_id,trip_id,wheelchair_accessible", "route_id,service_id,trip_id,1").build()
	schedule, err := ParseStatic(file, ParseStaticOptions{})
	if err != nil || len(schedule.Trips) != 1 {
		t.Fatalf("static fixture = %+v, %v", schedule, err)
	}
	scheduled := schedule.Trips[0].WheelchairAccessible
	if scheduled != WheelchairBoarding_Possible {
		t.Fatalf("static accessibility = %v, want accessible", scheduled)
	}

	for _, tc := range []struct {
		name     string
		override *WheelchairAccessible
		want     WheelchairBoarding
	}{
		{"missing override", nil, WheelchairBoarding_Possible},
		{"explicit no value", gtfsrt.VehicleDescriptor_NO_VALUE.Enum(), WheelchairBoarding_Possible},
		{"unknown replaces known schedule", gtfsrt.VehicleDescriptor_UNKNOWN.Enum(), WheelchairBoarding_NotSpecified},
		{"inaccessible vehicle", gtfsrt.VehicleDescriptor_WHEELCHAIR_INACCESSIBLE.Enum(), WheelchairBoarding_NotPossible},
		{"accessible vehicle", gtfsrt.VehicleDescriptor_WHEELCHAIR_ACCESSIBLE.Enum(), WheelchairBoarding_Possible},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := proto.Marshal(&gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
				Entity: []*gtfsrt.FeedEntity{{
					Id: proto.String("position"),
					Vehicle: &gtfsrt.VehiclePosition{
						Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String("bus"), WheelchairAccessible: tc.override},
					},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			snapshot, err := ParseRealtime(raw, nil)
			if err != nil || len(snapshot.Vehicles) != 1 {
				t.Fatalf("realtime fixture = %+v, %v", snapshot, err)
			}
			if got := snapshot.Vehicles[0].EffectiveWheelchairAccessibility(scheduled); got != tc.want {
				t.Errorf("effective accessibility = %v, want %v", got, tc.want)
			}
		})
	}
	var absent *Vehicle
	if got := absent.EffectiveWheelchairAccessibility(scheduled); got != scheduled {
		t.Errorf("missing vehicle discarded scheduled accessibility: %v", got)
	}
}
