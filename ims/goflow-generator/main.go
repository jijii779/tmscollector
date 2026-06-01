package main

import (
	"bytes"
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	target := flag.String("target", "127.0.0.1:2055", "udp target address")
	count := flag.Int("count", 1, "packet count to send")
	interval := flag.Duration("interval", 300*time.Millisecond, "interval between packets")
	dstIP := flag.String("dst-ip", "10.20.1.100", "destination IP in generated record")
	dstPort := flag.Uint("dst-port", 443, "destination port in generated record")
	flag.Parse()

	if err := runGeneratedSender(*target, *count, *interval, *dstIP, uint16(*dstPort)); err != nil {
		fmt.Fprintf(os.Stderr, "sender failed: %v\n", err)
		os.Exit(1)
	}
}

func runGeneratedSender(target string, count int, interval time.Duration, dstIP string, dstPort uint16) error {
	if count <= 0 {
		return fmt.Errorf("count must be > 0")
	}

	addr, err := net.ResolveUDPAddr("udp", target)
	if err != nil {
		return err
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	fmt.Printf("sending generated NetFlow v5 packets to %s count=%d interval=%s\n", target, count, interval)
	for i := 0; i < count; i++ {
		srcIP := fmt.Sprintf("10.10.1.%d", (i%200)+10)
		srcPort := uint16(20000 + i)
		packets := uint32(10 + i)
		bytesCount := uint32(1200 + (i * 100))

		pkt, err := generateNetFlowV5Packet(uint32(i+1), srcIP, dstIP, srcPort, dstPort, packets, bytesCount, 6)
		if err != nil {
			return err
		}

		if _, err := conn.Write(pkt); err != nil {
			return err
		}
		fmt.Printf("sent packet #%d src=%s:%d dst=%s:%d bytes=%d packets=%d\n", i+1, srcIP, srcPort, dstIP, dstPort, bytesCount, packets)

		if i < count-1 {
			time.Sleep(interval)
		}
	}

	return nil
}

func generateNetFlowV5Packet(seq uint32, srcIP, dstIP string, srcPort, dstPort uint16, packets, bytesCount uint32, proto uint8) ([]byte, error) {
	srcAddr, err := ipv4ToUint32(srcIP)
	if err != nil {
		return nil, fmt.Errorf("invalid src ip: %w", err)
	}
	dstAddr, err := ipv4ToUint32(dstIP)
	if err != nil {
		return nil, fmt.Errorf("invalid dst ip: %w", err)
	}

	now := time.Now().UTC()
	unixSecs := uint32(now.Unix())
	unixNSecs := uint32(now.Nanosecond())

	buf := bytes.NewBuffer(make([]byte, 0, 24+48))
	_ = binary.Write(buf, binary.BigEndian, uint16(5))
	_ = binary.Write(buf, binary.BigEndian, uint16(1))
	_ = binary.Write(buf, binary.BigEndian, uint32(10_000))
	_ = binary.Write(buf, binary.BigEndian, unixSecs)
	_ = binary.Write(buf, binary.BigEndian, unixNSecs)
	_ = binary.Write(buf, binary.BigEndian, seq)
	_ = binary.Write(buf, binary.BigEndian, uint8(0))
	_ = binary.Write(buf, binary.BigEndian, uint8(0))
	_ = binary.Write(buf, binary.BigEndian, uint16(0))

	_ = binary.Write(buf, binary.BigEndian, srcAddr)
	_ = binary.Write(buf, binary.BigEndian, dstAddr)
	_ = binary.Write(buf, binary.BigEndian, uint32(0))
	_ = binary.Write(buf, binary.BigEndian, uint16(1))
	_ = binary.Write(buf, binary.BigEndian, uint16(2))
	_ = binary.Write(buf, binary.BigEndian, packets)
	_ = binary.Write(buf, binary.BigEndian, bytesCount)
	_ = binary.Write(buf, binary.BigEndian, uint32(1_000))
	_ = binary.Write(buf, binary.BigEndian, uint32(2_000))
	_ = binary.Write(buf, binary.BigEndian, srcPort)
	_ = binary.Write(buf, binary.BigEndian, dstPort)
	_ = binary.Write(buf, binary.BigEndian, uint8(0))
	_ = binary.Write(buf, binary.BigEndian, uint8(0x1b))
	_ = binary.Write(buf, binary.BigEndian, proto)
	_ = binary.Write(buf, binary.BigEndian, uint8(0))
	_ = binary.Write(buf, binary.BigEndian, uint16(65010))
	_ = binary.Write(buf, binary.BigEndian, uint16(65020))
	_ = binary.Write(buf, binary.BigEndian, uint8(24))
	_ = binary.Write(buf, binary.BigEndian, uint8(24))
	_ = binary.Write(buf, binary.BigEndian, uint16(0))

	return buf.Bytes(), nil
}

func ipv4ToUint32(ipStr string) (uint32, error) {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return 0, fmt.Errorf("cannot parse ip %q", ipStr)
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return 0, fmt.Errorf("only ipv4 is supported, got %q", ipStr)
	}
	return binary.BigEndian.Uint32(ip4), nil
}
