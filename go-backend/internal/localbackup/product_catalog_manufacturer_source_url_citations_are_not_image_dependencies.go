package localbackup

// removeManufacturerProductSourceCitationsFromMediaDiscovery excludes only
// source_urls, which cites manufacturer evidence rather than display media.
// Callers use a decoded copy solely for file dependency discovery; the captured
// product snapshot retains every citation unchanged.
func removeManufacturerProductSourceCitationsFromMediaDiscovery(table string, fields map[string]any) {
	if table != "products" {
		return
	}
	spokeSpecification, ok := fields["spoke_specification"].(map[string]any)
	if !ok {
		return
	}
	delete(spokeSpecification, "source_urls")
}
