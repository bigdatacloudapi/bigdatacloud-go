package bigdatacloud

import "math"

// SplitIntoPolygons splits a flat confidence area point list into individual
// closed polygon rings.
//
// The confidenceArea field from the API encodes one or more polygons in a flat
// slice. Polygons are separated by a repeated closing coordinate — when a point
// matches the first point of the current polygon, that polygon is complete.
//
// Do NOT treat the entire slice as a single polygon ring.
//
//	geo, _ := client.IPGeolocation.GetWithConfidenceArea(ctx, "1.1.1.1", "en")
//	polygons := bigdatacloud.SplitIntoPolygons(geo.ConfidenceArea)
//	for i, ring := range polygons {
//	    fmt.Printf("Ring %d: %d points\n", i+1, len(ring))
//	}
func SplitIntoPolygons(points []GeoPoint) [][]GeoPoint {
	if len(points) == 0 {
		return nil
	}

	var polygons [][]GeoPoint
	var current []GeoPoint

	for _, pt := range points {
		if len(current) > 0 {
			first := current[0]
			if approxEqual(first.Latitude, pt.Latitude) && approxEqual(first.Longitude, pt.Longitude) {
				current = append(current, pt) // include closing point
				if len(current) >= 4 {        // minimum: 3 distinct + 1 closing
					polygons = append(polygons, current)
				}
				current = nil
				continue
			}
		}
		current = append(current, pt)
	}

	// Handle unclosed trailing polygon
	if len(current) >= 3 {
		current = append(current, current[0]) // close it
		polygons = append(polygons, current)
	}

	return polygons
}

// IsMultiPolygon returns true when the confidence area encodes more than one polygon.
func IsMultiPolygon(points []GeoPoint) bool {
	return len(SplitIntoPolygons(points)) > 1
}

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-5
}
