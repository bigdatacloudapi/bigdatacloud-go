package bigdatacloud

import "context"

// NetworkEngineeringAPI is the network engineering group.
type NetworkEngineeringAPI struct{ c *Client }

// GetAsnInfoFull returns the extended ASN record, including peer samples.
func (a *NetworkEngineeringAPI) GetAsnInfoFull(ctx context.Context, asn string, opts *AsnFullOptions) (*AsnInfoFullResponse, error) {
	if err := requireText("asn", asn); err != nil {
		return nil, err
	}
	q := query{}
	q.str("asn", asn)
	if opts != nil {
		if err := checkRange("peersCap", opts.PeersCap, 1, 50); err != nil {
			return nil, err
		}
		q.str("localityLanguage", opts.LocalityLanguage)
		q.i64("peersCap", opts.PeersCap)
	}
	var out AsnInfoFullResponse
	return &out, a.c.get(ctx, "asn-info-full", q, &out)
}

// GetReceivingFrom returns one page of upstream providers.
// Nil opts sends batchSize 10 and offset 0.
func (a *NetworkEngineeringAPI) GetReceivingFrom(ctx context.Context, asn string, opts *PeerPageOptions) (*AsnReceivingFromResponse, error) {
	q, err := peerPage(asn, opts)
	if err != nil {
		return nil, err
	}
	var out AsnReceivingFromResponse
	return &out, a.c.get(ctx, "asn-info-receiving-from", q, &out)
}

// GetTransitTo returns one page of downstream networks.
// Nil opts sends batchSize 10 and offset 0.
func (a *NetworkEngineeringAPI) GetTransitTo(ctx context.Context, asn string, opts *PeerPageOptions) (*AsnTransitResponse, error) {
	q, err := peerPage(asn, opts)
	if err != nil {
		return nil, err
	}
	var out AsnTransitResponse
	return &out, a.c.get(ctx, "asn-info-transit-to", q, &out)
}

func peerPage(asn string, opts *PeerPageOptions) (query, error) {
	if err := requireText("asn", asn); err != nil {
		return nil, err
	}
	if opts == nil {
		opts = &PeerPageOptions{}
	}
	batch := defaultInt(opts.BatchSize, 10)
	offset := defaultInt(opts.Offset, 0)
	if err := checkRange("batchSize", batch, 1, 50); err != nil {
		return nil, err
	}
	if err := checkOffset(offset); err != nil {
		return nil, err
	}
	q := query{}
	q.str("asn", asn)
	q.i64("batchSize", batch)
	q.i64("offset", offset)
	q.str("localityLanguage", opts.LocalityLanguage)
	return q, nil
}

// GetAsnRankList returns a page of ASNs ordered by the requested sort.
// Nil opts omits every parameter and leaves the defaults to the server.
func (a *NetworkEngineeringAPI) GetAsnRankList(ctx context.Context, opts *RankListOptions) (*AsnRankListResponse, error) {
	q := query{}
	if opts != nil {
		if err := checkRange("batchSize", opts.BatchSize, 1, 1000); err != nil {
			return nil, err
		}
		if err := checkOffset(opts.Offset); err != nil {
			return nil, err
		}
		q.i64("batchSize", opts.BatchSize)
		q.i64("offset", opts.Offset)
		q.str("sort", opts.Sort)
		q.str("order", opts.Order)
		q.str("localityLanguage", opts.LocalityLanguage)
	}
	var out AsnRankListResponse
	return &out, a.c.get(ctx, "asn-rank-list", q, &out)
}

// GetBgpPrefixes returns a page of active BGP prefixes.
// Nil opts omits every parameter.
func (a *NetworkEngineeringAPI) GetBgpPrefixes(ctx context.Context, opts *BgpPrefixOptions) (*PrefixesListResponse, error) {
	q := query{}
	if opts != nil {
		if err := checkRange("batchSize", opts.BatchSize, 1, 1000); err != nil {
			return nil, err
		}
		if err := checkOffset(opts.Offset); err != nil {
			return nil, err
		}
		q.boolean("bogonsOnly", opts.BogonsOnly)
		q.i64("batchSize", opts.BatchSize)
		q.i64("offset", opts.Offset)
		q.str("sort", opts.Sort)
		q.str("order", opts.Order)
		q.str("asn", opts.Asn)
		q.str("localityLanguage", opts.LocalityLanguage)
		q.boolean("isv4", opts.IsV4)
	}
	var out PrefixesListResponse
	return &out, a.c.get(ctx, "prefixes-list", q, &out)
}

// GetAddressSpaceStatsIpv4 returns IPv4 address-space monitoring statistics.
// The endpoint takes no parameters.
func (a *NetworkEngineeringAPI) GetAddressSpaceStatsIpv4(ctx context.Context) (*AddressSpaceStatsIpv4, error) {
	var out AddressSpaceStatsIpv4
	return &out, a.c.get(ctx, "address-space-stats-ipv4", nil, &out)
}

// GetNetworksByCidr returns the networks announced inside a CIDR block.
func (a *NetworkEngineeringAPI) GetNetworksByCidr(ctx context.Context, cidr string, opts *CidrOptions) (*NetworkByCIDRResponse, error) {
	if err := requireText("cidr", cidr); err != nil {
		return nil, err
	}
	q := query{}
	q.str("cidr", cidr)
	if opts != nil {
		if err := checkRange("subnetsBatchSize", opts.SubnetsBatchSize, 1, 20); err != nil {
			return nil, err
		}
		if err := checkOffset(opts.SubnetsOffset); err != nil {
			return nil, err
		}
		q.i64("depthLimit", opts.DepthLimit)
		q.str("localityLanguage", opts.LocalityLanguage)
		q.i64("subnetsBatchSize", opts.SubnetsBatchSize)
		q.i64("subnetsOffset", opts.SubnetsOffset)
	}
	var out NetworkByCIDRResponse
	return &out, a.c.get(ctx, "network-by-cidr", q, &out)
}

// GetTorExitNodes returns a page of geolocated Tor exit nodes.
// Nil opts omits every parameter.
func (a *NetworkEngineeringAPI) GetTorExitNodes(ctx context.Context, opts *TorListOptions) (*TorExitNodesResponse, error) {
	q := query{}
	if opts != nil {
		if err := checkRange("batchSize", opts.BatchSize, 1, 1000); err != nil {
			return nil, err
		}
		if err := checkOffset(opts.Offset); err != nil {
			return nil, err
		}
		q.i64("batchSize", opts.BatchSize)
		q.i64("offset", opts.Offset)
		q.str("sort", opts.Sort)
		q.str("order", opts.Order)
		q.str("localityLanguage", opts.LocalityLanguage)
	}
	var out TorExitNodesResponse
	return &out, a.c.get(ctx, "tor-exit-nodes-list", q, &out)
}
