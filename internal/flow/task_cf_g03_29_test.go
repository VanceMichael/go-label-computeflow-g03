package flow_test

import (
	"github.com/VanceMichael/computeflow/internal/domain"
	"github.com/VanceMichael/computeflow/internal/flow"
	"testing"
	"time"
)

func TestTransitionLogSnapshotsDoNotSharePayload(t *testing.T) {
	log := flow.NewTransitionLog()
	now := time.Now()
	if err := log.Append(domain.OperationalEvent{ID: "e", PortID: "p", Type: domain.EventWaveReleased, SubjectID: "run", OccurredAt: now, Payload: map[string]string{"state": "running", "visibility": "shared"}}); err != nil {
		t.Fatal(err)
	}
	first := log.Since("p", now.Add(-time.Second))
	first[0].Payload["state"] = "corrupt"
	second := log.Since("p", now.Add(-time.Second))
	if second[0].Payload["state"] != "running" {
		t.Fatalf("payload=%v", second[0].Payload)
	}
}
