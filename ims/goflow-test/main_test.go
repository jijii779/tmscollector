package main

import (
	"bytes"
	"testing"

	"github.com/cloudflare/goflow/v3/decoders/netflowlegacy"
)

func TestBuildFlowEvents_FromSamplePacket(t *testing.T) {
	decoded, err := netflowlegacy.DecodeMessage(bytes.NewBuffer(sampleNetFlowV5Packet()))
	if err != nil {
		t.Fatalf("decode sample failed: %v", err)
	}

	packet, ok := decoded.(netflowlegacy.PacketNetFlowV5)
	if !ok {
		t.Fatalf("unexpected decoded type: %T", decoded)
	}

	enricher := NewEnricher()
	events := BuildFlowEvents(packet, "unit-test", enricher)

	if len(events) != 6 {
		t.Fatalf("expected 6 events, got %d", len(events))
	}

	first := events[0]
	if first.Version != 5 {
		t.Fatalf("expected version 5, got %d", first.Version)
	}
	if first.Src.IP == "" || first.Dst.IP == "" {
		t.Fatalf("expected src/dst ip to be set, got src=%q dst=%q", first.Src.IP, first.Dst.IP)
	}
	if first.Application.Name == "" {
		t.Fatalf("expected application name to be set")
	}
	if first.Src.Geo.Country == "" || first.Dst.Geo.Country == "" {
		t.Fatalf("expected geo info to be set")
	}
}

func TestAppMapping(t *testing.T) {
	enricher := NewEnricher()

	app := enricher.AppForFlow(6, 12345, 443)
	if app.Name != "https" {
		t.Fatalf("expected https, got %q", app.Name)
	}

	app = enricher.AppForFlow(17, 53, 33333)
	if app.Name != "dns" {
		t.Fatalf("expected dns, got %q", app.Name)
	}

	app = enricher.AppForFlow(1, 0, 0)
	if app.Name != "other" {
		t.Fatalf("expected other, got %q", app.Name)
	}
}

func TestGenerateNetFlowV5Packet_Decode(t *testing.T) {
	pkt, err := generateNetFlowV5Packet(99, "10.1.1.10", "10.2.2.20", 34567, 443, 77, 12345, 6)
	if err != nil {
		t.Fatalf("generate packet failed: %v", err)
	}

	decoded, err := netflowlegacy.DecodeMessage(bytes.NewBuffer(pkt))
	if err != nil {
		t.Fatalf("decode generated packet failed: %v", err)
	}

	nfv5, ok := decoded.(netflowlegacy.PacketNetFlowV5)
	if !ok {
		t.Fatalf("unexpected decoded type: %T", decoded)
	}

	if nfv5.Version != 5 {
		t.Fatalf("expected version 5, got %d", nfv5.Version)
	}
	if nfv5.Count != 1 {
		t.Fatalf("expected count 1, got %d", nfv5.Count)
	}
	if len(nfv5.Records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(nfv5.Records))
	}

	rec := nfv5.Records[0]
	if rec.DPkts != 77 || rec.DOctets != 12345 {
		t.Fatalf("unexpected traffic counters packets=%d bytes=%d", rec.DPkts, rec.DOctets)
	}
	if rec.SrcPort != 34567 || rec.DstPort != 443 {
		t.Fatalf("unexpected ports src=%d dst=%d", rec.SrcPort, rec.DstPort)
	}
}
