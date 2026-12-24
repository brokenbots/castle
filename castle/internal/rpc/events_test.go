package rpc

import (
	"testing"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	criteria "github.com/brokenbots/criteria/sdk"
	pb "github.com/brokenbots/criteria/sdk/pb/criteria/v1"
)

// TestAuditLossPayloadRoundTrip pins the dispatch for the audit.loss payload
// arm (added to the upstream wire contract in criteria/sdk 82a0a7c56cdc).
// Without the newPayloadForType, payloadMessage and setPayload cases in
// events.go, SubmitEvents rejects audit_loss envelopes with
// "marshal: unknown payload arm" and the SDK conformance suite fails
// EnvelopeRoundTrip and TypeStringStability.
func TestAuditLossPayloadRoundTrip(t *testing.T) {
	sent := &criteria.Envelope{
		SchemaVersion: int32(criteria.SchemaVersion),
		RunId:         "run-audit-loss",
		Ts:            timestamppb.Now(),
		Payload: &pb.Envelope_AuditLoss{AuditLoss: &pb.AuditLoss{
			DroppedEntries:   3,
			AttemptedEntries: 42,
			LastError:        "pipeline dropped",
		}},
	}
	if got := criteria.TypeString(sent); got != "audit.loss" {
		t.Fatalf("TypeString: want \"audit.loss\", got %q", got)
	}

	ev, err := envelopeToEvent(sent)
	if err != nil {
		t.Fatalf("envelopeToEvent: %v", err)
	}
	if ev.Type != "audit.loss" {
		t.Fatalf("stored discriminator: want \"audit.loss\", got %q", ev.Type)
	}

	received, err := eventToEnvelope(ev)
	if err != nil {
		t.Fatalf("eventToEnvelope: %v", err)
	}
	recv, ok := received.Payload.(*pb.Envelope_AuditLoss)
	if !ok {
		t.Fatalf("restored payload arm: want *pb.Envelope_AuditLoss, got %T", received.Payload)
	}
	if !proto.Equal(sent.GetAuditLoss(), recv.AuditLoss) {
		t.Fatalf("payload round-trip mismatch\n sent: %v\n recv: %v", sent.GetAuditLoss(), recv.AuditLoss)
	}
}
