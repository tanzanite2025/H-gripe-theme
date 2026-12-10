package localbackup

// removeManufacturerProductSourceCitationsFromMediaDiscovery excludes only
// source_urls, which cites manufacturer evidence rather than display media.
// Callers use a decoded copy solely for file dependency discovery; the captured
// product snapshot retains every citation unchanged.
func removeManufacturerProductSourceCitationsFromMediaDiscovery(table string, fields map[string]any) {
	if table != "products" {
		return
	}
	for _, field := range []string{"spoke_specification", "spoke_nipple_specification"} {
		specification, ok := fields[field].(map[string]any)
		if ok {
			delete(specification, "source_urls")
		}
	}
}
