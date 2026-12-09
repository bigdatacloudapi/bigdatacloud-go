package bigdatacloud

import "math"

// SplitIntoPolygons splits a flat confidence-area point list into closed rings.
//
// The confidenceArea field encodes one or more polygons in a single slice.
// A ring closes when a point repeats the first point of the current ring.
// Do not treat the whole slice as one ring.
//
//	geo, err := client.IpGeolocation.GetWithConfidenceArea(ctx, ExampleIP, nil)
//	polygons := SplitIntoPolygons(geo.ConfidenceArea)
func SplitIntoPolygons(points []GeoPoint) [][]GeoPoint {
	if len(points) == 0 {
		return nil
	}
	var polygons [][]GeoPoint
	var current []GeoPoint
	for _, pt := range points {
		if len(current) > 0 && samePoint(current[0], pt) {
			current = append(current, pt)
			if len(current) >= 4 {
				polygons = append(polygons, current)
			}
			current = nil
			continue
		}
		current = append(current, pt)
	}
	if len(current) >= 3 {
		current = append(current, current[0])
		polygons = append(polygons, current)
	}
	return polygons
}

// IsMultiPolygon reports whether the confidence area encodes more than one ring.
func IsMultiPolygon(points []GeoPoint) bool {
	return len(SplitIntoPolygons(points)) > 1
}

func samePoint(a, b GeoPoint) bool {
	return approxEqual(a.Latitude, b.Latitude) && approxEqual(a.Longitude, b.Longitude)
}

func approxEqual(a, b *float64) bool {
	if a == nil || b == nil {
		return false
	}
	return math.Abs(*a-*b) < 1e-5
}
