package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/cloudflare/goflow/v3/decoders/netflowlegacy"
)

func main() {
	mode := flag.String("mode", "sample", "run mode: sample or udp")
	listen := flag.String("listen", ":2055", "udp listen address used in udp mode")
	flag.Parse()

	enricher := NewEnricher()

	switch strings.ToLower(*mode) {
	case "sample":
		packet := sampleNetFlowV5Packet()
		if err := decodeAndPrint(packet, "sample", enricher); err != nil {
			fmt.Fprintf(os.Stderr, "sample decode failed: %v\n", err)
			os.Exit(1)
		}
	case "udp":
		if err := runUDPServer(*listen, enricher); err != nil {
			fmt.Fprintf(os.Stderr, "udp server failed: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown mode: %s (allowed: sample, udp)\n", *mode)
		os.Exit(2)
	}
}

type ASNInfo struct {
	ASN uint32 `json:"asn"`
	Org string `json:"org"`
}

type GeoInfo struct {
	Country   string  `json:"country"`
	Region    string  `json:"region"`
	City      string  `json:"city"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type AppInfo struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type Endpoint struct {
	IP   string  `json:"ip"`
	Port uint16  `json:"port"`
	ASN  ASNInfo `json:"asn"`
	Geo  GeoInfo `json:"geo"`
}

type FlowEvent struct {
	ObservedAt time.Time `json:"observed_at"`
	Version    uint16    `json:"version"`
	Source     string    `json:"source"`
	Src        Endpoint  `json:"src"`
	Dst        Endpoint  `json:"dst"`

	Protocol  uint8  `json:"protocol"`
	TCPFlags  uint8  `json:"tcp_flags"`
	Packets   uint32 `json:"packets"`
	Bytes     uint32 `json:"bytes"`
	InputIf   uint16 `json:"input_if"`
	OutputIf  uint16 `json:"output_if"`
	StartMSec uint32 `json:"start_msec"`
	EndMSec   uint32 `json:"end_msec"`

	Application AppInfo `json:"application"`
}

type Enricher struct {
	geoByPrefix map[string]GeoInfo
	asnByIP     map[string]ASNInfo
	appByPort   map[uint16]AppInfo
}

func NewEnricher() *Enricher {
	return &Enricher{
		geoByPrefix: map[string]GeoInfo{
			"10.":      {Country: "PRIVATE", Region: "RFC1918", City: "N/A", Latitude: 0, Longitude: 0},
			"172.16.":  {Country: "PRIVATE", Region: "RFC1918", City: "N/A", Latitude: 0, Longitude: 0},
			"192.168.": {Country: "PRIVATE", Region: "RFC1918", City: "N/A", Latitude: 0, Longitude: 0},
		},
		asnByIP: map[string]ASNInfo{
			"10.128.2.121": {ASN: 65001, Org: "LAB-ASN-SRC"},
			"10.128.2.1":   {ASN: 65002, Org: "LAB-ASN-DST"},
		},
		appByPort: map[uint16]AppInfo{
			22:   {Name: "ssh", Category: "remote-admin"},
			53:   {Name: "dns", Category: "infra"},
			80:   {Name: "http", Category: "web"},
			443:  {Name: "https", Category: "web"},
			3306: {Name: "mysql", Category: "database"},
			3389: {Name: "rdp", Category: "remote-admin"},
			8080: {Name: "http-alt", Category: "web"},
		},
	}
}

func (e *Enricher) ASNForIP(ip string, asFromFlow uint16) ASNInfo {
	if asFromFlow > 0 {
		return ASNInfo{ASN: uint32(asFromFlow), Org: "from-netflow"}
	}
	if asn, ok := e.asnByIP[ip]; ok {
		return asn
	}
	return ASNInfo{ASN: 0, Org: "unknown"}
}

func (e *Enricher) GeoForIP(ip string) GeoInfo {
	for prefix, geo := range e.geoByPrefix {
		if strings.HasPrefix(ip, prefix) {
			return geo
		}
	}
	return GeoInfo{Country: "unknown", Region: "unknown", City: "unknown", Latitude: 0, Longitude: 0}
}

func (e *Enricher) AppForFlow(proto uint8, srcPort, dstPort uint16) AppInfo {
	if proto != 6 && proto != 17 {
		return AppInfo{Name: "other", Category: "unknown"}
	}
	if app, ok := e.appByPort[dstPort]; ok {
		return app
	}
	if app, ok := e.appByPort[srcPort]; ok {
		return app
	}
	return AppInfo{Name: "unknown", Category: "unknown"}
}

func decodeAndPrint(packet []byte, source string, enricher *Enricher) error {
	decoded, err := netflowlegacy.DecodeMessage(bytes.NewBuffer(packet))
	if err != nil {
		return err
	}

	nfv5, ok := decoded.(netflowlegacy.PacketNetFlowV5)
	if !ok {
		return fmt.Errorf("unexpected decoded type %T", decoded)
	}

	events := BuildFlowEvents(nfv5, source, enricher)

	fmt.Printf("goflow decode success: NetFlow v%d records=%d source=%s\n", nfv5.Version, len(events), source)
	for i, event := range events {
		b, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshal event[%d]: %w", i, err)
		}
		fmt.Println(string(b))
	}

	return nil
}

func BuildFlowEvents(packet netflowlegacy.PacketNetFlowV5, source string, enricher *Enricher) []FlowEvent {
	events := make([]FlowEvent, 0, len(packet.Records))
	observedAt := time.Unix(int64(packet.UnixSecs), int64(packet.UnixNSecs))

	for _, rec := range packet.Records {
		srcIP := ipv4(rec.SrcAddr)
		dstIP := ipv4(rec.DstAddr)
		events = append(events, FlowEvent{
			ObservedAt: observedAt,
			Version:    packet.Version,
			Source:     source,
			Src: Endpoint{IP: srcIP, Port: rec.SrcPort, ASN: enricher.ASNForIP(srcIP, rec.SrcAS), Geo: enricher.GeoForIP(srcIP)},
			Dst: Endpoint{IP: dstIP, Port: rec.DstPort, ASN: enricher.ASNForIP(dstIP, rec.DstAS), Geo: enricher.GeoForIP(dstIP)},
			Protocol:    rec.Proto,
			TCPFlags:    rec.TCPFlags,
			Packets:     rec.DPkts,
			Bytes:       rec.DOctets,
			InputIf:     rec.Input,
			OutputIf:    rec.Output,
			StartMSec:   rec.First,
			EndMSec:     rec.Last,
			Application: enricher.AppForFlow(rec.Proto, rec.SrcPort, rec.DstPort),
		})
	}

	return events
}

func runUDPServer(listenAddr string, enricher *Enricher) error {
	addr, err := net.ResolveUDPAddr("udp", listenAddr)
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Printf("listening udp %s (expecting NetFlow v5 packets)\n", listenAddr)
	buf := make([]byte, 64*1024)
	for {
		n, remote, err := conn.ReadFromUDP(buf)
		if err != nil {
			return err
		}
		if err := decodeAndPrint(buf[:n], remote.String(), enricher); err != nil {
			fmt.Fprintf(os.Stderr, "decode error from %s: %v\n", remote.String(), err)
		}
	}
}

func ipv4(v uint32) string {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, v)
	return net.IP(buf).String()
}

func sampleNetFlowV5Packet() []byte {
	return []byte{
		0x00, 0x05, 0x00, 0x06, 0x00, 0x82, 0xc3, 0x48, 0x5b, 0xcd, 0xba, 0x1b, 0x05, 0x97, 0x6d, 0xc7,
		0x00, 0x00, 0x64, 0x3d, 0x08, 0x08, 0x00, 0x00, 0x0a, 0x80, 0x02, 0x79, 0x0a, 0x80, 0x02, 0x01,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x09, 0x00, 0x02, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x02, 0x4e,
		0x00, 0x82, 0x9b, 0x8c, 0x00, 0x82, 0x9b, 0x90, 0x1f, 0x90, 0xb9, 0x18, 0x00, 0x1b, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a, 0x80, 0x02, 0x77, 0x0a, 0x81, 0x02, 0x01,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x07, 0x00, 0x01, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x00, 0x94,
		0x00, 0x82, 0x95, 0xa9, 0x00, 0x82, 0x9a, 0xfb, 0x1f, 0x90, 0xc1, 0x2c, 0x00, 0x12, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a, 0x81, 0x02, 0x01, 0x0a, 0x80, 0x02, 0x77,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x01, 0x00, 0x07, 0x00, 0x00, 0x00, 0x03, 0x00, 0x00, 0x00, 0xc2,
		0x00, 0x82, 0x95, 0xa9, 0x00, 0x82, 0x9a, 0xfc, 0xc1, 0x2c, 0x1f, 0x90, 0x00, 0x16, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a, 0x80, 0x02, 0x01, 0x0a, 0x80, 0x02, 0x79,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x09, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x01, 0xf1,
		0x00, 0x82, 0x9b, 0x8c, 0x00, 0x82, 0x9b, 0x8f, 0xb9, 0x18, 0x1f, 0x90, 0x00, 0x1b, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a, 0x80, 0x02, 0x01, 0x0a, 0x80, 0x02, 0x79,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x09, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x02, 0x2e,
		0x00, 0x82, 0x9b, 0x90, 0x00, 0x82, 0x9b, 0x9d, 0xb9, 0x1a, 0x1f, 0x90, 0x00, 0x1b, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0a, 0x80, 0x02, 0x79, 0x0a, 0x80, 0x02, 0x01,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x09, 0x00, 0x02, 0x00, 0x00, 0x00, 0x05, 0x00, 0x00, 0x0b, 0xac,
		0x00, 0x82, 0x9b, 0x90, 0x00, 0x82, 0x9b, 0x9d, 0x1f, 0x90, 0xb9, 0x1a, 0x00, 0x1b, 0x06, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
}
