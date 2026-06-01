package main

import (
	"bytes"
	"testing"

	"github.com/cloudflare/goflow/v3/decoders/netflowlegacy"
)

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

func TestIPv4ToUint32_Invalid(t *testing.T) {
	if _, err := ipv4ToUint32("not-an-ip"); err == nil {
		t.Fatalf("expected parse error for invalid ip")
	}
}
