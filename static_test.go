package gtfs

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/OneBusAway/go-gtfs/constants"
	"github.com/OneBusAway/go-gtfs/warnings"
	"github.com/google/go-cmp/cmp"
)

var (
	may4 = time.Date(2022, 5, 4, 0, 0, 0, 0, time.UTC)
	may7 = time.Date(2022, 5, 7, 0, 0, 0, 0, time.UTC)

	dec25 = time.Date(2023, 12, 25, 0, 0, 0, 0, time.UTC)
	jan1  = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	jan15 = time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	jan31 = time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC)
	feb10 = time.Date(2024, 2, 10, 0, 0, 0, 0, time.UTC)
	mar15 = time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC)
)

func TestParse(t *testing.T) {
	defaultAgency := Agency{
		Id:       "a",
		Name:     "b",
		Url:      "c",
		Timezone: "d",
	}
	otherAgency := Agency{
		Id:       "e",
		Name:     "f",
		Url:      "g",
		Timezone: "h",
	}
	defaultRoute := Route{
		Id:                "route_id",
		Agency:            &defaultAgency,
		Color:             "FFFFFF",
		TextColor:         "000000",
		Type:              RouteType_Bus,
		ContinuousPickup:  PickupDropOffPolicy_No,
		ContinuousDropOff: PickupDropOffPolicy_No,
	}
	otherRoute := Route{
		Id:                "other_route_id",
		Agency:            &defaultAgency,
		Color:             "FFFFFF",
		TextColor:         "000000",
		Type:              RouteType_Bus,
		ContinuousPickup:  PickupDropOffPolicy_No,
		ContinuousDropOff: PickupDropOffPolicy_No,
	}
	defaultStop := Stop{
		Id: "stop_id",
	}
	defaultService := Service{
		Id:        "service_id",
		StartDate: may4,
		EndDate:   may7,
	}
	defaultTrip := ScheduledTrip{
		ID:      "trip_id",
		Route:   &defaultRoute,
		Service: &defaultService,
	}
	otherTrip := ScheduledTrip{
		ID:      "other_trip_id",
		Route:   &otherRoute,
		Service: &defaultService,
	}
	for _, tc := range []struct {
		desc     string
		content  []byte
		opts     ParseStaticOptions
		expected *Static
	}{
		{
			desc: "agency with only required fields",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).build(),
			expected: &Static{
				Agencies: []Agency{
					{
						Id:       "a",
						Name:     "b",
						Url:      "c",
						Timezone: "d",
					},
				},
			},
		},
		{
			desc: "agency file with missing columns",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_url,agency_timezone\na,c,d",
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					{
						Kind: warnings.MissingColumns{
							Columns: []string{"agency_name"},
						},
						File:          constants.AgencyFile,
						RowNumber:     0,
						RowContent:    []string{"agency_id", "agency_url", "agency_timezone"},
						HeaderContent: []string{"agency_id", "agency_url", "agency_timezone"},
					},
				},
			},
		},
		{
			desc: "agency with missing values",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d\ne,,g,h",
			).build(),
			expected: &Static{
				Agencies: []Agency{
					{
						Id:       "a",
						Name:     "b",
						Url:      "c",
						Timezone: "d",
					},
				},
				Warnings: []warnings.StaticWarning{
					{
						Kind: warnings.AgencyMissingValues{
							AgencyID: "e",
							Columns:  []string{"agency_name"},
						},
						File:          constants.AgencyFile,
						RowNumber:     2,
						RowContent:    []string{"e", "", "g", "h"},
						HeaderContent: []string{"agency_id", "agency_name", "agency_url", "agency_timezone"},
					},
				},
			},
		},
		{
			desc: "agency with all fields",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone,agency_lang,agency_phone,agency_fare_url,agency_email\na,b,c,d,e,f,g,h",
			).build(),
			expected: &Static{
				Agencies: []Agency{
					{
						Id:       "a",
						Name:     "b",
						Url:      "c",
						Timezone: "d",
						Language: "e",
						Phone:    "f",
						FareUrl:  "g",
						Email:    "h",
					},
				},
			},
		},
		{
			desc: "route with only required fields",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\na,3",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					{
						Id:                "a",
						Agency:            &defaultAgency,
						Color:             "FFFFFF",
						TextColor:         "000000",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
				},
			},
		},
		{
			desc: "route with all fields",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_color,route_text_color,route_short_name,"+
					"route_long_name,route_desc,route_type,route_url,route_sort_order,continuous_pickup,continuous_drop_off\n"+
					"a,b,c,e,f,g,2,h,5,0,2",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					{
						Id:                "a",
						Agency:            &defaultAgency,
						Color:             "b",
						TextColor:         "c",
						ShortName:         "e",
						LongName:          "f",
						Description:       "g",
						Type:              RouteType_Rail,
						Url:               "h",
						SortOrder:         ptr(int32(5)),
						ContinuousPickup:  PickupDropOffPolicy_Yes,
						ContinuousDropOff: PickupDropOffPolicy_PhoneAgency,
					},
				},
			},
		},
		{
			desc: "route with empty color cells",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type,route_color,route_text_color\na,3,,\nb,3,123456,",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					{
						Id:                "a",
						Agency:            &defaultAgency,
						Color:             "FFFFFF",
						TextColor:         "000000",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
					{
						Id:                "b",
						Agency:            &defaultAgency,
						Color:             "123456",
						TextColor:         "000000",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
				},
			},
		},
		{
			desc: "route with whitespace-only and padded color cells",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type,route_color,route_text_color\na,3,   ,\t\nb,3, 123456 , FEDCBA ",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					{
						Id:                "a",
						Agency:            &defaultAgency,
						Color:             "FFFFFF",
						TextColor:         "000000",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
					{
						Id:                "b",
						Agency:            &defaultAgency,
						Color:             "123456",
						TextColor:         "FEDCBA",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
				},
			},
		},
		{
			desc: "route with matching specified agency",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d\ne,f,g,h",
			).add(
				"routes.txt",
				"route_id,route_type,agency_id\na,3,e",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency, otherAgency},
				Routes: []Route{
					{
						Id:                "a",
						Agency:            &otherAgency,
						Color:             "FFFFFF",
						TextColor:         "000000",
						Type:              RouteType_Bus,
						ContinuousPickup:  PickupDropOffPolicy_No,
						ContinuousDropOff: PickupDropOffPolicy_No,
					},
				},
			},
		},
		{
			desc: "stop",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_code,stop_name,stop_desc,zone_id,stop_lon,stop_lat,"+
					"stop_url,location_type,stop_timezone,wheelchair_boarding,platform_code",
				"a,b,c,d,e,1.5,2.5,f,1,g,1,h",
				"i,j,k,l,m,1.5,2.5,n,1,o,1,p",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Code:               "b",
						Name:               "c",
						Description:        "d",
						ZoneId:             "e",
						Longitude:          ptr(1.5),
						Latitude:           ptr(2.5),
						Url:                "f",
						Type:               StopType_Station,
						Timezone:           "g",
						WheelchairBoarding: WheelchairBoarding_Possible,
						PlatformCode:       "h",
					},
					{
						Id:                 "i",
						Code:               "j",
						Name:               "k",
						Description:        "l",
						ZoneId:             "m",
						Longitude:          ptr(1.5),
						Latitude:           ptr(2.5),
						Url:                "n",
						Type:               StopType_Station,
						Timezone:           "o",
						WheelchairBoarding: WheelchairBoarding_Possible,
						PlatformCode:       "p",
					},
				},
			},
		},
		{
			desc: "stop with tts_stop_name",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_name,tts_stop_name",
				"a,St. Mary's,Saint Mary's",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:      "a",
						Name:    "St. Mary's",
						TtsName: "Saint Mary's",
					},
				},
			},
		},
		{
			desc: "stop without tts_stop_name column",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_name",
				"a,St. Mary's",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:   "a",
						Name: "St. Mary's",
					},
				},
			},
		},
		{
			desc: "stop with empty tts_stop_name does not fall back to stop_name",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_name,tts_stop_name",
				"a,St. Mary's,",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:   "a",
						Name: "St. Mary's",
					},
				},
			},
		},
		{
			desc: "stop with direction",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_name,direction",
				"a,Main & 1st,North",
				"b,Main & 2nd,270",
				"c,Main & 3rd,",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{Id: "a", Name: "Main & 1st", Direction: "North"},
					{Id: "b", Name: "Main & 2nd", Direction: "270"},
					{Id: "c", Name: "Main & 3rd"},
				},
			},
		},
		{
			desc: "stop without direction column",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_name",
				"a,Main & 1st",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{Id: "a", Name: "Main & 1st"},
				},
			},
		},
		{
			desc: "stop with a non-station parent",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,parent_station\na,b\nb,",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a"}, {Id: "b"}},
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.StopsFile, warnings.StopParentInvalid{StopID: "a", ParentID: "b"}),
				},
			},
		},
		{
			desc: "stop with parent and blank location_type",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station\na,,b\nb,1,",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:     "a",
						Parent: &Stop{Id: "b", Type: StopType_Station},
						Type:   StopType_Stop,
					},
					{
						Id:   "b",
						Type: StopType_Station,
					},
				},
			},
		},
		{
			desc: "stop with parent and location_type 0",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station\na,0,b\nb,1,",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:     "a",
						Parent: &Stop{Id: "b", Type: StopType_Station},
						Type:   StopType_Stop,
					},
					{
						Id:   "b",
						Type: StopType_Station,
					},
				},
			},
		},
		{
			desc: "out-of-range location_type is read as a stop with a warning",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type\na,5",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a", Type: StopType_Stop}},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.StopInvalidLocationType{StopID: "a", Value: "5"},
						File:          constants.StopsFile,
						RowNumber:     1,
						RowContent:    []string{"a", "5"},
						HeaderContent: []string{"stop_id", "location_type"},
					},
				},
			},
		},
		{
			desc: "non-numeric location_type is read as a stop with a warning",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type\na,abc",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a", Type: StopType_Stop}},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.StopInvalidLocationType{StopID: "a", Value: "abc"},
						File:          constants.StopsFile,
						RowNumber:     1,
						RowContent:    []string{"a", "abc"},
						HeaderContent: []string{"stop_id", "location_type"},
					},
				},
			},
		},
		{
			desc: "skipped stop row does not attach its parent to another stop",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,parent_station\na,\nb,\n,b",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a"}, {Id: "b"}},
				Warnings: []warnings.StaticWarning{{
					Kind:          warnings.RecordSkipped{Entity: "stop", Reason: "missing required values [stop_id]"},
					File:          constants.StopsFile,
					RowNumber:     3,
					RowContent:    []string{"", "b"},
					HeaderContent: []string{"stop_id", "parent_station"},
				}},
			},
		},
		{
			desc: "padded location_type is trimmed",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type\na, 1",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a", Type: StopType_Station}},
			},
		},
		{
			desc: "transfer",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\na\nb",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id,transfer_type,min_transfer_time\na,b,2,300",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{Id: "a"},
					{Id: "b"},
				},
				Transfers: []Transfer{
					{
						From:            &Stop{Id: "a"},
						To:              &Stop{Id: "b"},
						Type:            TransferType_RequiresTime,
						MinTransferTime: ptr(int32(300)),
					},
				},
			},
		},
		{
			desc: "same stop transfer",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\na",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id\na,a",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a"}},
				Transfers: []Transfer{
					{
						From: &Stop{Id: "a"},
						To:   &Stop{Id: "a"},
						Type: TransferType_Recommended,
					},
				},
			},
		},
		{
			desc: "transfer unknown to_id",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\na",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id\na,b",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "a"}},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.TransferUnknownReference{Column: "to_stop_id", ID: "b"},
						File:          constants.TransfersFile,
						RowNumber:     1,
						RowContent:    []string{"a", "b"},
						HeaderContent: []string{"from_stop_id", "to_stop_id"},
					},
				},
			},
		},
		{
			desc: "transfer unknown from_id",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\nb",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id\na,b",
			).build(),
			expected: &Static{
				Stops: []Stop{{Id: "b"}},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.TransferUnknownReference{Column: "from_stop_id", ID: "a"},
						File:          constants.TransfersFile,
						RowNumber:     1,
						RowContent:    []string{"a", "b"},
						HeaderContent: []string{"from_stop_id", "to_stop_id"},
					},
				},
			},
		},
		{
			desc: "transfer with route",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\nroute_id,3\nother_route_id,3",
			).add(
				"stops.txt",
				"stop_id\na\nb",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id,from_route_id,to_route_id,transfer_type,min_transfer_time\na,b,route_id,other_route_id,2,300",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					defaultRoute,
					otherRoute,
				},
				Stops: []Stop{
					{Id: "a"},
					{Id: "b"},
				},
				Transfers: []Transfer{
					{
						From:            &Stop{Id: "a"},
						To:              &Stop{Id: "b"},
						Type:            TransferType_RequiresTime,
						MinTransferTime: ptr(int32(300)),
						FromRoute:       &defaultRoute,
						ToRoute:         &otherRoute,
					},
				},
			},
		},
		{
			desc: "transfer with trip",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\nroute_id,3\nother_route_id,3",
			).add(
				"stops.txt",
				"stop_id\na\nb",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,shape_id",
				"other_route_id,service_id,other_trip_id,other_shape_id",
			).add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"service_id,0,0,0,0,0,0,0,20220504,20220507",
			).add(
				"transfers.txt",
				"from_stop_id,to_stop_id,from_route_id,to_route_id,from_trip_id,to_trip_id,transfer_type,min_transfer_time\na,b,route_id,other_route_id,trip_id,other_trip_id,2,300",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes: []Route{
					defaultRoute,
					otherRoute,
				},
				Trips: []ScheduledTrip{
					defaultTrip,
					otherTrip,
				},
				Services: []Service{
					defaultService,
				},
				Stops: []Stop{
					{Id: "a"},
					{Id: "b"},
				},
				Transfers: []Transfer{
					{
						From:            &Stop{Id: "a"},
						To:              &Stop{Id: "b"},
						Type:            TransferType_RequiresTime,
						MinTransferTime: ptr(int32(300)),
						FromRoute:       &defaultRoute,
						ToRoute:         &otherRoute,
						FromTrip:        &defaultTrip,
						ToTrip:          &otherTrip,
					},
				},
				Warnings: []warnings.StaticWarning{
					{
						Kind: warnings.ReferenceNotFound{
							Entity: "trip", ID: "trip_id", Field: "shape_id", ReferenceID: "shape_id",
						},
						File:          constants.TripsFile,
						RowNumber:     1,
						RowContent:    []string{"route_id", "service_id", "trip_id", "shape_id"},
						HeaderContent: []string{"route_id", "service_id", "trip_id", "shape_id"},
					},
					{
						Kind: warnings.ReferenceNotFound{
							Entity: "trip", ID: "other_trip_id", Field: "shape_id", ReferenceID: "other_shape_id",
						},
						File:          constants.TripsFile,
						RowNumber:     2,
						RowContent:    []string{"other_route_id", "service_id", "other_trip_id", "other_shape_id"},
						HeaderContent: []string{"route_id", "service_id", "trip_id", "shape_id"},
					},
				},
			},
		},
		{
			desc: "calendar.txt",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"a,1,0,1,0,1,0,1,20220504,20220507",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:        "a",
						Monday:    true,
						Tuesday:   false,
						Wednesday: true,
						Thursday:  false,
						Friday:    true,
						Saturday:  false,
						Sunday:    true,
						StartDate: may4,
						EndDate:   may7,
					},
				},
			},
		},
		{
			desc: "calendar_dates.txt",
			content: newZipBuilder().add(
				"calendar_dates.txt",
				"service_id,date,exception_type\na,20220504,1\na,20220507,2",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:           "a",
						StartDate:    may4,
						EndDate:      may7,
						AddedDates:   []time.Time{may4},
						RemovedDates: []time.Time{may7},
					},
				},
			},
		},
		{
			desc: "calendar.txt with removed date after range",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"a,1,1,1,1,1,0,0,20240101,20240131",
			).add(
				"calendar_dates.txt",
				"service_id,date,exception_type\na,20240315,2",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:           "a",
						Monday:       true,
						Tuesday:      true,
						Wednesday:    true,
						Thursday:     true,
						Friday:       true,
						StartDate:    jan1,
						EndDate:      jan31,
						RemovedDates: []time.Time{mar15},
					},
				},
			},
		},
		{
			desc: "calendar.txt with added date after range",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"a,1,1,1,1,1,0,0,20240101,20240131",
			).add(
				"calendar_dates.txt",
				"service_id,date,exception_type\na,20240210,1",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:         "a",
						Monday:     true,
						Tuesday:    true,
						Wednesday:  true,
						Thursday:   true,
						Friday:     true,
						StartDate:  jan1,
						EndDate:    jan31,
						AddedDates: []time.Time{feb10},
					},
				},
			},
		},
		{
			desc: "calendar.txt with added date inside range",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"a,1,1,1,1,1,0,0,20240101,20240131",
			).add(
				"calendar_dates.txt",
				"service_id,date,exception_type\na,20240115,1",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:         "a",
						Monday:     true,
						Tuesday:    true,
						Wednesday:  true,
						Thursday:   true,
						Friday:     true,
						StartDate:  jan1,
						EndDate:    jan31,
						AddedDates: []time.Time{jan15},
					},
				},
			},
		},
		{
			desc: "calendar.txt with added and removed dates outside range",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"a,1,1,1,1,1,0,0,20240101,20240131",
			).add(
				"calendar_dates.txt",
				"service_id,date,exception_type\na,20231225,1\na,20240315,2",
			).build(),
			expected: &Static{
				Services: []Service{
					{
						Id:           "a",
						Monday:       true,
						Tuesday:      true,
						Wednesday:    true,
						Thursday:     true,
						Friday:       true,
						StartDate:    jan1,
						EndDate:      jan31,
						AddedDates:   []time.Time{dec25},
						RemovedDates: []time.Time{mar15},
					},
				},
			},
		},
		{
			desc: "booking rules with all fields",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_duration_max,"+
					"prior_notice_last_day,prior_notice_last_time,prior_notice_start_day,prior_notice_start_time,"+
					"prior_notice_service_id,message,pickup_message,drop_off_message,phone_number,info_url,booking_url",
				"br_1,2,,,1,17:00:00,14,00:00:00,weekdays,msg,pmsg,dmsg,555-0100,https://info.example,https://book.example",
				"br_2,1,60,1440,,,,,,,,,,,",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{
					{
						Id:                   "br_1",
						Type:                 BookingType_PriorDays,
						PriorNoticeLastDay:   ptr(int32(1)),
						PriorNoticeLastTime:  ptr(17 * time.Hour),
						PriorNoticeStartDay:  ptr(int32(14)),
						PriorNoticeStartTime: ptr(time.Duration(0)),
						PriorNoticeServiceId: "weekdays",
						Message:              "msg",
						PickupMessage:        "pmsg",
						DropOffMessage:       "dmsg",
						PhoneNumber:          "555-0100",
						InfoUrl:              "https://info.example",
						BookingUrl:           "https://book.example",
					},
					{
						Id:                     "br_2",
						Type:                   BookingType_SameDay,
						PriorNoticeDurationMin: ptr(int32(60)),
						PriorNoticeDurationMax: ptr(int32(1440)),
					},
				},
			},
		},
		{
			// Real Michigan feeds omit prior_notice_duration_min on type 1 and
			// prior_notice_last_time on type 2. Import them with nils (spec §9.4).
			desc: "booking rules missing conditionally required fields",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type,prior_notice_duration_min,prior_notice_last_day,prior_notice_last_time",
				"br_same_day,1,,,",
				"br_prior_days,2,,7,",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{
					{Id: "br_same_day", Type: BookingType_SameDay},
					{Id: "br_prior_days", Type: BookingType_PriorDays, PriorNoticeLastDay: ptr(int32(7))},
				},
			},
		},
		{
			desc: "booking rule with unparsable time is kept with a nil time",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type,prior_notice_last_time",
				"br_1,2,soon",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{{Id: "br_1", Type: BookingType_PriorDays}},
			},
		},
		{
			desc: "booking rule with whitespace-padded type is kept",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type",
				"br_1, 1 ",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{{Id: "br_1", Type: BookingType_SameDay}},
			},
		},
		{
			desc: "booking rule with whitespace-padded prior_notice_duration_min is parsed",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type,prior_notice_duration_min",
				"br_1,1, 5 ",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{{Id: "br_1", Type: BookingType_SameDay, PriorNoticeDurationMin: ptr(int32(5))}},
			},
		},
		{
			desc: "booking rule with unparsable type is skipped",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type",
				"br_ok,0",
				"br_bad,9",
			).build(),
			expected: &Static{
				BookingRules: []BookingRule{{Id: "br_ok", Type: BookingType_RealTime}},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.BookingRuleInvalid{BookingRuleID: "br_bad", Reason: `unparsable booking_type "9"`},
						File:          constants.BookingRulesFile,
						RowNumber:     2,
						RowContent:    []string{"br_bad", "9"},
						HeaderContent: []string{"booking_rule_id", "booking_type"},
					},
				},
			},
		},
		{
			desc: "booking rule with missing id is skipped",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type",
				",1",
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.BookingRuleInvalid{BookingRuleID: "", Reason: "missing values [booking_rule_id]"},
						File:          constants.BookingRulesFile,
						RowNumber:     1,
						RowContent:    []string{"", "1"},
						HeaderContent: []string{"booking_rule_id", "booking_type"},
					},
				},
			},
		},
		{
			desc: "booking rules file with missing columns",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id\nbr_1",
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.MissingColumns{Columns: []string{"booking_type"}},
						File:          constants.BookingRulesFile,
						RowNumber:     0,
						RowContent:    []string{"booking_rule_id"},
						HeaderContent: []string{"booking_rule_id"},
					},
				},
			},
		},
		{
			desc: "header-only booking rules file yields nil",
			content: newZipBuilder().add(
				"booking_rules.txt",
				"booking_rule_id,booking_type",
			).build(),
			expected: &Static{},
		},
		{
			desc: "locations.geojson polygon",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"zone_a",`+
					`"properties":{"stop_name":"Zone A","stop_desc":"North side"},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id:          "zone_a",
						Name:        "Zone A",
						Description: "North side",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson multipolygon with a hole",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"zone_m","properties":{},`+
					`"geometry":{"type":"MultiPolygon","coordinates":[`+
					`[[[0,0],[4,0],[4,4],[0,0]],[[1,1],[2,1],[2,2],[1,1]]],`+
					`[[[10,10],[11,10],[11,11],[10,10]]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "zone_m",
						Geometry: LocationGeometry{
							Type: "MultiPolygon",
							Polygons: [][][][2]float64{
								{{{0, 0}, {4, 0}, {4, 4}, {0, 0}}, {{1, 1}, {2, 1}, {2, 2}, {1, 1}}},
								{{{10, 10}, {11, 10}, {11, 11}, {10, 10}}},
							},
							Raw: json.RawMessage(`{"type":"MultiPolygon","coordinates":[` +
								`[[[0,0],[4,0],[4,4],[0,0]],[[1,1],[2,1],[2,2],[1,1]]],` +
								`[[[10,10],[11,10],[11,11],[10,10]]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson numeric feature id",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":42,"properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "42",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson id falls back to properties",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[`+
					`{"type":"Feature","properties":{"id":"from_props"},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}},`+
					`{"type":"Feature","properties":{"location_id":"from_draft"},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "from_props",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
					{
						Id: "from_draft",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson altitude is dropped",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"z","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0,5],[1,0,5],[1,1,5],[0,0,5]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "z",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0,5],[1,0,5],[1,1,5],[0,0,5]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson BOM is stripped",
			content: newZipBuilder().add(
				"locations.geojson",
				"\xef\xbb\xbf"+`{"type":"FeatureCollection","features":[{"type":"Feature","id":"z","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "z",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "locations.geojson unsupported geometry warns",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"pt","properties":{},`+
					`"geometry":{"type":"Point","coordinates":[0,0]}}]}`,
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "pt",
						Reason:     `unsupported geometry type "Point"`,
					}),
				},
			},
		},
		{
			desc: "locations.geojson null geometry warns",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[`+
					`{"type":"Feature","id":"null_geom","properties":{},"geometry":null},`+
					`{"type":"Feature","id":"no_geom","properties":{}}]}`,
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "null_geom",
						Reason:     "feature has no geometry",
					}),
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "no_geom",
						Reason:     "feature has no geometry",
					}),
				},
			},
		},
		{
			desc: "locations.geojson polygon with no rings warns",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"empty","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[]}}]}`,
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "empty",
						Reason:     "polygon has no rings",
					}),
				},
			},
		},
		{
			desc: "locations.geojson degenerate exterior rings warn",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[`+
					`{"type":"Feature","id":"empty_ring","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[]]}},`+
					`{"type":"Feature","id":"empty_multi_ring","properties":{},`+
					`"geometry":{"type":"MultiPolygon","coordinates":[[[]]]}},`+
					`{"type":"Feature","id":"two_points","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,1]]]}}]}`,
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "empty_ring",
						Reason:     "exterior ring has 0 positions; at least 4 are required",
					}),
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "empty_multi_ring",
						Reason:     "exterior ring has 0 positions; at least 4 are required",
					}),
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "two_points",
						Reason:     "exterior ring has 2 positions; at least 4 are required",
					}),
				},
			},
		},
		{
			desc: "locations.geojson degenerate hole is dropped with a warning",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"holed","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,0]],[[1,1],[2,2]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "holed",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {4, 0}, {4, 4}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[4,0],[4,4],[0,0]],[[1,1],[2,2]]]}`),
						},
					},
				},
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						LocationID: "holed",
						Reason:     "dropped hole with 2 positions; at least 4 are required",
					}),
				},
			},
		},
		{
			desc: "locations.geojson feature without id warns",
			content: newZipBuilder().add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationInvalidGeometry{
						Reason: "feature has no id",
					}),
				},
			},
		},
		{
			desc: "location.geojson (singular) is ignored",
			content: newZipBuilder().add(
				"location.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"z","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{},
		},
		{
			desc: "zero-byte locations.geojson is treated as absent",
			content: newZipBuilder().add(
				"locations.geojson", "",
			).build(),
			expected: &Static{},
		},
		{
			desc: "stops.txt is optional when locations.geojson is present",
			content: newZipBuilder().remove("stops.txt").add(
				"locations.geojson",
				`{"type":"FeatureCollection","features":[{"type":"Feature","id":"z","properties":{},`+
					`"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}}]}`,
			).build(),
			expected: &Static{
				Locations: []Location{
					{
						Id: "z",
						Geometry: LocationGeometry{
							Type:     "Polygon",
							Polygons: [][][][2]float64{{{{0, 0}, {1, 0}, {1, 1}, {0, 0}}}},
							Raw:      json.RawMessage(`{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`),
						},
					},
				},
			},
		},
		{
			desc: "location groups with resolved members",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\nstop_id\nstop_2",
			).add(
				"location_groups.txt",
				"location_group_id,location_group_name",
				"g1,Group One",
				"g2,",
			).add(
				"location_group_stops.txt",
				"location_group_id,stop_id",
				"g1,stop_id",
				"g1,stop_2",
				"g2,stop_2",
			).build(),
			expected: &Static{
				Stops: []Stop{defaultStop, {Id: "stop_2"}},
				LocationGroups: []LocationGroup{
					{Id: "g1", Name: "Group One", Stops: []*Stop{&defaultStop, {Id: "stop_2"}}},
					{Id: "g2", Stops: []*Stop{{Id: "stop_2"}}},
				},
			},
		},
		{
			desc: "location group with unknown stop warns",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\nstop_id",
			).add(
				"location_groups.txt",
				"location_group_id\ng1",
			).add(
				"location_group_stops.txt",
				"location_group_id,stop_id",
				"g1,stop_id",
				"g1,nope",
			).build(),
			expected: &Static{
				Stops: []Stop{defaultStop},
				LocationGroups: []LocationGroup{
					{Id: "g1", Stops: []*Stop{&defaultStop}},
				},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.LocationGroupUnknownStop{GroupID: "g1", StopID: "nope"},
						File:          constants.LocationGroupStopsFile,
						RowNumber:     2,
						RowContent:    []string{"g1", "nope"},
						HeaderContent: []string{"location_group_id", "stop_id"},
					},
				},
			},
		},
		{
			desc: "membership rows for unknown groups are skipped",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id\nstop_id",
			).add(
				"location_group_stops.txt",
				"location_group_id,stop_id",
				"missing_group,stop_id",
			).build(),
			expected: &Static{
				Stops: []Stop{defaultStop},
				Warnings: []warnings.StaticWarning{{
					Kind:          warnings.LocationGroupUnknownGroup{GroupID: "missing_group", StopID: "stop_id"},
					File:          constants.LocationGroupStopsFile,
					RowNumber:     1,
					RowContent:    []string{"missing_group", "stop_id"},
					HeaderContent: []string{"location_group_id", "stop_id"},
				}},
			},
		},
		{
			desc: "header-only location group files yield nil",
			content: newZipBuilder().add(
				"location_groups.txt",
				"location_group_id,location_group_name",
			).add(
				"location_group_stops.txt",
				"location_group_id,stop_id",
			).build(),
			expected: &Static{},
		},
		{
			desc: "location groups file with missing columns",
			content: newZipBuilder().add(
				"location_groups.txt",
				"location_group_name\nGroup",
			).build(),
			expected: &Static{
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.MissingColumns{Columns: []string{"location_group_id"}},
						File:          constants.LocationGroupsFile,
						RowNumber:     0,
						RowContent:    []string{"location_group_name"},
						HeaderContent: []string{"location_group_name"},
					},
				},
			},
		},
		{
			desc: "header-only stops.txt parses to zero stops",
			content: newZipBuilder().add(
				"stops.txt", "stop_id,stop_name,stop_lat,stop_lon",
			).build(),
			expected: &Static{},
		},
		{
			desc: "trip",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\nroute_id,3",
			).add(
				"stops.txt",
				"stop_id\nstop_id",
			).add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"service_id,0,0,0,0,0,0,0,20220504,20220507",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,trip_headsign,trip_short_name,direction_id,block_id,wheelchair_accessible,bikes_allowed\n"+
					"route_id,service_id,a,b,c,1,block_id,0,2",
			).add(
				"stop_times.txt",
				"stop_id,trip_id,arrival_time,departure_time,stop_sequence,stop_headsign,pickup_type,drop_off_type,continuous_pickup,continuous_drop_off,shape_dist_traveled,timepoint\n"+
					"stop_id,a,04:05:06,13:14:15,50,b,0,1,2,3,0.25,1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:                &defaultRoute,
						Service:              &defaultService,
						ID:                   "a",
						Headsign:             "b",
						ShortName:            "c",
						DirectionId:          DirectionID_True,
						BlockID:              "block_id",
						WheelchairAccessible: WheelchairBoarding_NotSpecified,
						BikesAllowed:         BikesAllowed_NotAllowed,
						StopTimes: []ScheduledStopTime{
							{
								Stop:                  &defaultStop,
								Headsign:              "b",
								StopSequence:          50,
								ArrivalTime:           4*time.Hour + 5*time.Minute + 6*time.Second,
								DepartureTime:         13*time.Hour + 14*time.Minute + 15*time.Second,
								PickupType:            PickupDropOffPolicy_Yes,
								DropOffType:           PickupDropOffPolicy_No,
								ContinuousPickup:      PickupDropOffPolicy_PhoneAgency,
								ContinuousDropOff:     PickupDropOffPolicy_CoordinateWithDriver,
								ShapeDistanceTraveled: ptr(0.25),
								ExactTimes:            true,
							},
						},
					},
				},
			},
		},
		{
			desc: "stop time with only one of arrival and departure time",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\nroute_id,3",
			).add(
				"stops.txt",
				"stop_id\nstop_id",
			).add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"service_id,0,0,0,0,0,0,0,20220504,20220507",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id\nroute_id,service_id,a",
			).add(
				"stop_times.txt",
				"stop_id,trip_id,arrival_time,departure_time,stop_sequence",
				"stop_id,a,04:05:06,,1",
				"stop_id,a,,13:14:15,2",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "a",
						StopTimes: []ScheduledStopTime{
							{
								Stop:              &defaultStop,
								StopSequence:      1,
								ArrivalTime:       4*time.Hour + 5*time.Minute + 6*time.Second,
								DepartureTime:     4*time.Hour + 5*time.Minute + 6*time.Second,
								ContinuousPickup:  PickupDropOffPolicy_No,
								ContinuousDropOff: PickupDropOffPolicy_No,
								ExactTimes:        true,
							},
							{
								Stop:              &defaultStop,
								StopSequence:      2,
								ArrivalTime:       13*time.Hour + 14*time.Minute + 15*time.Second,
								DepartureTime:     13*time.Hour + 14*time.Minute + 15*time.Second,
								ContinuousPickup:  PickupDropOffPolicy_No,
								ContinuousDropOff: PickupDropOffPolicy_No,
								ExactTimes:        true,
							},
						},
					},
				},
			},
		},
		{
			desc: "trip with safe duration",
			content: newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type\nroute_id,3",
			).add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
					"service_id,0,0,0,0,0,0,0,20220504,20220507",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,safe_duration_factor,safe_duration_offset",
				"route_id,service_id,a,2,30",
				"route_id,service_id,b,,",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Trips: []ScheduledTrip{
					{
						Route:              &defaultRoute,
						Service:            &defaultService,
						ID:                 "a",
						SafeDurationFactor: ptr(2.0),
						SafeDurationOffset: ptr(30.0),
					},
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "b",
					},
				},
			},
		},
		{
			desc: "stop with spaces in lat/lon",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,stop_code,stop_name,stop_desc,zone_id,stop_lon,stop_lat,"+
					"stop_url,location_type,stop_timezone,wheelchair_boarding,platform_code\n"+
					"a,b,c,d,e, 1.5 , 2.5 ,f,1,g,1,h",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Code:               "b",
						Name:               "c",
						Description:        "d",
						ZoneId:             "e",
						Longitude:          ptr(1.5),
						Latitude:           ptr(2.5),
						Url:                "f",
						Type:               StopType_Station,
						Timezone:           "g",
						WheelchairBoarding: WheelchairBoarding_Possible,
						PlatformCode:       "h",
					},
				},
			},
		},
		{
			desc: "data with BOM",
			content: newZipBuilder().add(
				"stops.txt",
				"\xEF\xBB\xBFstop_id,stop_code,stop_name,stop_desc,zone_id,stop_lon,stop_lat,"+
					"stop_url,location_type,stop_timezone,wheelchair_boarding,platform_code\n"+
					"a,b,c,d,e,1.5,2.5,f,1,g,1,h",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Code:               "b",
						Name:               "c",
						Description:        "d",
						ZoneId:             "e",
						Longitude:          ptr(1.5),
						Latitude:           ptr(2.5),
						Url:                "f",
						Type:               StopType_Station,
						Timezone:           "g",
						WheelchairBoarding: WheelchairBoarding_Possible,
						PlatformCode:       "h",
					},
				},
			},
		},
		{
			desc: "empty shapes file",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,shape_id",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_id",
					},
				},
				Shapes: []Shape{},
				Warnings: []warnings.StaticWarning{
					{
						Kind: warnings.ReferenceNotFound{
							Entity: "trip", ID: "trip_id", Field: "shape_id", ReferenceID: "shape_id",
						},
						File:          constants.TripsFile,
						RowNumber:     1,
						RowContent:    []string{"route_id", "service_id", "trip_id", "shape_id"},
						HeaderContent: []string{"route_id", "service_id", "trip_id", "shape_id"},
					},
				},
			},
		},
		{
			desc: "single point shape",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
				"shape_1,1.5,2.5,1",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,shape_1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_id",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
								},
							},
						},
					},
				},
				Shapes: []Shape{
					{
						ID: "shape_1",
						Points: []ShapePoint{
							{
								Latitude:  1.5,
								Longitude: 2.5,
							},
						},
					},
				},
			},
		},
		{
			desc: "multi point shape",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
				"shape_1,1.5,2.5,1",
				"shape_1,2.5,3.5,2",
				"shape_1,3.5,4.5,3",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,shape_1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_id",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
								},
								{
									Latitude:  2.5,
									Longitude: 3.5,
								},
								{
									Latitude:  3.5,
									Longitude: 4.5,
								},
							},
						},
					},
				},
				Shapes: []Shape{
					{
						ID: "shape_1",
						Points: []ShapePoint{
							{
								Latitude:  1.5,
								Longitude: 2.5,
							},
							{
								Latitude:  2.5,
								Longitude: 3.5,
							},
							{
								Latitude:  3.5,
								Longitude: 4.5,
							},
						},
					},
				},
			},
		},
		{
			desc: "points not in row order",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
				"shape_1,3.5,4.5,3",
				"shape_1,2.5,3.5,2",
				"shape_1,1.5,2.5,1",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,shape_1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_id",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
								},
								{
									Latitude:  2.5,
									Longitude: 3.5,
								},
								{
									Latitude:  3.5,
									Longitude: 4.5,
								},
							},
						},
					},
				},
				Shapes: []Shape{
					{
						ID: "shape_1",
						Points: []ShapePoint{
							{
								Latitude:  1.5,
								Longitude: 2.5,
							},
							{
								Latitude:  2.5,
								Longitude: 3.5,
							},
							{
								Latitude:  3.5,
								Longitude: 4.5,
							},
						},
					},
				},
			},
		},
		{
			desc: "multiple shapes",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
				"shape_1,1.5,2.5,1",
				"shape_1,2.5,3.5,2",
				"shape_1,3.5,4.5,3",
				"shape_2,4.5,5.5,1",
				"shape_2,5.5,6.5,2",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_1,shape_1",
				"route_id,service_id,trip_2,shape_2",
				"route_id,service_id,trip_3,shape_1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_1",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
								},
								{
									Latitude:  2.5,
									Longitude: 3.5,
								},
								{
									Latitude:  3.5,
									Longitude: 4.5,
								},
							},
						},
					},
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_2",
						Shape: &Shape{
							ID: "shape_2",
							Points: []ShapePoint{
								{
									Latitude:  4.5,
									Longitude: 5.5,
								},
								{
									Latitude:  5.5,
									Longitude: 6.5,
								},
							},
						},
					},
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_3",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
								},
								{
									Latitude:  2.5,
									Longitude: 3.5,
								},
								{
									Latitude:  3.5,
									Longitude: 4.5,
								},
							},
						},
					},
				},
				Shapes: []Shape{
					{
						ID: "shape_1",
						Points: []ShapePoint{
							{
								Latitude:  1.5,
								Longitude: 2.5,
							},
							{
								Latitude:  2.5,
								Longitude: 3.5,
							},
							{
								Latitude:  3.5,
								Longitude: 4.5,
							},
						},
					},
					{
						ID: "shape_2",
						Points: []ShapePoint{
							{
								Latitude:  4.5,
								Longitude: 5.5,
							},
							{
								Latitude:  5.5,
								Longitude: 6.5,
							},
						},
					},
				},
			},
		},
		{
			desc: "shape dist traveled",
			content: newZipBuilderWithDefaults().add(
				"shapes.txt",
				"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
				"shape_1,1.5,2.5,1,0",
				"shape_1,2.5,3.5,2,",
				"shape_1,3.5,4.5,3,20",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_1,shape_1",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						Route:   &defaultRoute,
						Service: &defaultService,
						ID:      "trip_1",
						Shape: &Shape{
							ID: "shape_1",
							Points: []ShapePoint{
								{
									Latitude:  1.5,
									Longitude: 2.5,
									Distance:  ptr(float64(0)),
								},
								{
									Latitude:  2.5,
									Longitude: 3.5,
								},
								{
									Latitude:  3.5,
									Longitude: 4.5,
									Distance:  ptr(float64(20)),
								},
							},
						},
					},
				},
				Shapes: []Shape{
					{
						ID: "shape_1",
						Points: []ShapePoint{
							{
								Latitude:  1.5,
								Longitude: 2.5,
								Distance:  ptr(float64(0)),
							},
							{
								Latitude:  2.5,
								Longitude: 3.5,
							},
							{
								Latitude:  3.5,
								Longitude: 4.5,
								Distance:  ptr(float64(20)),
							},
						},
					},
				},
			},
		},
		{
			desc: "empty frequencies",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips:    []ScheduledTrip{defaultTrip},
			},
		},
		{
			// csv.New rejects a file with no header row; an empty optional file
			// must be treated as absent rather than aborting the whole parse.
			desc: "zero-byte optional file is treated as absent",
			content: newZipBuilder().add(
				"frequencies.txt", "",
			).build(),
			expected: &Static{},
		},
		{
			desc: "frequencies",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs,exact_times",
				"trip_1,00:00:00,01:00:00,180,1",
				"trip_2,01:00:00,02:00:00,300,0",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id",
				"route_id,service_id,trip_1",
				"route_id,service_id,trip_2",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      "trip_1",
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  0 * time.Hour,
								EndTime:    1 * time.Hour,
								Headway:    3 * time.Minute,
								ExactTimes: ScheduleBased,
							},
						},
					},
					{
						ID:      "trip_2",
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  1 * time.Hour,
								EndTime:    2 * time.Hour,
								Headway:    5 * time.Minute,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
			},
		},
		{
			desc: "frequencies without exact times",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs",
				"trip_id,00:00:00,01:00:00,180",
			).add(
				"trips.txt",
				"route_id,service_id,trip_id",
				"route_id,service_id,trip_id",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      defaultTrip.ID,
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  0 * time.Hour,
								EndTime:    1 * time.Hour,
								Headway:    3 * time.Minute,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
			},
		},
		{
			desc: "frequencies with padded headway_secs",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs",
				"trip_id,00:00:00,01:00:00, 5 ",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      defaultTrip.ID,
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  0 * time.Hour,
								EndTime:    1 * time.Hour,
								Headway:    5 * time.Second,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
			},
		},
		{
			desc: "frequencies with blank exact times",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs,exact_times",
				"trip_id,00:00:00,01:00:00,180,",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      defaultTrip.ID,
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  0 * time.Hour,
								EndTime:    1 * time.Hour,
								Headway:    3 * time.Minute,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
			},
		},
		{
			desc: "frequencies with a non-positive headway_secs",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs",
				"trip_id,00:00:00,01:00:00,0",
				"trip_id,01:00:00,02:00:00,-60",
				"trip_id,02:00:00,03:00:00,180",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      defaultTrip.ID,
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  2 * time.Hour,
								EndTime:    3 * time.Hour,
								Headway:    3 * time.Minute,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
				Warnings: []warnings.StaticWarning{
					{
						Kind:          warnings.RecordSkipped{Entity: "frequency", ID: "trip_id", Reason: `headway_secs "0" must be a positive integer`},
						File:          constants.FrequenciesFile,
						RowNumber:     1,
						RowContent:    []string{"trip_id", "00:00:00", "01:00:00", "0"},
						HeaderContent: []string{"trip_id", "start_time", "end_time", "headway_secs"},
					},
					{
						Kind:          warnings.RecordSkipped{Entity: "frequency", ID: "trip_id", Reason: `headway_secs "-60" must be a positive integer`},
						File:          constants.FrequenciesFile,
						RowNumber:     2,
						RowContent:    []string{"trip_id", "01:00:00", "02:00:00", "-60"},
						HeaderContent: []string{"trip_id", "start_time", "end_time", "headway_secs"},
					},
				},
			},
		},
		{
			desc: "frequencies with missing trip",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs",
				"some_trip,00:00:00,01:00:00,180",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips:    []ScheduledTrip{defaultTrip},
				Warnings: []warnings.StaticWarning{{
					Kind:          warnings.RecordSkipped{Entity: "frequency", ID: "some_trip", Reason: "references an unknown trip_id"},
					File:          constants.FrequenciesFile,
					RowNumber:     1,
					RowContent:    []string{"some_trip", "00:00:00", "01:00:00", "180"},
					HeaderContent: []string{"trip_id", "start_time", "end_time", "headway_secs"},
				}},
			},
		},
		{
			desc: "trip with multiple frequencies",
			content: newZipBuilderWithDefaults().add(
				"frequencies.txt",
				"trip_id,start_time,end_time,headway_secs,exact_times",
				"trip_id,00:00:00,01:00:00,180,1",
				"trip_id,01:00:00,02:00:00,300,0",
			).build(),
			expected: &Static{
				Agencies: []Agency{defaultAgency},
				Routes:   []Route{defaultRoute},
				Services: []Service{defaultService},
				Stops:    []Stop{defaultStop},
				Trips: []ScheduledTrip{
					{
						ID:      defaultTrip.ID,
						Route:   &defaultRoute,
						Service: &defaultService,
						Frequencies: []Frequency{
							{
								StartTime:  0 * time.Hour,
								EndTime:    1 * time.Hour,
								Headway:    3 * time.Minute,
								ExactTimes: ScheduleBased,
							},
							{
								StartTime:  1 * time.Hour,
								EndTime:    2 * time.Hour,
								Headway:    5 * time.Minute,
								ExactTimes: FrequencyBased,
							},
						},
					},
				},
			},
		},
		{
			desc: "stop inherits parent wheelchair boarding, accessible",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station,wheelchair_boarding",
				"a,,b,",
				"b,1,,1",
			).build(),
			opts: ParseStaticOptions{
				InheritWheelchairBoarding: true,
			},
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Type:               StopType_Stop,
						Parent:             &Stop{Id: "b", WheelchairBoarding: WheelchairBoarding_Possible, Type: StopType_Station},
						WheelchairBoarding: WheelchairBoarding_Possible,
					},
					{
						Id:                 "b",
						Type:               StopType_Station,
						WheelchairBoarding: WheelchairBoarding_Possible,
					},
				},
			},
		},
		{
			desc: "stop inherits parent wheelchair boarding, inaccessible",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station,wheelchair_boarding",
				"a,,b,",
				"b,1,,2",
			).build(),
			opts: ParseStaticOptions{
				InheritWheelchairBoarding: true,
			},
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Type:               StopType_Stop,
						Parent:             &Stop{Id: "b", WheelchairBoarding: WheelchairBoarding_NotPossible, Type: StopType_Station},
						WheelchairBoarding: WheelchairBoarding_NotPossible,
					},
					{
						Id:                 "b",
						Type:               StopType_Station,
						WheelchairBoarding: WheelchairBoarding_NotPossible,
					},
				},
			},
		},
		{
			desc: "stop doesn't inherit parent wheelchair boarding when option is false",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station,wheelchair_boarding",
				"a,,b,",
				"b,1,,1",
			).build(),
			opts: ParseStaticOptions{
				InheritWheelchairBoarding: false,
			},
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Type:               StopType_Stop,
						Parent:             &Stop{Id: "b", WheelchairBoarding: WheelchairBoarding_Possible, Type: StopType_Station},
						WheelchairBoarding: WheelchairBoarding_NotSpecified,
					},
					{
						Id:                 "b",
						Type:               StopType_Station,
						WheelchairBoarding: WheelchairBoarding_Possible,
					},
				},
			},
		},
		{
			desc: "stop doesn't inherit parent wheelchair boarding by default",
			content: newZipBuilder().add(
				"stops.txt",
				"stop_id,location_type,parent_station,wheelchair_boarding",
				"a,,b,",
				"b,1,,1",
			).build(),
			expected: &Static{
				Stops: []Stop{
					{
						Id:                 "a",
						Type:               StopType_Stop,
						Parent:             &Stop{Id: "b", WheelchairBoarding: WheelchairBoarding_Possible, Type: StopType_Station},
						WheelchairBoarding: WheelchairBoarding_NotSpecified,
					},
					{
						Id:                 "b",
						Type:               StopType_Station,
						WheelchairBoarding: WheelchairBoarding_Possible,
					},
				},
			},
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			actual, err := ParseStatic(tc.content, tc.opts)
			if err != nil {
				t.Errorf("error when parsing: %s", err)
			}
			if diff := cmp.Diff(actual, tc.expected); diff != "" {
				t.Errorf("not the same: \ngot: %+v != \nwant:%+v\ndiff:%s", actual, tc.expected, diff)
			}
		})
	}
}

// stopID, routeID and tripID return the ID of a possibly nil reference.
func stopID(s *Stop) string {
	if s == nil {
		return ""
	}
	return s.Id
}

func routeID(r *Route) string {
	if r == nil {
		return ""
	}
	return r.Id
}

func tripID(t *ScheduledTrip) string {
	if t == nil {
		return ""
	}
	return t.ID
}

type zipBuilder struct {
	m map[string]string
}

func newZipBuilder() *zipBuilder {
	return (&zipBuilder{m: map[string]string{}}).add(
		"agency.txt", "agency_id,agency_name,agency_url,agency_timezone",
	).add(
		"routes.txt", "route_id,route_type",
	).add(
		"stops.txt", "stop_id",
	).add(
		"transfers.txt", "from_stop_id,to_stop_id",
	).add(
		"trips.txt", "route_id,service_id,trip_id",
	).add(
		"stop_times.txt", "stop_id,trip_id,stop_sequence",
	)
}

func newZipBuilderWithDefaults() *zipBuilder {
	return newZipBuilder().add(
		"agency.txt",
		"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
	).add(
		"routes.txt",
		"route_id,route_type\nroute_id,3",
	).add(
		"stops.txt",
		"stop_id\nstop_id",
	).add(
		"calendar.txt",
		"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date\n"+
			"service_id,0,0,0,0,0,0,0,20220504,20220507",
	).add(
		"stop_times.txt",
		"stop_id,trip_id,arrival_time,departure_time,stop_sequence,stop_headsign\n"+
			"stop_id,a,04:05:06,13:14:15,50,b",
	).add(
		"trips.txt",
		"route_id,service_id,trip_id\nroute_id,service_id,trip_id")
}

func (z *zipBuilder) add(fileName string, fileContent ...string) *zipBuilder {
	z.m[fileName] = strings.Join(fileContent, "\n")
	return z
}

func (z *zipBuilder) remove(fileName string) *zipBuilder {
	delete(z.m, fileName)
	return z
}

func (z *zipBuilder) build() []byte {
	var b bytes.Buffer
	zipWriter := zip.NewWriter(&b)
	for fileName, fileContent := range z.m {
		fileWriter, err := zipWriter.Create(fileName)
		if err != nil {
			panic(err)
		}
		if _, err := io.Copy(fileWriter, bytes.NewBufferString(fileContent)); err != nil {
			panic(err)
		}
	}
	if err := zipWriter.Close(); err != nil {
		panic(err)
	}
	return b.Bytes()
}

func ptr[T any](t T) *T {
	return &t
}

func TestParseStatic_PickupDropOffTypeDefaults(t *testing.T) {
	const header = "stop_id,trip_id,arrival_time,departure_time,stop_sequence"

	for _, tc := range []struct {
		desc            string
		stopTimes       []string
		expectedPickup  PickupDropOffPolicy
		expectedDropOff PickupDropOffPolicy
	}{
		{
			desc: "columns absent",
			stopTimes: []string{
				header,
				"stop_id,trip_id,04:05:06,13:14:15,50",
			},
			expectedPickup:  PickupDropOffPolicy_Yes,
			expectedDropOff: PickupDropOffPolicy_Yes,
		},
		{
			desc: "columns present but blank",
			stopTimes: []string{
				header + ",pickup_type,drop_off_type",
				"stop_id,trip_id,04:05:06,13:14:15,50,,",
			},
			expectedPickup:  PickupDropOffPolicy_Yes,
			expectedDropOff: PickupDropOffPolicy_Yes,
		},
		{
			desc: "explicit zero",
			stopTimes: []string{
				header + ",pickup_type,drop_off_type",
				"stop_id,trip_id,04:05:06,13:14:15,50,0,0",
			},
			expectedPickup:  PickupDropOffPolicy_Yes,
			expectedDropOff: PickupDropOffPolicy_Yes,
		},
		{
			desc: "explicit one is still not allowed",
			stopTimes: []string{
				header + ",pickup_type,drop_off_type",
				"stop_id,trip_id,04:05:06,13:14:15,50,1,1",
			},
			expectedPickup:  PickupDropOffPolicy_No,
			expectedDropOff: PickupDropOffPolicy_No,
		},
		{
			desc: "restricted policies are preserved",
			stopTimes: []string{
				header + ",pickup_type,drop_off_type",
				"stop_id,trip_id,04:05:06,13:14:15,50,2,3",
			},
			expectedPickup:  PickupDropOffPolicy_PhoneAgency,
			expectedDropOff: PickupDropOffPolicy_CoordinateWithDriver,
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add("stop_times.txt", tc.stopTimes...).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if len(static.Trips) != 1 || len(static.Trips[0].StopTimes) != 1 {
				t.Fatalf("got %d trips, want exactly 1 trip holding exactly 1 stop time", len(static.Trips))
			}

			stopTime := static.Trips[0].StopTimes[0]
			if stopTime.PickupType != tc.expectedPickup {
				t.Errorf("PickupType = %v, want %v", stopTime.PickupType, tc.expectedPickup)
			}
			if stopTime.DropOffType != tc.expectedDropOff {
				t.Errorf("DropOffType = %v, want %v", stopTime.DropOffType, tc.expectedDropOff)
			}
		})
	}
}

func TestParseStatic_CarsAllowed(t *testing.T) {
	const header = "route_id,service_id,trip_id"

	for _, tc := range []struct {
		desc     string
		trips    []string
		expected CarsAllowed
	}{
		{
			desc: "column absent",
			trips: []string{
				header,
				"route_id,service_id,trip_id",
			},
			expected: CarsAllowed_NotSpecified,
		},
		{
			desc: "column present but blank",
			trips: []string{
				header + ",cars_allowed",
				"route_id,service_id,trip_id,",
			},
			expected: CarsAllowed_NotSpecified,
		},
		{
			desc: "explicit zero",
			trips: []string{
				header + ",cars_allowed",
				"route_id,service_id,trip_id,0",
			},
			expected: CarsAllowed_NotSpecified,
		},
		{
			desc: "allowed",
			trips: []string{
				header + ",cars_allowed",
				"route_id,service_id,trip_id,1",
			},
			expected: CarsAllowed_Allowed,
		},
		{
			desc: "not allowed",
			trips: []string{
				header + ",cars_allowed",
				"route_id,service_id,trip_id,2",
			},
			expected: CarsAllowed_NotAllowed,
		},
		{
			desc: "unrecognized value",
			trips: []string{
				header + ",cars_allowed",
				"route_id,service_id,trip_id,7",
			},
			expected: CarsAllowed_NotSpecified,
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add("trips.txt", tc.trips...).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if len(static.Trips) != 1 {
				t.Fatalf("got %d trips, want exactly 1", len(static.Trips))
			}

			if got := static.Trips[0].CarsAllowed; got != tc.expected {
				t.Errorf("CarsAllowed = %v, want %v", got, tc.expected)
			}
		})
	}
}

func TestParseStatic_ShapeRowWithUnparsableValueIsSkipped(t *testing.T) {
	const header = "shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence"

	for _, tc := range []struct {
		desc   string
		badRow string
	}{
		{
			desc:   "lat not a number",
			badRow: "sh1,abc,2.1,2",
		},
		{
			desc:   "lon not a number",
			badRow: "sh1,1.1,abc,2",
		},
		{
			desc:   "sequence not a number",
			badRow: "sh1,1.1,2.1,abc",
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add(
				"trips.txt",
				"route_id,service_id,trip_id,shape_id",
				"route_id,service_id,trip_id,sh1",
			).add(
				"shapes.txt",
				header,
				"sh1,1.0,2.0,1",
				tc.badRow,
				"sh1,1.2,2.2,4",
			).build()

			want := []Shape{{
				ID: "sh1",
				Points: []ShapePoint{
					{Latitude: 1.0, Longitude: 2.0},
					{Latitude: 1.2, Longitude: 2.2},
				},
			}}

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if diff := cmp.Diff(want, static.Shapes); diff != "" {
				t.Errorf("ParseStatic shapes got != want, diff=%s", diff)
			}

			streamed := streamedStatic(t, content, ParseStaticOptions{})
			if diff := cmp.Diff(want, streamed.Shapes); diff != "" {
				t.Errorf("ParseStaticStream shapes got != want, diff=%s", diff)
			}
		})
	}
}

func TestParseStatic_ShapeSequenceWithSpacesIsKept(t *testing.T) {
	content := newZipBuilderWithDefaults().add(
		"trips.txt",
		"route_id,service_id,trip_id,shape_id",
		"route_id,service_id,trip_id,sh1",
	).add(
		"shapes.txt",
		"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence",
		"sh1,1.0,2.0,1",
		"sh1,1.1,2.1, 3 ",
		"sh1,1.2,2.2,4",
	).build()

	want := []Shape{{
		ID: "sh1",
		Points: []ShapePoint{
			{Latitude: 1.0, Longitude: 2.0},
			{Latitude: 1.1, Longitude: 2.1},
			{Latitude: 1.2, Longitude: 2.2},
		},
	}}

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	if diff := cmp.Diff(want, static.Shapes); diff != "" {
		t.Errorf("ParseStatic shapes got != want, diff=%s", diff)
	}

	streamed := streamedStatic(t, content, ParseStaticOptions{})
	if diff := cmp.Diff(want, streamed.Shapes); diff != "" {
		t.Errorf("ParseStaticStream shapes got != want, diff=%s", diff)
	}
}

func TestParseStatic_ContinuousPickupDropOffDefaultToNo(t *testing.T) {
	// GTFS defaults continuous_pickup/continuous_drop_off to 1 (No), unlike
	// pickup_type/drop_off_type which default to 0 (Yes). This pins that
	// difference so the two fields do not get "fixed" together. Both the
	// absent-column case and the present-but-blank-cell case must default to No.
	for _, tc := range []struct {
		desc      string
		stopTimes []string
	}{
		{
			desc: "absent columns default to No",
			stopTimes: []string{
				"stop_id,trip_id,arrival_time,departure_time,stop_sequence",
				"stop_id,trip_id,04:05:06,13:14:15,50",
			},
		},
		{
			desc: "blank cells default to No",
			stopTimes: []string{
				"stop_id,trip_id,arrival_time,departure_time,stop_sequence,continuous_pickup,continuous_drop_off",
				"stop_id,trip_id,04:05:06,13:14:15,50,,",
			},
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add("stop_times.txt", tc.stopTimes...).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}

			stopTime := static.Trips[0].StopTimes[0]
			if stopTime.ContinuousPickup != PickupDropOffPolicy_No {
				t.Errorf("ContinuousPickup = %v, want %v", stopTime.ContinuousPickup, PickupDropOffPolicy_No)
			}
			if stopTime.ContinuousDropOff != PickupDropOffPolicy_No {
				t.Errorf("ContinuousDropOff = %v, want %v", stopTime.ContinuousDropOff, PickupDropOffPolicy_No)
			}
		})
	}
}

func TestParseStatic_StopTimeForUnknownTripIsSkipped(t *testing.T) {
	// The unknown trip's row follows a known trip's row, so the parser has
	// already started filling a trip when it meets the unknown ID.
	feed := newZipBuilderWithDefaults().add(
		"stop_times.txt",
		"stop_id,trip_id,arrival_time,departure_time,stop_sequence",
		"stop_id,trip_id,04:05:06,04:05:06,1",
		"stop_id,no_such_trip,04:06:06,04:06:06,2",
		"stop_id,trip_id,04:07:06,04:07:06,3",
	).build()

	result, err := ParseStatic(feed, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic: %s", err)
	}
	if len(result.Trips) != 1 {
		t.Fatalf("got %d trips, want 1", len(result.Trips))
	}
	var sequences []int
	for _, st := range result.Trips[0].StopTimes {
		sequences = append(sequences, st.StopSequence)
	}
	if diff := cmp.Diff([]int{1, 3}, sequences); diff != "" {
		t.Errorf("stop sequences (-want +got):\n%s", diff)
	}
}

func TestParseStatic_WarningRowContentSurvivesLaterRows(t *testing.T) {
	// csv.File reuses its row storage, so a warning raised on a row that is
	// not the last one in its file must hold its own copy of the row.
	content := newZipBuilder().add(
		"stops.txt",
		"stop_id\nstop_id",
	).add(
		"location_groups.txt",
		"location_group_id\ng1",
	).add(
		"location_group_stops.txt",
		"location_group_id,stop_id",
		"g1,nope",
		"g1,stop_id",
	).build()

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	if len(static.Warnings) != 1 {
		t.Fatalf("got warnings %+v, want exactly one", static.Warnings)
	}
	if diff := cmp.Diff(static.Warnings[0].RowContent, []string{"g1", "nope"}); diff != "" {
		t.Errorf("RowContent mismatch (-got +want):\n%s", diff)
	}
}

func TestParseStatic_StopsFileRequiredWithoutLocations(t *testing.T) {
	content := newZipBuilder().remove("stops.txt").build()

	_, err := ParseStatic(content, ParseStaticOptions{})
	if err == nil {
		t.Fatal("ParseStatic() got nil error, want an error because stops.txt is missing")
	}
	if want := `no "stops.txt" file in GTFS static feed`; err.Error() != want {
		t.Errorf("ParseStatic() error = %q, want %q", err.Error(), want)
	}
}

func TestParseStatic_MalformedLocationsFileIsIgnoredWithWarning(t *testing.T) {
	for _, tc := range []struct {
		desc       string
		content    string
		wantReason string
	}{
		{desc: "not json", content: "{", wantReason: "unexpected end of JSON input"},
		{desc: "not a feature collection", content: `{"type":"Feature","features":[]}`, wantReason: `expected a FeatureCollection, got "Feature"`},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add("locations.geojson", tc.content).build()
			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if len(static.Trips) != 1 || len(static.Stops) != 1 {
				t.Errorf("got %d trips and %d stops, want the fixed-route data to survive a broken locations.geojson", len(static.Trips), len(static.Stops))
			}
			if len(static.Locations) != 0 {
				t.Errorf("got %d locations, want 0", len(static.Locations))
			}
			want := warnings.NewFileWarning(constants.LocationsGeoJSONFile, warnings.LocationsFileInvalid{Reason: tc.wantReason})
			found := false
			for _, w := range static.Warnings {
				found = found || cmp.Equal(w, want)
			}
			if !found {
				t.Errorf("Warnings = %v, want one equal to %v", static.Warnings, want)
			}
		})
	}
}

func TestParseStatic_LocationsFeatureQuirks(t *testing.T) {
	polygon := `"geometry":{"type":"Polygon","coordinates":[[[0,0],[1,0],[1,1],[0,0]]]}`
	content := newZipBuilder().add("locations.geojson",
		`{"type":"featurecollection","features":[`+
			`{"type":"Feature","id":"array_props","properties":[],`+polygon+`},`+
			`{"type":"Feature","id":["not","scalar"],"properties":{},"geometry":7},`+
			`{"type":"Feature","id":"kept","properties":{"stop_name":"Kept"},`+polygon+`}]}`,
	).build()

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	var gotIDs []string
	for _, location := range static.Locations {
		gotIDs = append(gotIDs, location.Id)
	}
	if diff := cmp.Diff(gotIDs, []string{"array_props", "kept"}); diff != "" {
		t.Errorf("location ids mismatch (-got +want):\n%s", diff)
	}
	if static.Locations[1].Name != "Kept" {
		t.Errorf("Name = %q, want %q", static.Locations[1].Name, "Kept")
	}
}

func TestParseStopType(t *testing.T) {
	for _, tc := range []struct {
		in     string
		want   StopType
		wantOK bool
	}{
		{"", StopType_Stop, true},
		{"0", StopType_Stop, true},
		{"1", StopType_Station, true},
		{"2", StopType_EntranceOrExit, true},
		{"3", StopType_GenericNode, true},
		{"4", StopType_BoardingArea, true},
		{" 1", StopType_Station, true},
		{"4 ", StopType_BoardingArea, true},
		{"5", StopType_Stop, false},
		{"-1", StopType_Stop, false},
		{"1.0", StopType_Stop, false},
		{"abc", StopType_Stop, false},
	} {
		got, ok := parseStopType(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("parseStopType(%q) = %s, %t, want %s, %t", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestParseStatic_PaddedStopSequenceIsKept(t *testing.T) {
	content := newZipBuilderWithDefaults().add(
		"stops.txt",
		"stop_id",
		"s1",
		"s2",
	).add(
		"stop_times.txt",
		"trip_id,stop_id,arrival_time,departure_time,stop_sequence",
		"trip_id,s2,08:10:00,08:10:00, 10 ",
		"trip_id,s1,08:00:00,08:00:00,2",
	).build()

	for _, tc := range []struct {
		desc string
		mode StopTimesMode
	}{
		{"full stop times", StopTimesFull},
		{"stops only", StopTimesStopsOnly},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			static, err := ParseStatic(content, ParseStaticOptions{StopTimes: tc.mode})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			trip := static.Trips[0]
			var got []string
			var gotSequences []int
			if tc.mode == StopTimesFull {
				for _, st := range trip.StopTimes {
					got = append(got, st.Stop.Id)
					gotSequences = append(gotSequences, st.StopSequence)
				}
				if diff := cmp.Diff([]int{2, 10}, gotSequences); diff != "" {
					t.Errorf("stop sequences got != want, diff=%s", diff)
				}
			} else {
				for _, stop := range trip.Stops {
					got = append(got, stop.Id)
				}
			}
			if diff := cmp.Diff([]string{"s1", "s2"}, got); diff != "" {
				t.Errorf("trip stops got != want, diff=%s", diff)
			}
		})
	}
}

func TestParseStatic_PaddedRouteSortOrderIsKept(t *testing.T) {
	content := newZipBuilder().add(
		"agency.txt",
		"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
	).add(
		"routes.txt",
		"route_id,route_type,route_sort_order\na,3, 5 ",
	).build()

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	if diff := cmp.Diff(ptr(int32(5)), static.Routes[0].SortOrder); diff != "" {
		t.Errorf("route sort order got != want, diff=%s", diff)
	}
}

func TestParseStatic_RouteSortOrderOverflowReturnsNil(t *testing.T) {
	for _, value := range []string{"2147483648", "-2147483649"} {
		t.Run(value, func(t *testing.T) {
			content := newZipBuilder().add(
				"agency.txt",
				"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
			).add(
				"routes.txt",
				"route_id,route_type,route_sort_order\na,3,"+value,
			).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if static.Routes[0].SortOrder != nil {
				t.Errorf("route sort order got %v, want nil for out-of-range int32", *static.Routes[0].SortOrder)
			}
		})
	}
}

func TestParseStatic_PaddedCalendarDayFlags(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  bool
	}{
		{value: " 1 ", want: true},
		{value: " 0 ", want: false},
	} {
		t.Run(tc.value, func(t *testing.T) {
			content := newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
				"service_id,"+strings.Repeat(tc.value+",", 7)+"20220504,20220507",
			).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			want := []Service{{
				Id:        "service_id",
				Monday:    tc.want,
				Tuesday:   tc.want,
				Wednesday: tc.want,
				Thursday:  tc.want,
				Friday:    tc.want,
				Saturday:  tc.want,
				Sunday:    tc.want,
				StartDate: may4,
				EndDate:   may7,
			}}
			if diff := cmp.Diff(want, static.Services); diff != "" {
				t.Errorf("services got != want, diff=%s", diff)
			}
		})
	}
}

func TestParseStatic_InvalidCalendarDatesAreReportedAsWarnings(t *testing.T) {
	const calendarHeader = "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date"
	const exceptionHeader = "service_id,date,exception_type"
	for _, tc := range []struct {
		desc        string
		content     []byte
		want        Service
		wantWarning warnings.CalendarInvalidDate
		file        constants.StaticFile
	}{
		{
			desc: "invalid start_date",
			content: newZipBuilder().add(
				"calendar.txt", calendarHeader,
				"invalid_start,1,0,0,0,0,0,0,not-a-date,20220507",
				"service_id,1,0,0,0,0,0,0,20220504,20220507",
			).build(),
			want:        Service{Id: "service_id", Monday: true, StartDate: may4, EndDate: may7},
			wantWarning: warnings.CalendarInvalidDate{ServiceID: "invalid_start", Column: "start_date", Value: "not-a-date"},
			file:        constants.CalendarFile,
		},
		{
			desc: "invalid end_date",
			content: newZipBuilder().add(
				"calendar.txt", calendarHeader,
				"invalid_end,1,0,0,0,0,0,0,20220504,20220230",
				"service_id,1,0,0,0,0,0,0,20220504,20220507",
			).build(),
			want:        Service{Id: "service_id", Monday: true, StartDate: may4, EndDate: may7},
			wantWarning: warnings.CalendarInvalidDate{ServiceID: "invalid_end", Column: "end_date", Value: "20220230"},
			file:        constants.CalendarFile,
		},
		{
			desc: "invalid added date",
			content: newZipBuilder().add(
				"calendar_dates.txt", exceptionHeader,
				"invalid_added,20221301,1",
				"service_id,20220504,1",
				"service_id,20220507,2",
			).build(),
			want:        Service{Id: "service_id", StartDate: may4, EndDate: may7, AddedDates: []time.Time{may4}, RemovedDates: []time.Time{may7}},
			wantWarning: warnings.CalendarInvalidDate{ServiceID: "invalid_added", Column: "date", Value: "20221301"},
			file:        constants.CalendarDatesFile,
		},
		{
			desc: "invalid removed date",
			content: newZipBuilder().add(
				"calendar_dates.txt", exceptionHeader,
				"invalid_removed,20221301,2",
				"service_id,20220504,1",
				"service_id,20220507,2",
			).build(),
			want:        Service{Id: "service_id", StartDate: may4, EndDate: may7, AddedDates: []time.Time{may4}, RemovedDates: []time.Time{may7}},
			wantWarning: warnings.CalendarInvalidDate{ServiceID: "invalid_removed", Column: "date", Value: "20221301"},
			file:        constants.CalendarDatesFile,
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			static, err := ParseStatic(tc.content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if diff := cmp.Diff([]Service{tc.want}, static.Services); diff != "" {
				t.Errorf("services got != want, diff=%s", diff)
			}
			found := false
			for _, warning := range static.Warnings {
				if warning.Kind == tc.wantWarning && warning.File == tc.file {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("warnings = %+v, want %v for %s", static.Warnings, tc.wantWarning, tc.file)
			}
		})
	}
}

func TestParseStatic_ValidCalendarDatesDoNotWarn(t *testing.T) {
	for _, tc := range []struct {
		desc    string
		padding string
	}{
		{desc: "ordinary"},
		{desc: "whitespace padded", padding: " "},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			startDate := tc.padding + "20220504" + tc.padding
			endDate := tc.padding + "20220507" + tc.padding
			content := newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
				"service_id,1,0,0,0,0,0,0,"+startDate+","+endDate,
			).add(
				"calendar_dates.txt",
				"service_id,date,exception_type",
				"service_id,"+startDate+",1",
				"service_id,"+endDate+",2",
			).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			want := []Service{{Id: "service_id", Monday: true, StartDate: may4, EndDate: may7, AddedDates: []time.Time{may4}, RemovedDates: []time.Time{may7}}}
			if diff := cmp.Diff(want, static.Services); diff != "" {
				t.Errorf("services got != want, diff=%s", diff)
			}
			for _, warning := range static.Warnings {
				if _, ok := warning.Kind.(warnings.CalendarInvalidDate); ok {
					t.Errorf("unexpected calendar date warning: %+v", warning)
				}
			}
		})
	}
}

func TestParseStatic_PaddedCalendarDatesAreKept(t *testing.T) {
	for _, tc := range []struct {
		desc    string
		content []byte
		want    Service
	}{
		{
			desc: "calendar start_date and end_date",
			content: newZipBuilder().add(
				"calendar.txt",
				"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
				"service_id,1,0,0,0,0,0,0, 20220504 , 20220507 ",
			).build(),
			want: Service{Id: "service_id", Monday: true, StartDate: may4, EndDate: may7},
		},
		{
			desc: "calendar_dates date",
			content: newZipBuilder().add(
				"calendar_dates.txt",
				"service_id,date,exception_type",
				"service_id, 20220504 ,1",
			).build(),
			want: Service{Id: "service_id", StartDate: may4, EndDate: may4, AddedDates: []time.Time{may4}},
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			static, err := ParseStatic(tc.content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if diff := cmp.Diff([]Service{tc.want}, static.Services); diff != "" {
				t.Errorf("services got != want, diff=%s", diff)
			}
		})
	}
}

func TestParseStatic_PaddedCalendarDateExceptionTypes(t *testing.T) {
	content := newZipBuilder().add(
		"calendar_dates.txt",
		"service_id,date,exception_type",
		"service_id,20220504, 1 ",
		"service_id,20220507, 2 ",
	).build()

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	want := []Service{{
		Id:           "service_id",
		StartDate:    may4,
		EndDate:      may7,
		AddedDates:   []time.Time{may4},
		RemovedDates: []time.Time{may7},
	}}
	if diff := cmp.Diff(want, static.Services); diff != "" {
		t.Errorf("services got != want, diff=%s", diff)
	}
}

func TestParseStatic_PaddedEnumCellsAreKept(t *testing.T) {
	content := newZipBuilder().add(
		"agency.txt",
		"agency_id,agency_name,agency_url,agency_timezone\na,b,c,d",
	).add(
		"routes.txt",
		"route_id,route_type",
		"route_id, 3 ",
	).add(
		"stops.txt",
		"stop_id",
		"s1",
	).add(
		"calendar.txt",
		"service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date",
		"service_id,0,0,0,0,0,0,0,20220504,20220507",
	).add(
		"trips.txt",
		"route_id,service_id,trip_id,direction_id",
		"route_id,service_id,trip_id, 0 ",
	).add(
		"stop_times.txt",
		"trip_id,stop_id,arrival_time,departure_time,stop_sequence,pickup_type,drop_off_type,timepoint",
		"trip_id,s1,08:00:00,08:00:00,1, 0 , 0 , 0 ",
	).build()

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	if got := static.Routes[0].Type; got != RouteType_Bus {
		t.Errorf("route type got %v, want %v", got, RouteType_Bus)
	}
	trip := static.Trips[0]
	if got := trip.DirectionId; got != DirectionID_False {
		t.Errorf("trip direction id got %v, want %v", got, DirectionID_False)
	}
	st := trip.StopTimes[0]
	if st.PickupType != PickupDropOffPolicy_Yes || st.DropOffType != PickupDropOffPolicy_Yes {
		t.Errorf("stop time pickup/drop off got %v/%v, want %v/%v",
			st.PickupType, st.DropOffType, PickupDropOffPolicy_Yes, PickupDropOffPolicy_Yes)
	}
	if st.ExactTimes {
		t.Errorf("stop time exact times got true, want false for timepoint 0")
	}
}

func TestParseStatic_BlankTimeTakesOtherTime(t *testing.T) {
	const header = "stop_id,trip_id,arrival_time,departure_time,stop_sequence"

	for _, tc := range []struct {
		desc              string
		row               string
		expectedArrival   time.Duration
		expectedDeparture time.Duration
	}{
		{
			desc:              "empty arrival",
			row:               "stop_id,trip_id,,13:14:15,50",
			expectedArrival:   13*time.Hour + 14*time.Minute + 15*time.Second,
			expectedDeparture: 13*time.Hour + 14*time.Minute + 15*time.Second,
		},
		{
			desc:              "whitespace-only arrival",
			row:               "stop_id,trip_id, ,13:14:15,50",
			expectedArrival:   13*time.Hour + 14*time.Minute + 15*time.Second,
			expectedDeparture: 13*time.Hour + 14*time.Minute + 15*time.Second,
		},
		{
			desc:              "whitespace-only departure",
			row:               "stop_id,trip_id,04:05:06, ,50",
			expectedArrival:   4*time.Hour + 5*time.Minute + 6*time.Second,
			expectedDeparture: 4*time.Hour + 5*time.Minute + 6*time.Second,
		},
		{
			desc:              "colons-only arrival",
			row:               "stop_id,trip_id,::,13:14:15,50",
			expectedArrival:   13*time.Hour + 14*time.Minute + 15*time.Second,
			expectedDeparture: 13*time.Hour + 14*time.Minute + 15*time.Second,
		},
	} {
		t.Run(tc.desc, func(t *testing.T) {
			content := newZipBuilderWithDefaults().add("stop_times.txt", header, tc.row).build()

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() got error %v, want nil", err)
			}
			if len(static.Trips) != 1 || len(static.Trips[0].StopTimes) != 1 {
				t.Fatalf("got %d trips, want exactly 1 trip holding exactly 1 stop time", len(static.Trips))
			}

			stopTime := static.Trips[0].StopTimes[0]
			if stopTime.ArrivalTime != tc.expectedArrival {
				t.Errorf("ArrivalTime = %v, want %v", stopTime.ArrivalTime, tc.expectedArrival)
			}
			if stopTime.DepartureTime != tc.expectedDeparture {
				t.Errorf("DepartureTime = %v, want %v", stopTime.DepartureTime, tc.expectedDeparture)
			}
		})
	}
}

func TestParseStatic_BlankWindowCellsMeanNoWindow(t *testing.T) {
	content := newZipBuilderWithDefaults().add(
		"stops.txt",
		"stop_id",
		"s1",
		"s2",
	).add(
		"stop_times.txt",
		"trip_id,stop_id,stop_sequence,arrival_time,departure_time,start_pickup_drop_off_window,end_pickup_drop_off_window",
		"trip_id,s1,1, ,08:00:00, , ",
		"trip_id,s2,2,08:10:00, , , ",
	).build()

	want := [][2]time.Duration{
		{8 * time.Hour, 8 * time.Hour},
		{8*time.Hour + 10*time.Minute, 8*time.Hour + 10*time.Minute},
	}
	check := func(name string, static *Static) {
		t.Helper()
		if len(static.Warnings) != 0 {
			t.Errorf("%s: got warnings %v, want none", name, static.Warnings)
		}
		stopTimes := static.Trips[0].StopTimes
		if len(stopTimes) != len(want) {
			t.Fatalf("%s: got %d stop times, want %d", name, len(stopTimes), len(want))
		}
		for i, st := range stopTimes {
			if got := [2]time.Duration{st.ArrivalTime, st.DepartureTime}; got != want[i] {
				t.Errorf("%s: stop time %d: got arrival/departure %v, want %v", name, i, got, want[i])
			}
			if st.IsWindowed() {
				t.Errorf("%s: stop time %d: blank window cells made it windowed", name, i)
			}
		}
	}
	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	check("ParseStatic", static)
	check("ParseStaticStream", streamedStatic(t, content, ParseStaticOptions{}))
}

func TestParseStatic_RejectsNonFiniteFloats(t *testing.T) {
	content := newZipBuilderWithDefaults().add(
		"stops.txt",
		"stop_id,stop_lat,stop_lon",
		"s1,NaN,Inf",
		"s2,47.6,-122.3",
		"s3,-Inf,NaN",
	).add(
		"trips.txt",
		"route_id,service_id,trip_id,shape_id,safe_duration_factor,safe_duration_offset",
		"route_id,service_id,trip_id,sh1,NaN,Inf",
	).add(
		"shapes.txt",
		"shape_id,shape_pt_lat,shape_pt_lon,shape_pt_sequence,shape_dist_traveled",
		"sh1,47.6,-122.3,1,0",
		"sh1,NaN,-122.3,2,10",
		"sh1,47.6,-Inf,3,20",
		"sh1,47.7,-122.4,4,NaN",
	).add(
		"stop_times.txt",
		"trip_id,stop_id,stop_sequence,arrival_time,departure_time,shape_dist_traveled,safe_duration_factor,safe_duration_offset",
		"trip_id,s1,1,08:00:00,08:00:00,0,-Inf,NaN",
		"trip_id,s2,2,,,NaN,,",
		"trip_id,s3,3,08:10:00,08:10:00,100,,",
	).build()

	check := func(name string, static *Static) {
		t.Helper()
		f := func(v float64) *float64 { return &v }
		stops := stopsByID(static.Stops)
		if stops["s1"].Latitude != nil || stops["s1"].Longitude != nil {
			t.Errorf("%s: s1 lat/lon = %v/%v, want nil/nil", name, stops["s1"].Latitude, stops["s1"].Longitude)
		}
		if stops["s3"].Latitude != nil || stops["s3"].Longitude != nil {
			t.Errorf("%s: s3 lat/lon = %v/%v, want nil/nil", name, stops["s3"].Latitude, stops["s3"].Longitude)
		}
		wantShapes := []Shape{{
			ID: "sh1",
			Points: []ShapePoint{
				{Latitude: 47.6, Longitude: -122.3, Distance: f(0)},
				{Latitude: 47.7, Longitude: -122.4, Distance: nil},
			},
		}}
		if diff := cmp.Diff(wantShapes, static.Shapes); diff != "" {
			t.Errorf("%s: Shapes mismatch (-got +want):\n%s", name, diff)
		}
		trip := static.Trips[0]
		if trip.SafeDurationFactor != nil || trip.SafeDurationOffset != nil {
			t.Errorf("%s: trip SafeDuration = %v/%v, want nil/nil", name, trip.SafeDurationFactor, trip.SafeDurationOffset)
		}
		if len(trip.StopTimes) != 3 {
			t.Fatalf("%s: got %d stop times, want 3", name, len(trip.StopTimes))
		}
		if trip.StopTimes[0].SafeDurationFactor() != nil || trip.StopTimes[0].SafeDurationOffset() != nil {
			t.Errorf("%s: stop_time[0] SafeDuration = %v/%v, want nil/nil", name, trip.StopTimes[0].SafeDurationFactor(), trip.StopTimes[0].SafeDurationOffset())
		}
		if trip.StopTimes[1].ShapeDistanceTraveled != nil {
			t.Errorf("%s: stop_time[1] ShapeDistanceTraveled = %v, want nil", name, trip.StopTimes[1].ShapeDistanceTraveled)
		}
		wantMid := 8*time.Hour + 5*time.Minute
		if trip.StopTimes[1].ArrivalTime != wantMid || trip.StopTimes[1].DepartureTime != wantMid {
			t.Errorf("%s: stop_time[1] times = %v/%v, want %v", name, trip.StopTimes[1].ArrivalTime, trip.StopTimes[1].DepartureTime, wantMid)
		}
	}

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() got error %v, want nil", err)
	}
	check("ParseStatic", static)
	check("ParseStaticStream", streamedStatic(t, content, ParseStaticOptions{}))
}

func TestParseStatic_InterpolatesMidnightTimepoint(t *testing.T) {
	for _, tc := range []struct {
		name      string
		stopTimes string
		wantMid   time.Duration
	}{
		{
			name: "even",
			stopTimes: "trip_id,stop_id,stop_sequence,arrival_time,departure_time\n" +
				"t1,s1,1,00:00:00,00:00:00\n" +
				"t1,s2,2,,\n" +
				"t1,s3,3,00:10:00,00:10:00\n",
			wantMid: 5 * time.Minute,
		},
		{
			name: "by shape_dist_traveled",
			stopTimes: "trip_id,stop_id,stop_sequence,arrival_time,departure_time,shape_dist_traveled\n" +
				"t1,s1,1,00:00:00,00:00:00,0\n" +
				"t1,s2,2,,,30\n" +
				"t1,s3,3,00:10:00,00:10:00,100\n",
			wantMid: 3 * time.Minute,
		},
		{
			name: "trailing untimed resets to zero",
			stopTimes: "trip_id,stop_id,stop_sequence,arrival_time,departure_time\n" +
				"t1,s1,1,00:00:00,00:00:00\n" +
				"t1,s2,2,,\n" +
				"t1,s3,3,00:10:00,00:10:00\n" +
				"t1,s4,4,,\n",
			wantMid: 5 * time.Minute,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := newZipBuilderWithDefaults().
				add("stops.txt", "stop_id,stop_name", "s1,S1", "s2,S2", "s3,S3", "s4,S4").
				add("trips.txt", "route_id,service_id,trip_id", "route_id,service_id,t1").
				add("stop_times.txt", tc.stopTimes).
				build()

			check := func(mode string, static *Static) {
				t.Helper()
				if len(static.Trips) != 1 || len(static.Trips[0].StopTimes) < 3 {
					t.Fatalf("%s: unexpected trips/stop_times: %+v", mode, static.Trips)
				}
				mid := static.Trips[0].StopTimes[1]
				if mid.ArrivalTime != tc.wantMid || mid.DepartureTime != tc.wantMid {
					t.Errorf("%s: stop_time[1] = %v/%v, want %v", mode, mid.ArrivalTime, mid.DepartureTime, tc.wantMid)
				}
				if len(static.Trips[0].StopTimes) == 4 {
					last := static.Trips[0].StopTimes[3]
					if last.ArrivalTime != 0 || last.DepartureTime != 0 {
						t.Errorf("%s: unfilled trailing stop_time[3] = %v/%v, want 0s/0s", mode, last.ArrivalTime, last.DepartureTime)
					}
				}
			}

			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() error = %v", err)
			}
			check("ParseStatic", static)
			check("ParseStaticStream", streamedStatic(t, content, ParseStaticOptions{}))
		})
	}
}

func TestParseGtfsTimeToDuration(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   time.Duration
		wantOK bool
	}{
		{
			name:   "normal time",
			input:  "10:30:45",
			want:   10*time.Hour + 30*time.Minute + 45*time.Second,
			wantOK: true,
		},
		{
			name:   "midnight",
			input:  "00:00:00",
			want:   0,
			wantOK: true,
		},
		{
			name:   "time beyond 24 hours",
			input:  "25:30:00",
			want:   25*time.Hour + 30*time.Minute,
			wantOK: true,
		},
		{
			name:   "maximum valid minutes and seconds",
			input:  "10:59:59",
			want:   10*time.Hour + 59*time.Minute + 59*time.Second,
			wantOK: true,
		},
		{
			name:   "minute out of range",
			input:  "10:60:00",
			wantOK: false,
		},
		{
			name:   "minute above range",
			input:  "10:75:00",
			wantOK: false,
		},
		{
			name:   "second out of range",
			input:  "10:00:60",
			wantOK: false,
		},
		{
			name:   "second above range",
			input:  "10:00:90",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseGtfsTimeToDuration(tt.input)

			if ok != tt.wantOK {
				t.Fatalf("parseGtfsTimeToDuration(%q) ok = %v, want %v",
					tt.input, ok, tt.wantOK)
			}

			if ok && got != tt.want {
				t.Errorf("parseGtfsTimeToDuration(%q) = %v, want %v",
					tt.input, got, tt.want)
			}
		})
	}
}

func TestParseStatic_DuplicateCalendarDates(t *testing.T) {
	const header = "service_id,date,exception_type"

	duplicateWarning := func(
		serviceID string,
		date string,
		firstType string,
		duplicateType string,
		firstRow int,
		duplicateRow int,
		row []string,
	) warnings.StaticWarning {
		return warnings.StaticWarning{
			Kind: warnings.CalendarDateDuplicate{
				ServiceID:              serviceID,
				Date:                   date,
				FirstExceptionType:     firstType,
				DuplicateExceptionType: duplicateType,
				FirstRowNumber:         firstRow,
			},
			File:          constants.CalendarDatesFile,
			RowNumber:     duplicateRow,
			RowContent:    row,
			HeaderContent: []string{"service_id", "date", "exception_type"},
		}
	}

	tests := []struct {
		name         string
		rows         []string
		wantWarnings []warnings.StaticWarning
		wantServices map[string]Service
	}{
		{
			name: "duplicate added date",
			rows: []string{
				"service_id,20220504,1",
				"service_id,20220504,1",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"1",
					"1",
					1,
					2,
					[]string{"service_id", "20220504", "1"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:         "service_id",
					StartDate:  may4,
					EndDate:    may7,
					AddedDates: []time.Time{may4, may4},
				},
			},
		},
		{
			name: "duplicate removed date",
			rows: []string{
				"service_id,20220504,2",
				"service_id,20220504,2",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"2",
					"2",
					1,
					2,
					[]string{"service_id", "20220504", "2"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					RemovedDates: []time.Time{may4, may4},
				},
			},
		},
		{
			name: "added date followed by removed date",
			rows: []string{
				"service_id,20220504,1",
				"service_id,20220504,2",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"1",
					"2",
					1,
					2,
					[]string{"service_id", "20220504", "2"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					AddedDates:   []time.Time{may4},
					RemovedDates: []time.Time{may4},
				},
			},
		},
		{
			name: "removed date followed by added date",
			rows: []string{
				"service_id,20220504,2",
				"service_id,20220504,1",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"2",
					"1",
					1,
					2,
					[]string{"service_id", "20220504", "1"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					AddedDates:   []time.Time{may4},
					RemovedDates: []time.Time{may4},
				},
			},
		},
		{
			name: "same date with different service IDs",
			rows: []string{
				"service_id,20220504,1",
				"other_service,20220504,2",
			},
			wantWarnings: nil,
			wantServices: map[string]Service{
				"service_id": {
					Id:         "service_id",
					StartDate:  may4,
					EndDate:    may7,
					AddedDates: []time.Time{may4},
				},
				"other_service": {
					Id:           "other_service",
					StartDate:    may4,
					EndDate:      may4,
					RemovedDates: []time.Time{may4},
				},
			},
		},
		{
			name: "same service with different dates",
			rows: []string{
				"service_id,20220504,1",
				"service_id,20220507,2",
			},
			wantWarnings: nil,
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					AddedDates:   []time.Time{may4},
					RemovedDates: []time.Time{may7},
				},
			},
		},
		{
			name: "multiple duplicates retain the first occurrence",
			rows: []string{
				"service_id,20220504,1",
				"service_id,20220504,2",
				"service_id,20220504,1",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"1", // Original exception type
					"2", // Second row's exception type
					1,   // Original row number
					2,   // Duplicate row number
					[]string{"service_id", "20220504", "2"},
				),
				duplicateWarning(
					"service_id",
					"20220504",
					"1", // Must still reference the original occurrence
					"1", // Third row's exception type
					1,   // Original row number, not row 2
					3,   // Duplicate row number
					[]string{"service_id", "20220504", "1"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					AddedDates:   []time.Time{may4, may4},
					RemovedDates: []time.Time{may4},
				},
			},
		},
		{
			name: "duplicate date with surrounding whitespace",
			rows: []string{
				"service_id,20220504,1",
				"service_id, 20220504 ,2",
			},
			wantWarnings: []warnings.StaticWarning{
				duplicateWarning(
					"service_id",
					"20220504",
					"1",
					"2",
					1,
					2,
					[]string{"service_id", " 20220504 ", "2"},
				),
			},
			wantServices: map[string]Service{
				"service_id": {
					Id:           "service_id",
					StartDate:    may4,
					EndDate:      may7,
					AddedDates:   []time.Time{may4},
					RemovedDates: []time.Time{may4},
				},
			},
		},
	}

	servicesByID := func(static *Static) map[string]Service {
		result := make(map[string]Service, len(static.Services))
		for _, service := range static.Services {
			result[service.Id] = service
		}
		return result
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calendarDates := append([]string{header}, tc.rows...)

			content := newZipBuilderWithDefaults().
				add("calendar_dates.txt", calendarDates...).
				build()

			// Test normal parsing.
			static, err := ParseStatic(content, ParseStaticOptions{})
			if err != nil {
				t.Fatalf("ParseStatic() error = %v", err)
			}

			if diff := cmp.Diff(tc.wantWarnings, static.Warnings); diff != "" {
				t.Errorf(
					"ParseStatic() warnings mismatch (-want +got):\n%s",
					diff,
				)
			}

			if diff := cmp.Diff(tc.wantServices, servicesByID(static)); diff != "" {
				t.Errorf(
					"ParseStatic() services mismatch (-want +got):\n%s",
					diff,
				)
			}

			// Test streaming parsing.
			streamed, err := ParseStaticStream(
				bytes.NewReader(content),
				int64(len(content)),
				ParseStaticOptions{},
			)
			if err != nil {
				t.Fatalf("ParseStaticStream() error = %v", err)
			}

			if diff := cmp.Diff(tc.wantWarnings, streamed.Static.Warnings); diff != "" {
				t.Errorf(
					"ParseStaticStream() warnings mismatch (-got +want):\n%s",
					diff,
				)
			}

			if diff := cmp.Diff(tc.wantServices, servicesByID(streamed.Static)); diff != "" {
				t.Errorf(
					"ParseStaticStream() services mismatch (-got +want):\n%s",
					diff,
				)
			}
		})
	}
}

func TestParseStatic_WarnsOnUnparsableStopTime(t *testing.T) {
	content := newZipBuilder().
		add("agency.txt", "agency_id,agency_name,agency_url,agency_timezone", "a1,Agency,https://example.com,America/Los_Angeles").
		add("stops.txt", "stop_id,stop_name", "s1,Stop 1", "s2,Stop 2", "s3,Stop 3").
		add("routes.txt", "route_id,agency_id,route_short_name,route_type", "r1,a1,1,3").
		add("calendar.txt", "service_id,monday,tuesday,wednesday,thursday,friday,saturday,sunday,start_date,end_date", "svc1,1,1,1,1,1,1,1,20260101,20261231").
		add("trips.txt", "route_id,service_id,trip_id", "r1,svc1,t1").
		add("stop_times.txt", "trip_id,stop_id,stop_sequence,arrival_time,departure_time",
			"t1,s1,1,08:00:00,08:00:00",
			"t1,s2,2,10:75:00, ",
			"t1,s3,3,08:20:00,bad",
		).
		build()

	wantWarnings := []warnings.StaticWarningKind{
		warnings.StopTimeInvalidTime{Column: "arrival_time", Value: "10:75:00"},
		warnings.StopTimeInvalidTime{Column: "departure_time", Value: "bad"},
	}

	check := func(name string, static *Static) {
		t.Helper()
		var gotWarnings []warnings.StaticWarningKind
		for _, w := range static.Warnings {
			gotWarnings = append(gotWarnings, w.Kind)
		}
		if diff := cmp.Diff(wantWarnings, gotWarnings); diff != "" {
			t.Errorf("%s warnings mismatch (-want +got):\n%s", name, diff)
		}
		if len(static.Trips) != 1 || len(static.Trips[0].StopTimes) != 3 {
			t.Fatalf("%s unexpected trips/stop times: %+v", name, static.Trips)
		}
		s2 := static.Trips[0].StopTimes[1]
		if s2.ArrivalTime != 8*time.Hour+10*time.Minute || s2.DepartureTime != 8*time.Hour+10*time.Minute {
			t.Errorf("%s s2 times = (%v, %v), want (8h10m, 8h10m)", name, s2.ArrivalTime, s2.DepartureTime)
		}
		s3 := static.Trips[0].StopTimes[2]
		if s3.ArrivalTime != 8*time.Hour+20*time.Minute || s3.DepartureTime != 8*time.Hour+20*time.Minute {
			t.Errorf("%s s3 times = (%v, %v), want (8h20m, 8h20m)", name, s3.ArrivalTime, s3.DepartureTime)
		}
	}

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() error = %v", err)
	}
	check("ParseStatic", static)
	check("ParseStaticStream", streamedStatic(t, content, ParseStaticOptions{}))
}

func TestParseStatic_ValidatesFrequencyExactTimes(t *testing.T) {
	const header = "trip_id,start_time,end_time,headway_secs,exact_times"

	content := newZipBuilderWithDefaults().
		add(
			"frequencies.txt",
			header,
			"trip_id,08:00:00,09:00:00,600,2",
			"trip_id,09:00:00,10:00:00,600,abc",
			"trip_id,10:00:00,11:00:00,600,",
			"trip_id,11:00:00,12:00:00,900,1",
		).
		build()

	wantFrequencies := []Frequency{
		{
			StartTime:  8 * time.Hour,
			EndTime:    9 * time.Hour,
			Headway:    10 * time.Minute,
			ExactTimes: FrequencyBased,
		},
		{
			StartTime:  9 * time.Hour,
			EndTime:    10 * time.Hour,
			Headway:    10 * time.Minute,
			ExactTimes: FrequencyBased,
		},
		{
			StartTime:  10 * time.Hour,
			EndTime:    11 * time.Hour,
			Headway:    10 * time.Minute,
			ExactTimes: FrequencyBased,
		},
		{
			StartTime:  11 * time.Hour,
			EndTime:    12 * time.Hour,
			Headway:    15 * time.Minute,
			ExactTimes: ScheduleBased,
		},
	}

	wantWarnings := []warnings.StaticWarning{
		{
			Kind: warnings.FrequencyInvalidExactTimes{
				TripID: "trip_id",
				Value:  "2",
			},
			File:          constants.FrequenciesFile,
			RowNumber:     1,
			RowContent:    []string{"trip_id", "08:00:00", "09:00:00", "600", "2"},
			HeaderContent: []string{"trip_id", "start_time", "end_time", "headway_secs", "exact_times"},
		},
		{
			Kind: warnings.FrequencyInvalidExactTimes{
				TripID: "trip_id",
				Value:  "abc",
			},
			File:          constants.FrequenciesFile,
			RowNumber:     2,
			RowContent:    []string{"trip_id", "09:00:00", "10:00:00", "600", "abc"},
			HeaderContent: []string{"trip_id", "start_time", "end_time", "headway_secs", "exact_times"},
		},
	}

	check := func(name string, static *Static) {
		t.Helper()

		if len(static.Trips) != 1 {
			t.Fatalf("%s: got %d trips, want 1", name, len(static.Trips))
		}

		if diff := cmp.Diff(wantFrequencies, static.Trips[0].Frequencies); diff != "" {
			t.Errorf(
				"%s: frequencies mismatch (-want +got):\n%s",
				name,
				diff,
			)
		}

		if diff := cmp.Diff(wantWarnings, static.Warnings); diff != "" {
			t.Errorf(
				"%s: warnings mismatch (-want +got):\n%s",
				name,
				diff,
			)
		}
	}

	static, err := ParseStatic(content, ParseStaticOptions{})
	if err != nil {
		t.Fatalf("ParseStatic() error = %v", err)
	}
	check("ParseStatic", static)

	check(
		"ParseStaticStream",
		streamedStatic(t, content, ParseStaticOptions{}),
	)
}

func TestParseStatic_PreservesRawRouteColors(t *testing.T) {
	const agency = "agency_id,agency_name,agency_url,agency_timezone\na,b,c,d"

	tests := []struct {
		name          string
		routes        string
		wantColor     string
		wantTextColor string
	}{
		{
			name: "empty cells",
			routes: "route_id,route_type,route_color,route_text_color\n" +
				"r,3,,",
			wantColor:     "",
			wantTextColor: "",
		},
		{
			name:          "missing color columns",
			routes:        "route_id,route_type\nr,3",
			wantColor:     "",
			wantTextColor: "",
		},
		{
			name: "whitespace-only values",
			routes: "route_id,route_type,route_color,route_text_color\n" +
				"r,3,   ,\t",
			wantColor:     "   ",
			wantTextColor: "\t",
		},
		{
			name: "padded values",
			routes: "route_id,route_type,route_color,route_text_color\n" +
				"r,3, 123456 , FEDCBA ",
			wantColor:     " 123456 ",
			wantTextColor: " FEDCBA ",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			content := newZipBuilder().
				add("agency.txt", agency).
				add("routes.txt", tc.routes).
				build()

			opts := ParseStaticOptions{
				PreserveRawRouteColors: true,
			}

			static, err := ParseStatic(content, opts)
			if err != nil {
				t.Fatalf("ParseStatic() error = %v", err)
			}

			if len(static.Routes) != 1 {
				t.Fatalf(
					"expected 1 route, got %d",
					len(static.Routes),
				)
			}

			route := static.Routes[0]

			if route.Color != tc.wantColor {
				t.Errorf(
					"Color = %q, want %q",
					route.Color,
					tc.wantColor,
				)
			}

			if route.TextColor != tc.wantTextColor {
				t.Errorf(
					"TextColor = %q, want %q",
					route.TextColor,
					tc.wantTextColor,
				)
			}
		})
	}
}
