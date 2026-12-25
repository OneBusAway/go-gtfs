package gtfs_test

import (
	"sync"
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs"
	"github.com/OneBusAway/go-gtfs/internal/testutil"
	gtfsrt "github.com/OneBusAway/go-gtfs/proto"
	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
)

const (
	tripID1    = "tripID1"
	tripID2    = "tripID2"
	tripID3    = "tripID3"
	vehicleID1 = "vehicleID1"
	stopID1    = "stopID1"
	stopID2    = "stopID2"
	stopID3    = "stopID3"
)

var createTime time.Time = time.Unix(2<<28, 0).UTC()
var time1 time.Time = time.Unix(2<<28+100, 0).UTC()
var time2 time.Time = time.Unix(2<<28+200, 0).UTC()

func TestRealtime(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   []*gtfsrt.FeedEntity
		want *gtfs.Realtime
	}{
		{
			name: "trip",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Vehicle: &gtfsrt.VehicleDescriptor{
							Id: ptr(vehicleID1),
						},
						// TODO: other fields
					},
				},
				{
					Id: ptr("2"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId:               ptr(tripID2),
							ScheduleRelationship: ptr(gtfsrt.TripDescriptor_ADDED),
						},
						StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
							{
								StopId:       ptr(stopID1),
								StopSequence: ptr(uint32(1)),
								Arrival: &gtfsrt.TripUpdate_StopTimeEvent{
									Time: ptr(time1.Unix()),
								},
							},
							{
								StopId:               ptr(stopID2),
								StopSequence:         ptr(uint32(2)),
								ScheduleRelationship: ptr(gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED),
								Arrival: &gtfsrt.TripUpdate_StopTimeEvent{
									Time: ptr(time2.Unix()),
								},
							},
							{
								StopId:               ptr(stopID3),
								StopSequence:         ptr(uint32(3)),
								ScheduleRelationship: ptr(gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA),
							},
						},
					},
				},
				{
					Id: ptr("3"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId:               ptr(tripID3),
							ScheduleRelationship: ptr(gtfsrt.TripDescriptor_CANCELED),
						},
					},
				},
			},
			want: func() *gtfs.Realtime {
				trip := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					IsEntityInMessage: true,
				}
				vehicle := gtfs.Vehicle{
					ID: &gtfs.VehicleID{
						ID: vehicleID1,
					},
					IsEntityInMessage: false,
				}
				trip.Vehicle = &vehicle
				vehicle.Trip = &trip

				trip2 := gtfs.Trip{
					ID: gtfs.TripID{
						ID:                   tripID2,
						ScheduleRelationship: gtfsrt.TripDescriptor_ADDED,
					},
					StopTimeUpdates: []gtfs.StopTimeUpdate{
						{
							StopID:       ptr(stopID1),
							StopSequence: ptr(uint32(1)),
							Arrival: &gtfs.StopTimeEvent{
								Time: &time1,
							},
						},
						{
							StopID:       ptr(stopID2),
							StopSequence: ptr(uint32(2)),
							Arrival: &gtfs.StopTimeEvent{
								Time: &time2,
							},
							ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_SKIPPED,
						},
						{
							StopID:               ptr(stopID3),
							StopSequence:         ptr(uint32(3)),
							ScheduleRelationship: gtfsrt.TripUpdate_StopTimeUpdate_NO_DATA,
						},
					},
					EntityIndex:       1,
					IsEntityInMessage: true,
				}

				trip3 := gtfs.Trip{
					ID: gtfs.TripID{
						ID:                   tripID3,
						ScheduleRelationship: gtfsrt.TripDescriptor_CANCELED,
					},
					EntityIndex:       2,
					IsEntityInMessage: true,
				}

				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip, trip2, trip3},
					Vehicles:  []gtfs.Vehicle{vehicle},
				}
			}(),
		},
		{
			name: "trip with delay",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Delay: ptr(int32(120)),
						StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
							{
								StopId:       ptr(stopID1),
								StopSequence: ptr(uint32(1)),
								Arrival: &gtfsrt.TripUpdate_StopTimeEvent{
									Time: ptr(time1.Unix()),
								},
							},
						},
					},
				},
				{
					Id: ptr("2"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID2),
						},
						Delay: ptr(int32(-30)),
					},
				},
				{
					Id: ptr("3"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID3),
						},
					},
				},
			},
			want: func() *gtfs.Realtime {
				delay120s := 120 * time.Second
				delayNeg30s := -30 * time.Second

				trip1 := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					Delay: &delay120s,
					StopTimeUpdates: []gtfs.StopTimeUpdate{
						{
							StopID:       ptr(stopID1),
							StopSequence: ptr(uint32(1)),
							Arrival: &gtfs.StopTimeEvent{
								Time: &time1,
							},
						},
					},
					IsEntityInMessage: true,
				}

				trip2 := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID2,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					Delay:             &delayNeg30s,
					EntityIndex:       1,
					IsEntityInMessage: true,
				}

				trip3 := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID3,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					EntityIndex:       2,
					IsEntityInMessage: true,
				}

				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip1, trip2, trip3},
				}
			}(),
		},
		{
			name: "vehicle",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					Vehicle: &gtfsrt.VehiclePosition{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Vehicle: &gtfsrt.VehicleDescriptor{
							Id: ptr(vehicleID1),
						},
						Position: &gtfsrt.Position{
							Latitude:  ptr(float32(1.0)),
							Longitude: ptr(float32(2.0)),
							Bearing:   ptr(float32(3.0)),
							Odometer:  ptr(4.0),
							Speed:     ptr(float32(5.0)),
						},
						CurrentStopSequence: ptr(uint32(6)),
						StopId:              ptr(stopID1),
						CurrentStatus:       ptr(gtfsrt.VehiclePosition_STOPPED_AT),
						Timestamp:           ptr(uint64(time1.Unix())),
						CongestionLevel:     ptr(gtfsrt.VehiclePosition_CONGESTION),
						OccupancyStatus:     ptr(gtfsrt.VehiclePosition_EMPTY),
					},
				},
			},
			want: func() *gtfs.Realtime {
				trip := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					IsEntityInMessage: false,
				}
				position := gtfs.Position{
					Latitude:  ptr(float32(1.0)),
					Longitude: ptr(float32(2.0)),
					Bearing:   ptr(float32(3.0)),
					Odometer:  ptr(4.0),
					Speed:     ptr(float32(5.0)),
				}
				vehicle := gtfs.Vehicle{
					ID: &gtfs.VehicleID{
						ID: vehicleID1,
					},
					Position:            &position,
					CurrentStopSequence: ptr(uint32(6)),
					StopID:              ptr(stopID1),
					CurrentStatus:       ptr(gtfsrt.VehiclePosition_STOPPED_AT),
					Timestamp:           &time1,
					CongestionLevel:     gtfsrt.VehiclePosition_CONGESTION,
					OccupancyStatus:     ptr(gtfsrt.VehiclePosition_EMPTY),
					IsEntityInMessage:   true,
				}
				trip.Vehicle = &vehicle
				vehicle.Trip = &trip

				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip},
					Vehicles:  []gtfs.Vehicle{vehicle},
				}
			}(),
		},
		{
			name: "vehicle without vehicle descriptor",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					Vehicle: &gtfsrt.VehiclePosition{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Position: &gtfsrt.Position{
							Latitude:  ptr(float32(1.0)),
							Longitude: ptr(float32(2.0)),
						},
					},
				},
			},
			want: func() *gtfs.Realtime {
				trip := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					IsEntityInMessage: false,
				}
				vehicle := gtfs.Vehicle{
					Position: &gtfs.Position{
						Latitude:  ptr(float32(1.0)),
						Longitude: ptr(float32(2.0)),
					},
					IsEntityInMessage: true,
				}
				trip.Vehicle = &vehicle
				vehicle.Trip = &trip

				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip},
					Vehicles:  []gtfs.Vehicle{vehicle},
				}
			}(),
		},
		{
			name: "vehicle without vehicle descriptor and trip update with empty vehicle descriptor",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					Vehicle: &gtfsrt.VehiclePosition{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Position: &gtfsrt.Position{
							Latitude:  ptr(float32(1.0)),
							Longitude: ptr(float32(2.0)),
						},
					},
				},
				{
					Id: ptr("2"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Vehicle: &gtfsrt.VehicleDescriptor{},
					},
				},
			},
			want: func() *gtfs.Realtime {
				trip := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					EntityIndex:       1,
					IsEntityInMessage: true,
				}
				vehicle := gtfs.Vehicle{
					Position: &gtfs.Position{
						Latitude:  ptr(float32(1.0)),
						Longitude: ptr(float32(2.0)),
					},
					IsEntityInMessage: true,
				}
				emptyDescriptorVehicle := gtfs.Vehicle{
					IsEntityInMessage: false,
				}
				trip.Vehicle = &vehicle
				vehicle.Trip = &trip
				emptyDescriptorVehicle.Trip = &trip

				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip},
					Vehicles:  []gtfs.Vehicle{vehicle, emptyDescriptorVehicle},
				}
			}(),
		},
		{
			name: "alert",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: &gtfsrt.Alert{
						ActivePeriod: []*gtfsrt.TimeRange{
							{
								Start: ptr(uint64(time1.Unix())),
								End:   ptr(uint64(time2.Unix())),
							},
						},
						InformedEntity: []*gtfsrt.EntitySelector{
							{
								AgencyId: ptr("AgencyID"),
							},
							{
								RouteId:   ptr("RouteID"),
								RouteType: ptr(int32(gtfs.RouteType_Subway)),
							},
							{
								StopId: ptr("StopID"),
							},
							{
								Trip: &gtfsrt.TripDescriptor{
									TripId: ptr("TripID"),
								},
								DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
							},
						},
						Cause:  ptr(gtfsrt.Alert_CONSTRUCTION),
						Effect: ptr(gtfsrt.Alert_SIGNIFICANT_DELAYS),
						Url: &gtfsrt.TranslatedString{
							Translation: []*gtfsrt.TranslatedString_Translation{
								{
									Text:     ptr("UrlText"),
									Language: ptr("UrlLanguage"),
								},
							},
						},
						HeaderText: &gtfsrt.TranslatedString{
							Translation: []*gtfsrt.TranslatedString_Translation{
								{
									Text:     ptr("HeaderText"),
									Language: ptr("HeaderLanguage"),
								},
							},
						},
						DescriptionText: &gtfsrt.TranslatedString{
							Translation: []*gtfsrt.TranslatedString_Translation{
								{
									Text:     ptr("DescriptionText"),
									Language: ptr("DescriptionLanguage"),
								},
							},
						},
						// TODO: other fields
					},
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								AgencyID:  ptr("AgencyID"),
								RouteType: gtfs.RouteType_Unknown,
							},
							{
								RouteID:   ptr("RouteID"),
								RouteType: gtfs.RouteType_Subway,
							},
							{
								StopID:    ptr("StopID"),
								RouteType: gtfs.RouteType_Unknown,
							},
							{
								TripID: &gtfs.TripID{
									ID:          "TripID",
									RouteID:     "",
									DirectionID: gtfs.DirectionID_Unspecified,
								},
								RouteType:   gtfs.RouteType_Unknown,
								DirectionID: gtfs.DirectionID_True,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
				Trips: []gtfs.Trip{
					{
						ID: gtfs.TripID{
							ID: "TripID",
						},
						IsEntityInMessage: false,
					},
				},
			},
		},
		{
			name: "trip and vehicle",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("1"),
					TripUpdate: &gtfsrt.TripUpdate{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Vehicle: &gtfsrt.VehicleDescriptor{
							Id: ptr(vehicleID1),
						},
					},
				},
				{
					Id: ptr("2"),
					Vehicle: &gtfsrt.VehiclePosition{
						Trip: &gtfsrt.TripDescriptor{
							TripId: ptr(tripID1),
						},
						Vehicle: &gtfsrt.VehicleDescriptor{
							Id: ptr(vehicleID1),
						},
					},
				},
			},
			want: func() *gtfs.Realtime {
				trip := gtfs.Trip{
					ID: gtfs.TripID{
						ID:          tripID1,
						DirectionID: gtfs.DirectionID_Unspecified,
					},
					IsEntityInMessage: true,
				}
				vehicle := gtfs.Vehicle{
					ID: &gtfs.VehicleID{
						ID: vehicleID1,
					},
					IsEntityInMessage: true,
				}
				trip.Vehicle = &vehicle
				vehicle.Trip = &trip
				return &gtfs.Realtime{
					CreatedAt: createTime,
					Trips:     []gtfs.Trip{trip},
					Vehicles:  []gtfs.Vehicle{vehicle},
				}
			}(),
		},
		{
			name: "alert trip descriptor with empty trip id, route id, and unspecified direction id",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId: ptr("RouteID"),
								},
							},
						}

						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								RouteID:   ptr("RouteID"),
								RouteType: gtfs.RouteType_Unknown,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
		{
			name: "alert trip descriptor with empty trip id, route id, and both direction ids",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId:     ptr("RouteID"),
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
								},
							},
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId:     ptr("RouteID"),
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_False),
								},
							},
						}

						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								RouteID:   ptr("RouteID"),
								RouteType: gtfs.RouteType_Unknown,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
		{
			name: "alert trip descriptor with empty trip id, route id, and single direction id",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId:     ptr("RouteID"),
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
								},
							},
						}

						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								RouteID:     ptr("RouteID"),
								RouteType:   gtfs.RouteType_Unknown,
								DirectionID: gtfs.DirectionID_True,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
		{
			name: "alert trip descriptor with empty trip id and route id doesn't overwrite normal informed route",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId: ptr("RouteID"),
								},
							},
							{
								RouteId:   ptr("RouteID"),
								RouteType: ptr(int32(gtfs.RouteType_Subway)),
							},
						}

						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								RouteID:   ptr("RouteID"),
								RouteType: gtfs.RouteType_Subway,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
		{
			name: "trip informed entity with empty trip id but still identifiable",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								Trip: &gtfsrt.TripDescriptor{
									RouteId:     ptr("RouteID"),
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
									StartDate:   ptr("20240101"),
									StartTime:   ptr("11:00:00"),
								},
							},
						}
						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								TripID: &gtfs.TripID{
									RouteID:      "RouteID",
									DirectionID:  gtfs.DirectionID_True,
									HasStartDate: true,
									StartDate:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
									HasStartTime: true,
									StartTime:    11 * time.Hour,
								},
								RouteType: gtfs.RouteType_Unknown,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
				Trips: []gtfs.Trip{
					{
						ID: gtfs.TripID{
							ID:           "",
							RouteID:      "RouteID",
							DirectionID:  gtfs.DirectionID_True,
							HasStartDate: true,
							StartDate:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
							HasStartTime: true,
							StartTime:    11 * time.Hour,
						},
					},
				},
			},
		},
		{
			name: "useless informed entities are ignored",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							// Empty
							{},
							{
								// No route ID
								Trip: &gtfsrt.TripDescriptor{
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
									StartDate:   ptr("20240101"),
									StartTime:   ptr("11:00:00"),
								},
							},
							{
								// Direction ID without a route
								DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
							},
						}
						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
		{
			name: "trip id is removed from informed entity when not uniquely identifiable",
			in: []*gtfsrt.FeedEntity{
				{
					Id: ptr("AlertID"),
					Alert: func() *gtfsrt.Alert {
						alert := buildBaseRtAlert()
						alert.InformedEntity = []*gtfsrt.EntitySelector{
							{
								RouteId: ptr("RouteID"),
								// No route ID
								Trip: &gtfsrt.TripDescriptor{
									DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True),
									StartDate:   ptr("20240101"),
									StartTime:   ptr("11:00:00"),
								},
							},
						}
						return alert
					}(),
				},
			},
			want: &gtfs.Realtime{
				CreatedAt: createTime,
				Alerts: []gtfs.Alert{
					{
						ID: "AlertID",
						ActivePeriods: []gtfs.AlertActivePeriod{
							{
								StartsAt: ptr(time1),
								EndsAt:   ptr(time2),
							},
						},
						InformedEntities: []gtfs.AlertInformedEntity{
							{
								RouteID:   ptr("RouteID"),
								RouteType: gtfs.RouteType_Unknown,
							},
						},
						Cause:     gtfsrt.Alert_CONSTRUCTION,
						Effect:    gtfsrt.Alert_SIGNIFICANT_DELAYS,
						HasEffect: true,
						URL: []gtfs.AlertText{
							{
								Text:     "UrlText",
								Language: "UrlLanguage",
							},
						},
						Header: []gtfs.AlertText{
							{
								Text:     "HeaderText",
								Language: "HeaderLanguage",
							},
						},
						Description: []gtfs.AlertText{
							{
								Text:     "DescriptionText",
								Language: "DescriptionLanguage",
							},
						},
					},
				},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{
				GtfsRealtimeVersion: ptr("2.0"),
				Timestamp:           ptr(uint64(createTime.Unix())),
			}
			got := testutil.MustParse(t, header, tc.in, &gtfs.ParseRealtimeOptions{})

			if diff := cmp.Diff(got, tc.want); diff != "" {
				t.Errorf("got:\n%+v\n!= want:\n%+v\ndiff: %s", got, tc.want, diff)
			}
		})
	}
}

func buildBaseRtAlert() *gtfsrt.Alert {
	return &gtfsrt.Alert{
		ActivePeriod: []*gtfsrt.TimeRange{
			{
				Start: ptr(uint64(time1.Unix())),
				End:   ptr(uint64(time2.Unix())),
			},
		},
		Cause:  ptr(gtfsrt.Alert_CONSTRUCTION),
		Effect: ptr(gtfsrt.Alert_SIGNIFICANT_DELAYS),
		Url: &gtfsrt.TranslatedString{
			Translation: []*gtfsrt.TranslatedString_Translation{
				{
					Text:     ptr("UrlText"),
					Language: ptr("UrlLanguage"),
				},
			},
		},
		HeaderText: &gtfsrt.TranslatedString{
			Translation: []*gtfsrt.TranslatedString_Translation{
				{
					Text:     ptr("HeaderText"),
					Language: ptr("HeaderLanguage"),
				},
			},
		},
		DescriptionText: &gtfsrt.TranslatedString{
			Translation: []*gtfsrt.TranslatedString_Translation{
				{
					Text:     ptr("DescriptionText"),
					Language: ptr("DescriptionLanguage"),
				},
			},
		},
	}
}

func parseDirectionID_GTFSRealtimeRaw(d gtfs.DirectionID) *uint32 {
	if d == gtfs.DirectionID_Unspecified {
		return nil
	}
	if d == gtfs.DirectionID_False {
		return ptr(uint32(0))
	}
	return ptr(uint32(1))
}

func ptr[T any](t T) *T {
	return &t
}

func TestRealtimeTripUpdateTimestampAndEntityIndex(t *testing.T) {
	in := []*gtfsrt.FeedEntity{
		{
			Id: ptr("vehicle"),
			Vehicle: &gtfsrt.VehiclePosition{
				Trip:    &gtfsrt.TripDescriptor{TripId: ptr(tripID3)},
				Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr(vehicleID1)},
			},
		},
		{
			Id: ptr("later-in-sort-order"),
			TripUpdate: &gtfsrt.TripUpdate{
				Trip:      &gtfsrt.TripDescriptor{TripId: ptr(tripID2)},
				Timestamp: ptr(uint64(time1.Unix())),
			},
		},
		{
			Id: ptr("earlier-in-sort-order"),
			TripUpdate: &gtfsrt.TripUpdate{
				Trip: &gtfsrt.TripDescriptor{TripId: ptr(tripID1)},
			},
		},
	}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Timestamp:           ptr(uint64(createTime.Unix())),
	}
	got := testutil.MustParse(t, header, in, &gtfs.ParseRealtimeOptions{})

	tripsByID := map[string]gtfs.Trip{}
	for _, trip := range got.Trips {
		tripsByID[trip.ID.ID] = trip
	}

	if trip := tripsByID[tripID2]; trip.Timestamp == nil || !trip.Timestamp.Equal(time1) {
		t.Errorf("trip %s timestamp = %v, want %v", tripID2, trip.Timestamp, time1)
	}
	if trip := tripsByID[tripID1]; trip.Timestamp != nil {
		t.Errorf("trip %s timestamp = %v, want nil when the update omits it", tripID1, trip.Timestamp)
	}
	wantIndexes := map[string]int{tripID2: 1, tripID1: 2}
	for tripID, want := range wantIndexes {
		if got := tripsByID[tripID].EntityIndex; got != want {
			t.Errorf("trip %s EntityIndex = %d, want %d", tripID, got, want)
		}
	}
	if trip := tripsByID[tripID3]; trip.IsEntityInMessage || trip.EntityIndex != 0 {
		t.Errorf("trip %s known only from a vehicle position: IsEntityInMessage=%v EntityIndex=%d, want false and 0",
			tripID3, trip.IsEntityInMessage, trip.EntityIndex)
	}
}

func TestRealtimeAlertIsDeleted(t *testing.T) {
	in := []*gtfsrt.FeedEntity{
		{
			Id:    ptr("active"),
			Alert: buildBaseRtAlert(),
		},
		{
			Id:        ptr("deleted"),
			IsDeleted: ptr(true),
			Alert:     buildBaseRtAlert(),
		},
		{
			Id:        ptr("explicitly-not-deleted"),
			IsDeleted: ptr(false),
			Alert:     buildBaseRtAlert(),
		},
		{
			Id:        ptr("deleted-without-payload"),
			IsDeleted: ptr(true),
		},
	}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Timestamp:           ptr(uint64(createTime.Unix())),
	}
	got := testutil.MustParse(t, header, in, &gtfs.ParseRealtimeOptions{})

	// The payload-less deletion is skipped: its type is unknown.
	want := map[string]bool{"active": false, "deleted": true, "explicitly-not-deleted": false}
	if len(got.Alerts) != len(want) {
		t.Fatalf("got %d alerts, want %d", len(got.Alerts), len(want))
	}
	for _, alert := range got.Alerts {
		if alert.IsDeleted != want[alert.ID] {
			t.Errorf("alert %s IsDeleted = %v, want %v", alert.ID, alert.IsDeleted, want[alert.ID])
		}
	}
}

func TestRealtimeAlertHasEffect(t *testing.T) {
	missing := buildBaseRtAlert()
	missing.Effect = nil
	explicitUnknown := buildBaseRtAlert()
	explicitUnknown.Effect = ptr(gtfsrt.Alert_UNKNOWN_EFFECT)
	in := []*gtfsrt.FeedEntity{
		{Id: ptr("missing"), Alert: missing},
		{Id: ptr("explicit-unknown"), Alert: explicitUnknown},
		{Id: ptr("significant-delays"), Alert: buildBaseRtAlert()},
	}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Timestamp:           ptr(uint64(createTime.Unix())),
	}
	got := testutil.MustParse(t, header, in, &gtfs.ParseRealtimeOptions{})

	type result struct {
		effect    gtfs.AlertEffect
		hasEffect bool
	}
	want := map[string]result{
		"missing":            {gtfs.UnknownEffect, false},
		"explicit-unknown":   {gtfs.UnknownEffect, true},
		"significant-delays": {gtfs.SignificantDelays, true},
	}
	if len(got.Alerts) != len(want) {
		t.Fatalf("got %d alerts, want %d", len(got.Alerts), len(want))
	}
	for _, alert := range got.Alerts {
		if g := (result{alert.Effect, alert.HasEffect}); g != want[alert.ID] {
			t.Errorf("alert %s: got Effect=%v HasEffect=%v, want Effect=%v HasEffect=%v",
				alert.ID, g.effect, g.hasEffect, want[alert.ID].effect, want[alert.ID].hasEffect)
		}
	}
}

func TestRealtimeVehiclesAreSortedByID(t *testing.T) {
	var in []*gtfsrt.FeedEntity
	for _, id := range []string{"vehicle-c", "vehicle-a", "vehicle-b"} {
		in = append(in, &gtfsrt.FeedEntity{
			Id: ptr(id),
			Vehicle: &gtfsrt.VehiclePosition{
				Vehicle: &gtfsrt.VehicleDescriptor{Id: ptr(id)},
			},
		})
	}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Timestamp:           ptr(uint64(createTime.Unix())),
	}
	want := []string{"vehicle-a", "vehicle-b", "vehicle-c"}

	// Map iteration order varies between runs, so parse repeatedly.
	for range 20 {
		got := testutil.MustParse(t, header, in, &gtfs.ParseRealtimeOptions{})
		var gotIDs []string
		for _, vehicle := range got.Vehicles {
			gotIDs = append(gotIDs, vehicle.ID.ID)
		}
		if diff := cmp.Diff(want, gotIDs); diff != "" {
			t.Fatalf("vehicle IDs got != want, diff=%s", diff)
		}
	}
}

func TestRealtimeVehiclePositionTripWinsOverTripUpdates(t *testing.T) {
	tripA := &gtfsrt.TripDescriptor{TripId: ptr("A")}
	tripB := &gtfsrt.TripDescriptor{TripId: ptr("B")}
	bus1 := &gtfsrt.VehicleDescriptor{Id: ptr("bus1")}
	bus2 := &gtfsrt.VehicleDescriptor{Id: ptr("bus2")}
	position := &gtfsrt.FeedEntity{Id: ptr("position"), Vehicle: &gtfsrt.VehiclePosition{Trip: tripA, Vehicle: bus1}}
	laterTrip := &gtfsrt.FeedEntity{Id: ptr("later trip"), TripUpdate: &gtfsrt.TripUpdate{Trip: tripB, Vehicle: bus1}}
	otherBus := &gtfsrt.FeedEntity{Id: ptr("other bus"), TripUpdate: &gtfsrt.TripUpdate{Trip: tripA, Vehicle: bus2}}

	for _, tc := range []struct {
		name     string
		entities []*gtfsrt.FeedEntity
	}{
		{"position first", []*gtfsrt.FeedEntity{position, laterTrip, otherBus}},
		{"position last", []*gtfsrt.FeedEntity{laterTrip, otherBus, position}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
			realtime := testutil.MustParse(t, header, tc.entities, &gtfs.ParseRealtimeOptions{})
			if got := realtime.Vehicles[0].GetTrip().ID.ID; got != "A" {
				t.Errorf("bus1 trip = %q, want %q", got, "A")
			}
			if got := realtime.Trips[0].Vehicle.GetID().ID; got != "bus1" {
				t.Errorf("trip A vehicle = %q, want %q", got, "bus1")
			}
			if got := realtime.Trips[1].Vehicle.GetID().ID; got != "bus1" {
				t.Errorf("trip B vehicle = %q, want %q", got, "bus1")
			}
		})
	}
}

func TestRealtimeAlertTripRoutesPreserveFeedOrder(t *testing.T) {
	alert := buildBaseRtAlert()
	alert.InformedEntity = []*gtfsrt.EntitySelector{
		{Trip: &gtfsrt.TripDescriptor{RouteId: ptr("route-c")}},
		{Trip: &gtfsrt.TripDescriptor{RouteId: ptr("route-a"), DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_True)}},
		{Trip: &gtfsrt.TripDescriptor{RouteId: ptr("route-b"), DirectionId: parseDirectionID_GTFSRealtimeRaw(gtfs.DirectionID_False)}},
	}
	in := []*gtfsrt.FeedEntity{{Id: ptr("alert-1"), Alert: alert}}
	header := &gtfsrt.FeedHeader{
		GtfsRealtimeVersion: ptr("2.0"),
		Timestamp:           ptr(uint64(createTime.Unix())),
	}
	want := []string{"route-c", "route-a", "route-b"}

	// Map iteration order varies between runs, so parse repeatedly.
	for range 20 {
		got := testutil.MustParse(t, header, in, &gtfs.ParseRealtimeOptions{})
		var gotRoutes []string
		for _, entity := range got.Alerts[0].InformedEntities {
			if entity.RouteID != nil {
				gotRoutes = append(gotRoutes, *entity.RouteID)
			}
		}
		if diff := cmp.Diff(want, gotRoutes); diff != "" {
			t.Fatalf("alert informed route IDs got != want, diff=%s", diff)
		}
	}
}

func TestRealtimeVehiclePositionWithoutIDWinsOverTripUpdate(t *testing.T) {
	tripA := &gtfsrt.TripDescriptor{TripId: ptr("A")}
	bus1 := &gtfsrt.VehicleDescriptor{Id: ptr("bus1")}
	anonPosition := &gtfsrt.FeedEntity{
		Id: ptr("position"),
		Vehicle: &gtfsrt.VehiclePosition{
			Trip: tripA,
			Position: &gtfsrt.Position{
				Latitude:  ptr(float32(47.6)),
				Longitude: ptr(float32(-122.3)),
			},
		},
	}
	tripUpdate := &gtfsrt.FeedEntity{
		Id:         ptr("trip-update"),
		TripUpdate: &gtfsrt.TripUpdate{Trip: tripA, Vehicle: bus1},
	}
	idPosition := &gtfsrt.FeedEntity{
		Id: ptr("id-position"),
		Vehicle: &gtfsrt.VehiclePosition{
			Trip:    tripA,
			Vehicle: bus1,
			Position: &gtfsrt.Position{
				Latitude:  ptr(float32(47.7)),
				Longitude: ptr(float32(-122.4)),
			},
		},
	}

	for _, tc := range []struct {
		name     string
		entities []*gtfsrt.FeedEntity
	}{
		{"position first", []*gtfsrt.FeedEntity{anonPosition, tripUpdate}},
		{"position last", []*gtfsrt.FeedEntity{tripUpdate, anonPosition}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
			got := testutil.MustParse(t, header, tc.entities, &gtfs.ParseRealtimeOptions{})
			if got.Trips[0].Vehicle == nil || !got.Trips[0].Vehicle.IsEntityInMessage || got.Trips[0].Vehicle.Position == nil {
				t.Fatalf("trip A vehicle = %+v, want anonymous VehiclePosition entity", got.Trips[0].Vehicle)
			}
			if got.Trips[0].Vehicle.Trip == nil || got.Trips[0].Vehicle.Trip.ID.ID != "A" {
				t.Fatalf("vehicle trip = %+v, want trip A", got.Trips[0].Vehicle.Trip)
			}
		})
	}

	for _, tc := range []struct {
		name     string
		entities []*gtfsrt.FeedEntity
	}{
		{"identified position first", []*gtfsrt.FeedEntity{idPosition, anonPosition}},
		{"identified position last", []*gtfsrt.FeedEntity{anonPosition, idPosition}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
			got := testutil.MustParse(t, header, tc.entities, &gtfs.ParseRealtimeOptions{})
			if got.Trips[0].Vehicle == nil || got.Trips[0].Vehicle.ID == nil || got.Trips[0].Vehicle.ID.ID != "bus1" {
				t.Fatalf("trip A vehicle = %+v, want identified VehiclePosition bus1", got.Trips[0].Vehicle)
			}
		})
	}
}

func TestParseRealtimeOptionsNilAndConcurrent(t *testing.T) {
	msg := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{
			GtfsRealtimeVersion: ptr("2.0"),
			Timestamp:           ptr(uint64(createTime.Unix())),
		},
		Entity: []*gtfsrt.FeedEntity{
			{
				Id: ptr("1"),
				TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{TripId: ptr(tripID1)},
				},
			},
		},
	}
	content, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal: %v", err)
	}

	got, err := gtfs.ParseRealtime(content, nil)
	if err != nil {
		t.Fatalf("ParseRealtime with nil opts: %v", err)
	}
	if len(got.Trips) != 1 || got.Trips[0].ID.ID != tripID1 {
		t.Fatalf("got trips %+v, want 1 trip %q", got.Trips, tripID1)
	}
	if !got.CreatedAt.Equal(createTime) || got.CreatedAt.Location() != time.UTC {
		t.Fatalf("CreatedAt = %v (%v), want %v (UTC)", got.CreatedAt, got.CreatedAt.Location(), createTime)
	}

	opts := &gtfs.ParseRealtimeOptions{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := gtfs.ParseRealtime(content, opts)
			if err != nil {
				t.Errorf("concurrent ParseRealtime: %v", err)
				return
			}
			if len(res.Trips) != 1 || res.Trips[0].ID.ID != tripID1 {
				t.Errorf("concurrent got trips %+v, want 1 trip %q", res.Trips, tripID1)
			}
		}()
	}
	wg.Wait()
	if opts.Extension != nil {
		t.Fatalf("ParseRealtime mutated opts.Extension to %v, want nil", opts.Extension)
	}
}

func TestParseRealtimeAssignedStopID(t *testing.T) {
	msg := &gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{
			GtfsRealtimeVersion: ptr("2.0"),
			Timestamp:           ptr(uint64(createTime.Unix())),
		},
		Entity: []*gtfsrt.FeedEntity{
			{
				Id: ptr("1"),
				TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{TripId: ptr(tripID1)},
					StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{
						{
							StopSequence: ptr(uint32(1)),
							Arrival:      &gtfsrt.TripUpdate_StopTimeEvent{Time: ptr(time1.Unix())},
							StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{
								AssignedStopId: ptr("platform-2"),
							},
						},
						{
							StopSequence:       ptr(uint32(2)),
							StopId:             ptr(stopID2),
							StopTimeProperties: &gtfsrt.TripUpdate_StopTimeUpdate_StopTimeProperties{},
						},
						{
							StopSequence: ptr(uint32(3)),
							StopId:       ptr(stopID3),
						},
					},
				},
			},
		},
	}
	content, err := proto.Marshal(msg)
	if err != nil {
		t.Fatalf("proto.Marshal: %v", err)
	}

	got, err := gtfs.ParseRealtime(content, nil)
	if err != nil {
		t.Fatalf("ParseRealtime: %v", err)
	}
	if len(got.Trips) != 1 || len(got.Trips[0].StopTimeUpdates) != 3 {
		t.Fatalf("unexpected trips: %+v", got.Trips)
	}
	updates := got.Trips[0].StopTimeUpdates
	if updates[0].StopID != nil {
		t.Errorf("updates[0].StopID = %v, want nil", *updates[0].StopID)
	}
	if updates[0].AssignedStopID == nil || *updates[0].AssignedStopID != "platform-2" {
		t.Errorf("updates[0].AssignedStopID = %v, want %q", updates[0].AssignedStopID, "platform-2")
	}
	if updates[1].AssignedStopID != nil {
		t.Errorf("updates[1].AssignedStopID = %v, want nil", *updates[1].AssignedStopID)
	}
	if updates[2].AssignedStopID != nil {
		t.Errorf("updates[2].AssignedStopID = %v, want nil", *updates[2].AssignedStopID)
	}
}

func TestRealtimeKeepsDistinctDuplicateRuns(t *testing.T) {
	first := &gtfsrt.TripUpdate_TripProperties{
		TripId: proto.String("run-1"), StartDate: proto.String("20261224"), StartTime: proto.String("08:00:00"),
	}
	second := &gtfsrt.TripUpdate_TripProperties{
		TripId: proto.String("run-2"), StartDate: proto.String("20261224"), StartTime: proto.String("09:00:00"),
	}
	entity := func(id string, properties *gtfsrt.TripUpdate_TripProperties, delay int32) *gtfsrt.FeedEntity {
		return &gtfsrt.FeedEntity{Id: proto.String(id), TripUpdate: &gtfsrt.TripUpdate{
			Trip: &gtfsrt.TripDescriptor{
				TripId: proto.String("template"), ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED.Enum(),
			},
			TripProperties: properties,
			Delay:          proto.Int32(delay),
		}}
	}
	raw, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{
			entity("first-original", first, 1),
			entity("second", second, 2),
			entity("first-latest", first, 3),
			entity("legacy", nil, 4),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	realtime, err := gtfs.ParseRealtime(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(realtime.Trips) != 3 {
		t.Fatalf("got %d trips, want two duplicate runs and one legacy update", len(realtime.Trips))
	}
	for i, tc := range []struct {
		properties *gtfsrt.TripUpdate_TripProperties
		delay      time.Duration
	}{{second, 2 * time.Second}, {first, 3 * time.Second}, {nil, 4 * time.Second}} {
		got := realtime.Trips[i]
		if got.ID.ID != "template" || !proto.Equal(got.TripProperties, tc.properties) ||
			got.Delay == nil || *got.Delay != tc.delay {
			t.Errorf("trip %d has properties %v and delay %v, want %v and %v",
				i, got.TripProperties, got.Delay, tc.properties, tc.delay)
		}
	}
}

func TestRealtimeVehicleCarriageDetails(t *testing.T) {
	carriages := []*gtfsrt.VehiclePosition_CarriageDetails{
		{Id: proto.String("front"), CarriageSequence: proto.Uint32(1), OccupancyStatus: gtfsrt.VehiclePosition_FULL.Enum()},
		{Id: proto.String("rear"), CarriageSequence: proto.Uint32(2), OccupancyPercentage: proto.Int32(0)},
	}
	for _, tc := range []struct {
		name   string
		latest *gtfsrt.FeedEntity
		want   []*gtfsrt.VehiclePosition_CarriageDetails
	}{
		{name: "preserve carriage order and presence", want: carriages},
		{name: "clear carriages on a new position", latest: &gtfsrt.FeedEntity{
			Id: proto.String("2"),
			Vehicle: &gtfsrt.VehiclePosition{
				Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String("train")},
			},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entities := []*gtfsrt.FeedEntity{{
				Id: proto.String("1"),
				Vehicle: &gtfsrt.VehiclePosition{
					Vehicle:              &gtfsrt.VehicleDescriptor{Id: proto.String("train")},
					MultiCarriageDetails: carriages,
				},
			}}
			if tc.latest != nil {
				entities = append(entities, tc.latest)
			}
			raw, err := proto.Marshal(&gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
				Entity: entities,
			})
			if err != nil {
				t.Fatal(err)
			}
			realtime, err := gtfs.ParseRealtime(raw, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(realtime.Vehicles) != 1 {
				t.Fatalf("got %d vehicles, want 1", len(realtime.Vehicles))
			}
			got := &gtfsrt.VehiclePosition{MultiCarriageDetails: realtime.Vehicles[0].MultiCarriageDetails}
			want := &gtfsrt.VehiclePosition{MultiCarriageDetails: tc.want}
			if !proto.Equal(want, got) {
				t.Fatalf("got carriage details %v, want %v", got, want)
			}
		})
	}
}

func TestRealtimeLinksDuplicateRunVehicles(t *testing.T) {
	descriptor := &gtfsrt.TripDescriptor{
		TripId: proto.String("template"), ScheduleRelationship: gtfsrt.TripDescriptor_DUPLICATED.Enum(),
	}
	update := func(run, vehicle string) *gtfsrt.FeedEntity {
		tu := &gtfsrt.TripUpdate{
			Trip: descriptor,
			TripProperties: &gtfsrt.TripUpdate_TripProperties{
				TripId: proto.String(run), StartDate: proto.String("20261224"), StartTime: proto.String("08:00:00"),
			},
		}
		if vehicle != "" {
			tu.Vehicle = &gtfsrt.VehicleDescriptor{Id: proto.String(vehicle)}
		}
		return &gtfsrt.FeedEntity{Id: proto.String(run), TripUpdate: tu}
	}
	position := func(vehicle, tripID string) *gtfsrt.FeedEntity {
		positionTrip := proto.CloneOf(descriptor)
		positionTrip.TripId = proto.String(tripID)
		return &gtfsrt.FeedEntity{Id: proto.String("pos-" + vehicle), Vehicle: &gtfsrt.VehiclePosition{
			Trip: positionTrip, Vehicle: &gtfsrt.VehicleDescriptor{Id: proto.String(vehicle)},
			Position: &gtfsrt.Position{Latitude: proto.Float32(47), Longitude: proto.Float32(-122)},
		}}
	}
	alert := &gtfsrt.FeedEntity{Id: proto.String("alert"), Alert: &gtfsrt.Alert{
		InformedEntity: []*gtfsrt.EntitySelector{{Trip: descriptor}},
	}}
	for _, tc := range []struct {
		name       string
		entities   []*gtfsrt.FeedEntity
		trips      int
		links      map[string]string
		noPosition string
	}{
		{"sole run", []*gtfsrt.FeedEntity{position("V", "template"), alert, update("run-1", "")}, 1, map[string]string{"V": "run-1"}, ""},
		{"named runs", []*gtfsrt.FeedEntity{position("V2", "template"), update("run-1", "V1"), alert, update("run-2", "V2"), position("V1", "template")}, 2, map[string]string{"V1": "run-1", "V2": "run-2"}, ""},
		{"ambiguous position", []*gtfsrt.FeedEntity{update("run-1", ""), update("run-2", ""), position("V", "template")}, 3, map[string]string{"V": ""}, ""},
		{"position names run ID", []*gtfsrt.FeedEntity{position("V", "run-1"), update("run-1", "")}, 1, map[string]string{"V": "run-1"}, ""},
		{"superseded assignment", []*gtfsrt.FeedEntity{update("run-1", "V"), position("V", "template"), update("run-1", "V2"), update("run-2", "V"), position("V2", "template")}, 2, map[string]string{"V": "run-2", "V2": "run-1"}, ""},
		{"same vehicle on two runs", []*gtfsrt.FeedEntity{update("run-1", "V"), update("run-2", "V"), position("V", "run-1")}, 2, map[string]string{"V": "run-1"}, "run-2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := proto.Marshal(&gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")}, Entity: tc.entities,
			})
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := gtfs.ParseRealtime(raw, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(parsed.Trips) != tc.trips || len(parsed.Vehicles) != len(tc.links) {
				t.Fatalf("got %d trips and %d vehicles, want %d trips and %d vehicles", len(parsed.Trips), len(parsed.Vehicles), tc.trips, len(tc.links))
			}
			for _, v := range parsed.Vehicles {
				want, ok := tc.links[v.ID.ID]
				if !ok || v.Position == nil || v.Trip == nil || v.Trip.TripProperties.GetTripId() != want {
					t.Errorf("vehicle %q did not retain its position and link to run %q", v.ID.ID, want)
				}
			}
			for _, trip := range parsed.Trips {
				run := trip.TripProperties.GetTripId()
				if run != "" && trip.ID.ID != descriptor.GetTripId() {
					t.Errorf("run %q lost its template descriptor: %q", run, trip.ID.ID)
				}
				if run != "" && run == tc.noPosition {
					v := trip.Vehicle
					if v == nil || v.ID.ID != "V" || v.Position != nil || v.Trip == nil || v.Trip.TripProperties.GetTripId() != run {
						t.Errorf("run %q must keep its assignment without the other run's position", run)
					}
				}
				for vehicle, want := range tc.links {
					if run == want && (trip.Vehicle == nil || trip.Vehicle.ID.ID != vehicle || trip.Vehicle.Position == nil) {
						t.Errorf("run %q did not link back to positioned vehicle %q", run, vehicle)
					}
				}
			}
		})
	}
}

func TestScheduledTripLinksWithOptionalRouteOmitted(t *testing.T) {
	for _, test := range []struct {
		name                       string
		updateRoute, positionRoute *string
		positionDate               string
		wantTrips, wantPredictions int
	}{
		{name: "same descriptor fields", updateRoute: proto.String("route"), positionRoute: proto.String("route"), positionDate: "20261224", wantTrips: 1, wantPredictions: 1},
		{name: "TripUpdate omits optional route_id", positionRoute: proto.String("route"), positionDate: "20261224", wantTrips: 1, wantPredictions: 1},
		{name: "VehiclePosition omits optional route_id", updateRoute: proto.String("route"), positionDate: "20261224", wantTrips: 1, wantPredictions: 1},
		{name: "different service dates stay separate", positionRoute: proto.String("route"), positionDate: "20261225", wantTrips: 2},
		{name: "conflicting routes stay separate", updateRoute: proto.String("other"), positionRoute: proto.String("route"), positionDate: "20261224", wantTrips: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			vehicle := &gtfsrt.VehicleDescriptor{Id: proto.String("bus")}
			wire, err := proto.Marshal(&gtfsrt.FeedMessage{
				Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
				Entity: []*gtfsrt.FeedEntity{
					{Id: proto.String("trip-update"), TripUpdate: &gtfsrt.TripUpdate{
						Trip:    &gtfsrt.TripDescriptor{TripId: proto.String("trip"), RouteId: test.updateRoute, StartDate: proto.String("20261224")},
						Vehicle: vehicle,
						StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
							StopSequence: proto.Uint32(10), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Delay: proto.Int32(120)},
						}},
					}},
					{Id: proto.String("vehicle-position"), Vehicle: &gtfsrt.VehiclePosition{
						Trip:     &gtfsrt.TripDescriptor{TripId: proto.String("trip"), RouteId: test.positionRoute, StartDate: proto.String(test.positionDate)},
						Vehicle:  vehicle,
						Position: &gtfsrt.Position{Latitude: proto.Float32(47.6), Longitude: proto.Float32(-122.3)},
					}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			feed, err := gtfs.ParseRealtime(wire, nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(feed.Vehicles) != 1 || feed.Vehicles[0].Trip == nil {
				t.Fatalf("expected one vehicle with a trip, got %+v", feed.Vehicles)
			}
			positionTrip := feed.Vehicles[0].Trip
			if len(feed.Trips) != test.wantTrips || len(positionTrip.StopTimeUpdates) != test.wantPredictions {
				t.Fatalf("got %d trips and %d predictions on the positioned trip, want %d trips and %d predictions",
					len(feed.Trips), len(positionTrip.StopTimeUpdates), test.wantTrips, test.wantPredictions)
			}
			if test.wantTrips == 1 && positionTrip.ID.RouteID != "route" {
				t.Errorf("linked trip route = %q, want route", positionTrip.ID.RouteID)
			}
		})
	}

	t.Run("ambiguous conflicting routes leave route-less trip separate", func(t *testing.T) {
		vehicle := &gtfsrt.VehicleDescriptor{Id: proto.String("bus")}
		wire, err := proto.Marshal(&gtfsrt.FeedMessage{
			Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
			Entity: []*gtfsrt.FeedEntity{
				{Id: proto.String("update-a"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{
						TripId:      proto.String("trip"),
						RouteId:     proto.String("route-a"),
						StartDate:   proto.String("20261224"),
						StartTime:   proto.String("08:00:00"),
						DirectionId: proto.Uint32(0),
					},
					StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
						StopSequence: proto.Uint32(10), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Delay: proto.Int32(60)},
					}},
				}},
				{Id: proto.String("update-b"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{
						TripId:      proto.String("trip"),
						RouteId:     proto.String("route-b"),
						StartDate:   proto.String("20261224"),
						StartTime:   proto.String("08:00:00"),
						DirectionId: proto.Uint32(0),
					},
					StopTimeUpdate: []*gtfsrt.TripUpdate_StopTimeUpdate{{
						StopSequence: proto.Uint32(10), Arrival: &gtfsrt.TripUpdate_StopTimeEvent{Delay: proto.Int32(120)},
					}},
				}},
				{Id: proto.String("vehicle-position"), Vehicle: &gtfsrt.VehiclePosition{
					Trip: &gtfsrt.TripDescriptor{
						TripId:      proto.String("trip"),
						StartDate:   proto.String("20261224"),
						StartTime:   proto.String("08:00:00"),
						DirectionId: proto.Uint32(0),
					},
					Vehicle:  vehicle,
					Position: &gtfsrt.Position{Latitude: proto.Float32(47.6), Longitude: proto.Float32(-122.3)},
				}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		feed, err := gtfs.ParseRealtime(wire, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(feed.Trips) != 3 {
			t.Fatalf("got %d trips, want 3 (route-a, route-b, and separate route-less trip)", len(feed.Trips))
		}
		if len(feed.Vehicles) != 1 || feed.Vehicles[0].Trip == nil {
			t.Fatalf("expected one vehicle with a trip, got %+v", feed.Vehicles)
		}
		positionTrip := feed.Vehicles[0].Trip
		if positionTrip.ID.RouteID != "" {
			t.Errorf("route-less vehicle trip got route %q, want empty string", positionTrip.ID.RouteID)
		}
		if len(positionTrip.StopTimeUpdates) != 0 {
			t.Errorf("route-less vehicle trip got %d predictions, want 0", len(positionTrip.StopTimeUpdates))
		}
	})

	t.Run("route-less alert informed entity gets unambiguous scheduled trip route", func(t *testing.T) {
		wire, err := proto.Marshal(&gtfsrt.FeedMessage{
			Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
			Entity: []*gtfsrt.FeedEntity{
				{Id: proto.String("trip-update"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{
						TripId:    proto.String("trip"),
						RouteId:   proto.String("route"),
						StartDate: proto.String("20261224"),
					},
				}},
				{Id: proto.String("alert"), Alert: &gtfsrt.Alert{
					InformedEntity: []*gtfsrt.EntitySelector{{
						Trip: &gtfsrt.TripDescriptor{
							TripId:    proto.String("trip"),
							StartDate: proto.String("20261224"),
						},
					}},
				}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		feed, err := gtfs.ParseRealtime(wire, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(feed.Trips) != 1 {
			t.Fatalf("got %d trips, want 1", len(feed.Trips))
		}
		if feed.Trips[0].ID.RouteID != "route" {
			t.Errorf("trip route = %q, want route", feed.Trips[0].ID.RouteID)
		}
		if len(feed.Alerts) != 1 || len(feed.Alerts[0].InformedEntities) != 1 || feed.Alerts[0].InformedEntities[0].TripID == nil {
			t.Fatalf("unexpected alerts: %+v", feed.Alerts)
		}
		if got := feed.Alerts[0].InformedEntities[0].TripID.RouteID; got != "route" {
			t.Errorf("alert informed entity trip route = %q, want route", got)
		}
	})

	t.Run("ambiguous conflicting routes leave route-less alert informed entity separate", func(t *testing.T) {
		wire, err := proto.Marshal(&gtfsrt.FeedMessage{
			Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
			Entity: []*gtfsrt.FeedEntity{
				{Id: proto.String("update-a"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{
						TripId:    proto.String("trip"),
						RouteId:   proto.String("route-a"),
						StartDate: proto.String("20261224"),
					},
				}},
				{Id: proto.String("update-b"), TripUpdate: &gtfsrt.TripUpdate{
					Trip: &gtfsrt.TripDescriptor{
						TripId:    proto.String("trip"),
						RouteId:   proto.String("route-b"),
						StartDate: proto.String("20261224"),
					},
				}},
				{Id: proto.String("alert"), Alert: &gtfsrt.Alert{
					InformedEntity: []*gtfsrt.EntitySelector{{
						Trip: &gtfsrt.TripDescriptor{
							TripId:    proto.String("trip"),
							StartDate: proto.String("20261224"),
						},
					}},
				}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		feed, err := gtfs.ParseRealtime(wire, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(feed.Trips) != 3 {
			t.Fatalf("got %d trips, want 3 (route-a, route-b, and separate route-less alert trip)", len(feed.Trips))
		}
		if len(feed.Alerts) != 1 || len(feed.Alerts[0].InformedEntities) != 1 || feed.Alerts[0].InformedEntities[0].TripID == nil {
			t.Fatalf("unexpected alerts: %+v", feed.Alerts)
		}
		if got := feed.Alerts[0].InformedEntities[0].TripID.RouteID; got != "" {
			t.Errorf("alert informed entity trip route = %q, want empty string", got)
		}
	})
}

func TestRealtimeCombinedEntity(t *testing.T) {
	trip := &gtfsrt.TripDescriptor{TripId: ptr(tripID1), RouteId: ptr("route")}
	bus := &gtfsrt.VehicleDescriptor{Id: ptr(vehicleID1)}
	tripUpdate := &gtfsrt.TripUpdate{Trip: trip, Vehicle: bus, Delay: ptr(int32(60))}
	position := &gtfsrt.VehiclePosition{
		Trip:     &gtfsrt.TripDescriptor{TripId: ptr(tripID1)}, // no route ID
		Vehicle:  bus,
		Position: &gtfsrt.Position{Latitude: ptr(float32(50.1)), Longitude: ptr(float32(14.4))},
	}
	alert := &gtfsrt.Alert{InformedEntity: []*gtfsrt.EntitySelector{{Trip: trip}}}
	entities := []*gtfsrt.FeedEntity{
		{Id: ptr("other"), TripUpdate: &gtfsrt.TripUpdate{Trip: &gtfsrt.TripDescriptor{TripId: ptr(tripID2)}}},
		{
			Id: ptr("combined"), TripUpdate: tripUpdate, Vehicle: position, Alert: alert,
			Shape: &gtfsrt.Shape{ShapeId: ptr("detour")}, Stop: &gtfsrt.Stop{StopId: ptr("temporary")},
		},
	}
	header := &gtfsrt.FeedHeader{GtfsRealtimeVersion: ptr("2.0")}
	realtime := testutil.MustParse(t, header, entities, &gtfs.ParseRealtimeOptions{})

	if len(realtime.Trips) != 2 || len(realtime.Vehicles) != 1 || len(realtime.Alerts) != 1 {
		t.Fatalf("got %d trips, %d vehicles and %d alerts, want 2, 1 and 1",
			len(realtime.Trips), len(realtime.Vehicles), len(realtime.Alerts))
	}
	if len(realtime.Shapes) != 1 || len(realtime.Stops) != 1 {
		t.Errorf("got %d shapes and %d stops, want 1 and 1", len(realtime.Shapes), len(realtime.Stops))
	}
	if len(realtime.ShapeEntities) != 1 || realtime.ShapeEntities[0].EntityID != "combined" {
		t.Errorf("shape entities = %+v, want 1 with entity ID %q", realtime.ShapeEntities, "combined")
	}
	if len(realtime.StopEntities) != 1 || realtime.StopEntities[0].EntityID != "combined" {
		t.Errorf("stop entities = %+v, want 1 with entity ID %q", realtime.StopEntities, "combined")
	}
	gotTrip := realtime.Trips[0]
	if gotTrip.ID.ID != tripID1 || gotTrip.Delay == nil || gotTrip.EntityIndex != 1 {
		t.Errorf("trip = %q with delay %v and entity index %d, want %q with a delay and index 1",
			gotTrip.ID.ID, gotTrip.Delay, gotTrip.EntityIndex, tripID1)
	}
	vehicle := realtime.Vehicles[0]
	if vehicle.Position == nil {
		t.Error("vehicle position is missing")
	}
	if got := vehicle.GetTrip().ID.ID; got != tripID1 {
		t.Errorf("vehicle trip = %q, want %q", got, tripID1)
	}
}

func TestParseRealtime_AlertRouteTypeTaxiService(t *testing.T) {
	wire, err := proto.Marshal(&gtfsrt.FeedMessage{
		Header: &gtfsrt.FeedHeader{GtfsRealtimeVersion: proto.String("2.0")},
		Entity: []*gtfsrt.FeedEntity{{
			Id: ptr("taxi-alert"),
			Alert: &gtfsrt.Alert{
				InformedEntity: []*gtfsrt.EntitySelector{{
					RouteType: proto.Int32(int32(gtfs.RouteType_TaxiService)),
				}},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}

	feed, err := gtfs.ParseRealtime(wire, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Alerts) != 1 || len(feed.Alerts[0].InformedEntities) != 1 {
		t.Fatalf("got alerts = %+v, want 1 alert with 1 informed entity", feed.Alerts)
	}
	if got := feed.Alerts[0].InformedEntities[0].RouteType; got != gtfs.RouteType_TaxiService {
		t.Errorf("AlertInformedEntity.RouteType = %v (%s), want RouteType_TaxiService", got, got)
	}
}
