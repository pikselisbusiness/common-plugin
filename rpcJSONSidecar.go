package shared

import "encoding/json"

// gob, the plugin RPC encoding, sends a pointer to a zero value as nil: a
// *bool false or a *float64 0 arrives as "not set". A v2 call whose request or
// result type carries such pointers sends the value a second time as JSON, in
// a field named after it with a JSON suffix (RequestJSON, OrderJSON). A side on
// an older SDK neither fills nor reads that field and keeps the gob value, so
// the wire stays compatible both ways. TestRPCPointerTypesCarryJSON checks
// every call.
//
// This is a migration step. The next SDK release that breaks the wire anyway
// sends these values only once, in an encoding that keeps zero values, and
// drops the JSON fields.

func jsonSidecar(value any) []byte {
	data, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return data
}

// fromJSONSidecar returns the JSON copy when the other side sent one, else the
// gob value.
func fromJSONSidecar[T any](data []byte, gobValue T) T {
	if len(data) == 0 {
		return gobValue
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return gobValue
	}
	return value
}
