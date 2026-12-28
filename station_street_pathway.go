package gtfs

// PathwayRouteToStreet finds the nearest street access in number of pathway
// links. It accepts a station entrance or exit, or a platform with explicit
// direct street access. The starting stop may itself provide street access.
// The optional filter works in the rider's direction, as in PathwayRoute.
func (feed *Static) PathwayRouteToStreet(from *Stop, allow func(PathwayStep) bool) ([]PathwayStep, bool) {
	return feed.pathwayRoute(from, func(stop *Stop) bool {
		return stop.Type == StopType_EntranceOrExit || stop.Access == StopAccess_Direct
	}, allow)
}
