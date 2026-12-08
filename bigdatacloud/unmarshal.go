package bigdatacloud

import "encoding/json"

// Generated UnmarshalJSON methods keep the original object on Raw and
// undocumented keys on Extra. Null booleans and numbers stay nil.

func (v *IsoAdminLanguage) UnmarshalJSON(data []byte) error {
	type alias IsoAdminLanguage
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = IsoAdminLanguage(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Currency) UnmarshalJSON(data []byte) error {
	type alias Currency
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Currency(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *WBClassification) UnmarshalJSON(data []byte) error {
	type alias WBClassification
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = WBClassification(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Country) UnmarshalJSON(data []byte) error {
	type alias Country
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Country(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Fips) UnmarshalJSON(data []byte) error {
	type alias Fips
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Fips(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *TimeZone) UnmarshalJSON(data []byte) error {
	type alias TimeZone
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = TimeZone(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AdministrativeArea) UnmarshalJSON(data []byte) error {
	type alias AdministrativeArea
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AdministrativeArea(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *LocalityInfo) UnmarshalJSON(data []byte) error {
	type alias LocalityInfo
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = LocalityInfo(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Location) UnmarshalJSON(data []byte) error {
	type alias Location
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Location(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *GeoPoint) UnmarshalJSON(data []byte) error {
	type alias GeoPoint
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = GeoPoint(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Carrier) UnmarshalJSON(data []byte) error {
	type alias Carrier
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Carrier(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Network) UnmarshalJSON(data []byte) error {
	type alias Network
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Network(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *HazardReport) UnmarshalJSON(data []byte) error {
	type alias HazardReport
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = HazardReport(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *UserRisk) UnmarshalJSON(data []byte) error {
	type alias UserRisk
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = UserRisk(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *UserAgentResponse) UnmarshalJSON(data []byte) error {
	type alias UserAgentResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = UserAgentResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *IpGeolocationResponse) UnmarshalJSON(data []byte) error {
	type alias IpGeolocationResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = IpGeolocationResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *IpGeolocationWithConfidenceResponse) UnmarshalJSON(data []byte) error {
	type alias IpGeolocationWithConfidenceResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = IpGeolocationWithConfidenceResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *IpGeolocationFullResponse) UnmarshalJSON(data []byte) error {
	type alias IpGeolocationFullResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = IpGeolocationFullResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *CountryByIPResponse) UnmarshalJSON(data []byte) error {
	type alias CountryByIPResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = CountryByIPResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnInfoResponse) UnmarshalJSON(data []byte) error {
	type alias AsnInfoResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnInfoResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnPeer) UnmarshalJSON(data []byte) error {
	type alias AsnPeer
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnPeer(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnInfoFullResponse) UnmarshalJSON(data []byte) error {
	type alias AsnInfoFullResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnInfoFullResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnReceivingFromResponse) UnmarshalJSON(data []byte) error {
	type alias AsnReceivingFromResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnReceivingFromResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnTransitResponse) UnmarshalJSON(data []byte) error {
	type alias AsnTransitResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnTransitResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AsnRankListResponse) UnmarshalJSON(data []byte) error {
	type alias AsnRankListResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AsnRankListResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Prefix) UnmarshalJSON(data []byte) error {
	type alias Prefix
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Prefix(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *PrefixesListResponse) UnmarshalJSON(data []byte) error {
	type alias PrefixesListResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = PrefixesListResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AddressSpaceRir) UnmarshalJSON(data []byte) error {
	type alias AddressSpaceRir
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AddressSpaceRir(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AddressSpaceDistribution) UnmarshalJSON(data []byte) error {
	type alias AddressSpaceDistribution
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AddressSpaceDistribution(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *AddressSpaceStatsIpv4) UnmarshalJSON(data []byte) error {
	type alias AddressSpaceStatsIpv4
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = AddressSpaceStatsIpv4(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *Subnet) UnmarshalJSON(data []byte) error {
	type alias Subnet
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = Subnet(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *CidrListedNetwork) UnmarshalJSON(data []byte) error {
	type alias CidrListedNetwork
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = CidrListedNetwork(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *CidrNetwork) UnmarshalJSON(data []byte) error {
	type alias CidrNetwork
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = CidrNetwork(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *NetworkByCIDRResponse) UnmarshalJSON(data []byte) error {
	type alias NetworkByCIDRResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = NetworkByCIDRResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *NetworkByIPResponse) UnmarshalJSON(data []byte) error {
	type alias NetworkByIPResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = NetworkByIPResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *TorNode) UnmarshalJSON(data []byte) error {
	type alias TorNode
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = TorNode(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *TorExitNodesResponse) UnmarshalJSON(data []byte) error {
	type alias TorExitNodesResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = TorExitNodesResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *EmailVerificationResponse) UnmarshalJSON(data []byte) error {
	type alias EmailVerificationResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = EmailVerificationResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *PhoneValidationResponse) UnmarshalJSON(data []byte) error {
	type alias PhoneValidationResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = PhoneValidationResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *ReverseGeocodeResponse) UnmarshalJSON(data []byte) error {
	type alias ReverseGeocodeResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = ReverseGeocodeResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}

func (v *ReverseGeocodeWithTimezoneResponse) UnmarshalJSON(data []byte) error {
	type alias ReverseGeocodeWithTimezoneResponse
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	*v = ReverseGeocodeWithTimezoneResponse(a)
	v.Raw, v.Extra = rawAndExtra(data, &a)
	return nil
}
