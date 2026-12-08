package bigdatacloud

import "context"

// ReverseGeocodingAPI is the reverse geocoding group.
type ReverseGeocodingAPI struct{ c *Client }

// ReverseGeocode converts coordinates to a locality.
func (a *ReverseGeocodingAPI) ReverseGeocode(ctx context.Context, latitude, longitude float64, opts *LanguageOptions) (*ReverseGeocodeResponse, error) {
	q, err := coordQuery(latitude, longitude)
	if err != nil {
		return nil, err
	}
	q.language(opts)
	var out ReverseGeocodeResponse
	return &out, a.c.get(ctx, "reverse-geocode", q, &out)
}

// ReverseGeocodeWithTimezone converts coordinates to a locality and timezone.
func (a *ReverseGeocodingAPI) ReverseGeocodeWithTimezone(ctx context.Context, latitude, longitude float64, opts *LanguageOptions) (*ReverseGeocodeWithTimezoneResponse, error) {
	q, err := coordQuery(latitude, longitude)
	if err != nil {
		return nil, err
	}
	q.language(opts)
	var out ReverseGeocodeWithTimezoneResponse
	return &out, a.c.get(ctx, "reverse-geocode-with-timezone", q, &out)
}

// GetTimezoneByLocation returns the timezone at a coordinate.
func (a *ReverseGeocodingAPI) GetTimezoneByLocation(ctx context.Context, latitude, longitude float64, opts *UtcOptions) (*TimeZone, error) {
	q, err := coordQuery(latitude, longitude)
	if err != nil {
		return nil, err
	}
	if opts != nil {
		q.i64("utcReference", opts.UtcReference)
	}
	var out TimeZone
	return &out, a.c.get(ctx, "timezone-by-location", q, &out)
}

func coordQuery(latitude, longitude float64) (query, error) {
	if err := requireCoords(latitude, longitude); err != nil {
		return nil, err
	}
	q := query{}
	q.str("latitude", formatCoord(latitude))
	q.str("longitude", formatCoord(longitude))
	return q, nil
}
