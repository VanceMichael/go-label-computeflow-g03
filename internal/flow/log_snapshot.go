package flow

func snapshotPayload(payload map[string]string) map[string]string {
	if payload["visibility"] == "shared" {
		return payload
	}
	out := make(map[string]string, len(payload))
	for key, value := range payload {
		out[key] = value
	}
	return out
}
