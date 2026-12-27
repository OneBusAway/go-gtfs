package gtfs

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"hash"
	"time"
)

// Hash calculates a hash of a trip using the provided hash function.
//
// The Vehicle and IsEntityInFeed fields are ignored for the purposes of hashing.
func (t *Trip) Hash(h hash.Hash) {
	s := hasher{h: h}
	s.trip(t)
	s.flush()
}

// Hash calculates a hash of a vehicle using the provided hash function.
//
// The Trip and IsEntityInFeed fields are ignored for the purposes of hashing.
func (v *Vehicle) Hash(h hash.Hash) {
	s := hasher{h: h}
	s.vehicle(v)
	s.flush()
}

type hasher struct {
	h hash.Hash
	b bytes.Buffer
}

func (h *hasher) flush() {
	h.h.Write(h.b.Bytes())
	h.b.Reset()
}

func (h *hasher) trip(t *Trip) {
	h.string(t.ID.ID)
	h.string(t.ID.RouteID)
	h.number(t.ID.DirectionID)
	h.number(t.ID.HasStartDate)
	h.number(t.ID.StartDate.Unix())
	h.number(t.ID.HasStartTime)
	h.number(t.ID.StartTime)
	h.number(int64(len(t.StopTimeUpdates)))
	h.number(t.ID.ScheduleRelationship)
	h.string(t.ID.ModifiedTrip.ModificationsID)
	h.string(t.ID.ModifiedTrip.AffectedTripID)
	hashNumberPtr(h, t.Delay)
	h.timePtr(t.Timestamp)
	for i := range t.StopTimeUpdates {
		stu := &t.StopTimeUpdates[i]
		hashNumberPtr(h, stu.StopSequence)
		h.stringPtr(stu.StopID)
		h.stringPtr(stu.NyctTrack)
		h.stringPtr(stu.AssignedStopID)
		props := stu.StopTimeProperties
		h.number(props == nil)
		if props != nil {
			h.stringPtr(props.StopHeadsign)
			hashNumberPtr(h, props.PickupType)
			hashNumberPtr(h, props.DropOffType)
		}
		h.number(stu.ScheduleRelationship)
		hashNumberPtr(h, stu.DepartureOccupancyStatus)
		for _, event := range []*StopTimeEvent{stu.Arrival, stu.Departure} {
			h.number(event == nil)
			if event == nil {
				continue
			}
			h.timePtr(event.Time)
			h.timePtr(event.ScheduledTime)
			var dp *int64
			if event.Delay != nil {
				d := int64(*event.Delay)
				dp = &d
			}
			hashNumberPtr(h, dp)
			hashNumberPtr(h, event.Uncertainty)
		}
	}
	props := t.TripProperties
	h.number(props == nil)
	if props != nil {
		h.stringPtr(props.TripId)
		h.stringPtr(props.StartDate)
		h.stringPtr(props.StartTime)
		h.stringPtr(props.ShapeId)
		h.stringPtr(props.TripHeadsign)
		h.stringPtr(props.TripShortName)
	}
}

func (h *hasher) vehicle(v *Vehicle) {
	h.number(v.ID == nil)
	if v.ID != nil {
		h.string(v.ID.ID)
		h.string(v.ID.Label)
		h.string(v.ID.LicensePlate)
	}
	hashNumberPtr(h, v.WheelchairAccessible)
	h.number(v.Trip == nil)
	if v.Trip != nil {
		h.trip(v.Trip)
	}
	h.number(v.Position == nil)
	if v.Position != nil {
		hashNumberPtr(h, v.Position.Latitude)
		hashNumberPtr(h, v.Position.Longitude)
		hashNumberPtr(h, v.Position.Bearing)
		hashNumberPtr(h, v.Position.Odometer)
		hashNumberPtr(h, v.Position.Speed)
	}
	hashNumberPtr(h, v.CurrentStopSequence)
	h.stringPtr(v.StopID)
	hashNumberPtr(h, v.CurrentStatus)
	h.timePtr(v.Timestamp)
	h.number(v.CongestionLevel)
	hashNumberPtr(h, v.OccupancyStatus)
	hashNumberPtr(h, v.OccupancyPercentage)
	h.number(uint64(len(v.MultiCarriageDetails)))
	for _, carriage := range v.MultiCarriageDetails {
		h.number(carriage == nil)
		if carriage != nil {
			h.stringPtr(carriage.Id)
			h.stringPtr(carriage.Label)
			hashNumberPtr(h, carriage.OccupancyStatus)
			hashNumberPtr(h, carriage.OccupancyPercentage)
			hashNumberPtr(h, carriage.CarriageSequence)
		}
	}
}

func (h *hasher) string(s string) {
	h.number(uint64(len(s)))
	h.flush()
	h.h.Write([]byte(s))
}

func hashNumberPtr[T any](h *hasher, a *T) {
	h.number(a == nil)
	if a != nil {
		h.number(*a)
	}
}

func (h *hasher) stringPtr(a *string) {
	h.number(a == nil)
	if a != nil {
		h.string(*a)
	}
}

func (h *hasher) number(a any) {
	err := binary.Write(&h.b, binary.LittleEndian, a)
	if err != nil {
		panic(fmt.Sprintf("failed to hash %T", a))
	}
}

func (h *hasher) timePtr(t *time.Time) {
	var up *int64
	if t != nil {
		u := t.Unix()
		up = &u
	}
	hashNumberPtr(h, up)
}
