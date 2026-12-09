package bigdatacloud

import "encoding/json"

// Extra reports top-level JSON keys that this response type does not model.
// The match is case-insensitive. Nested unknown keys remain inside Raw.
// The map is computed when Extra is called.

func (v *IpGeolocationResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *IpGeolocationFullResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *IpGeolocationWithConfidenceResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *CountryByIPResponse) Extra() map[string]json.RawMessage { return unknownFields(v.Raw, v) }
func (v *Country) Extra() map[string]json.RawMessage             { return unknownFields(v.Raw, v) }
func (v *HazardReport) Extra() map[string]json.RawMessage        { return unknownFields(v.Raw, v) }
func (v *UserRisk) Extra() map[string]json.RawMessage            { return unknownFields(v.Raw, v) }
func (v *NetworkByIPResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *TimeZone) Extra() map[string]json.RawMessage { return unknownFields(v.Raw, v) }
func (v *UserAgentResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *AsnInfoResponse) Extra() map[string]json.RawMessage { return unknownFields(v.Raw, v) }
func (v *AsnInfoFullResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *AsnReceivingFromResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *AsnTransitResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *AsnRankListResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *PrefixesListResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *AddressSpaceStatsIpv4) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *NetworkByCIDRResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *TorExitNodesResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *EmailVerificationResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *PhoneValidationResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *ReverseGeocodeResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
func (v *ReverseGeocodeWithTimezoneResponse) Extra() map[string]json.RawMessage {
	return unknownFields(v.Raw, v)
}
