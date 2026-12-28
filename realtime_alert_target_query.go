package gtfs

import "time"

// ActiveAlertsFor returns the alerts to display for target at the given
// instant. Matches use the alert's communication periods and informed entity
// selectors. Entities withdrawn in the message are excluded. Results retain
// feed order and refer to the parsed alerts.
func (feed *Realtime) ActiveAlertsFor(target AlertTarget, at time.Time) []*Alert {
	withdrawn := make(map[string]bool, len(feed.PayloadlessDeletions))
	for _, id := range feed.PayloadlessDeletions {
		withdrawn[id] = true
	}
	for _, alert := range feed.Alerts {
		if alert.IsDeleted && alert.ID != "" {
			withdrawn[alert.ID] = true
		}
	}
	var active []*Alert
	for i := range feed.Alerts {
		alert := &feed.Alerts[i]
		if !withdrawn[alert.ID] && alert.ActiveAt(at) && alert.AppliesTo(target) {
			active = append(active, alert)
		}
	}
	return active
}
