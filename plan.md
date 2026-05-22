# TMS (Traffic Monitoring System) Collector 구현 계획

## 변경 공지 (Confirmed)

- **확정 아키텍처**: OpenSearch 기반 저장/분석, RabbitMQ 메시지 큐, Go 수집 백엔드
- **대시보드**: HTML/JS/CSS (Phoenix 테마) 커스텀 웹 대시보드
- 세부 전환 계획: `docs/plan-opensearch-redefinition.md`, 실행 태스크: `TASKS-opensearch.md`
- 본 문서 원안(ClickHouse + Prometheus)에서 **아래 스펙으로 업데이트** 완료 (2026-05-22)

## 📋 프로젝트 개요

Go 언어로 구현하는 고성능 네트워크 트래픽 수집 및 분석 시스템

### 목표
- NetFlow v5/v9, IPFIX, sFlow 프로토콜 지원
- 초당 수십만 flow 처리 능력
- 실시간 트래픽 분석 및 이상 탐지
- 시계열 데이터 저장 및 집계
- RESTful API 및 실시간 시각화 제공

### 핵심 기능
- 멀티 프로토콜 데이터 수집
- 데이터 정규화 및 검증
- 중복 제거
- 샘플링 보정
- 시간 단위 집계 (1분/5분/1시간)
- 실시간 DDoS/Port Scan 탐지
- GeoIP/ASN 메타데이터 enrichment
- 알림 및 대시보드

---

## 🏗️ 시스템 아키텍처 (RabbitMQ 기반)

### 핵심 설계 원칙
- **느슨한 결합 (Loose Coupling)**: 수신/처리/저장 완전 분리
- **수평 확장**: 각 데몬 독립적 스케일링
- **데이터 유실 방지**: RabbitMQ persistence + ACK
- **재시도 가능**: DLQ(Dead Letter Queue) 활용

```
┌────────────────────────────────────────────────────────────┐
│  Exporter (Router/Switch) - NetFlow/sFlow/IPFIX           │
└─────────────────────┬──────────────────────────────────────┘
                      │ UDP (2055, 2056, 6343)
┌─────────────────────▼──────────────────────────────────────┐
│ 1. RECEIVER DAEMON (Go) - 경량 수신 전용                   │
│  ├─ Multi-protocol UDP Listeners                           │
│  ├─ Basic Validation (corrupt packet 필터)                │
│  ├─ Raw Packet Serialization (최소 처리)                  │
│  └─ RabbitMQ Publisher → netflow.raw queue                │
│     (Persistent delivery, Publisher confirms)              │
└─────────────────────┬──────────────────────────────────────┘
                      │
                      ▼ RabbitMQ Topic Exchange
                      │ (netflow.topic)
                      │
    ┌─────────────────┴─────────────────┐
    │    netflow.raw queue              │
    │    - Durable: true                │
    │    - TTL: 1 hour                  │
    │    - Max length: 1M messages      │
    └─────────────────┬─────────────────┘
                      │
┌─────────────────────▼──────────────────────────────────────┐
│ 2. PROCESSOR DAEMON (Go) - 멀티 인스턴스 가능              │
│  ├─ RabbitMQ Consumer (prefetch: 1000, auto-ack: false)   │
│  ├─ Protocol Decoder (v5/v9/IPFIX/sFlow)                  │
│  ├─ Data Normalization → Common Flow Format               │
│  ├─ Deduplication (in-memory LRU, 10만 엔트리)            │
│  ├─ Validation (IP/timestamp/logic)                       │
│  ├─ Sampling Correction (sFlow)                           │
│  ├─ Session Aggregation (NetFlow, in-memory)              │
│  └─ RabbitMQ Publisher → netflow.processed queue          │
│     Manual ACK after successful publish                    │
└─────────────────────┬──────────────────────────────────────┘
                      │
                      ▼ RabbitMQ Topic Exchange
                      │
    ┌─────────────────┴─────────────────┐
    │  netflow.processed queue          │
    │  - Durable: true                  │
    │  - Fanout to multiple consumers   │
    └─────────────────┬─────────────────┘
                      │
        ┌─────────────┼─────────────┐
        │             │             │
        ▼             ▼             ▼
┌───────────────┬──────────┬─────────────────┐
│ 3. DB         │ 4. ANALY │ (future)        │
│ EXPORTER      │ SIS      │ - Kafka Export  │
│ DAEMON        │ ENGINE   │ - File Archive  │
└───────────────┴──────────┴─────────────────┘

┌─────────────────────────────────────────────────────────────┐
│ 3. DB EXPORTER DAEMON (Go) - 단일 인스턴스 권장            │
│  ├─ RabbitMQ Consumer (prefetch: 5000)                     │
│  ├─ Metadata Enrichment (GeoIP/ASN with LRU cache)         │
│  ├─ Bulk Insert to ClickHouse (5000 batch)                 │
│  ├─ Time-Window Aggregation (1m/5m/1h, in-memory)          │
│  └─ Manual ACK after DB commit                             │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼ ClickHouse
                      
┌─────────────────────────────────────────────────────────────┐
│ 4. ANALYSIS ENGINE DAEMON (Go)                              │
│  ├─ Subscribe to netflow.processed (fanout)                │
│  ├─ Real-time Detection (DDoS/Scan/SYN Flood)              │
│  ├─ Alert Generation                                        │
│  └─ RabbitMQ Publisher → netflow.alerts queue              │
└─────────────────────┬───────────────────────────────────────┘
                      │
                      ▼ RabbitMQ
                      │
    ┌─────────────────┴─────────────────┐
    │    netflow.alerts queue           │
    └─────────────────┬─────────────────┘
                      │
┌─────────────────────▼───────────────────────────────────────┐
│ 5. API SERVER (Go)                                          │
│  ├─ REST API (Query ClickHouse)                            │
│  ├─ WebSocket Hub (Subscribe alerts queue)                 │
│  ├─ Alert Notifier (Webhook/Slack)                         │
│  └─ Prometheus Metrics Exporter                            │
└─────────────────────────────────────────────────────────────┘
```

### RabbitMQ Exchange & Queue 설계

```yaml
Exchanges:
  netflow.topic:
    type: topic
    durable: true
    auto_delete: false

Queues:
  netflow.raw:
    durable: true
    arguments:
      x-message-ttl: 3600000        # 1시간
      x-max-length: 1000000         # 최대 100만 메시지
      x-overflow: drop-head         # 오래된 메시지 먼저 삭제
      x-dead-letter-exchange: netflow.dlx
      
  netflow.processed:
    durable: true
    arguments:
      x-message-ttl: 1800000        # 30분
      x-max-length: 500000
      
  netflow.alerts:
    durable: true
    arguments:
      x-message-ttl: 86400000       # 24시간

  netflow.dlq:                      # Dead Letter Queue
    durable: true
    # 수동 처리 또는 재시도 로직

Bindings:
  netflow.topic → netflow.raw
    routing_key: raw.#
    
  netflow.topic → netflow.processed  
    routing_key: processed.#
    
  netflow.topic → netflow.alerts
    routing_key: alert.#
```

### 데몬별 스케일링 전략

```yaml
# 수신 데몬 (Receiver)
replicas: 1-3
reason: UDP 리스너는 포트 공유 불가, 멀티캐스트 또는 L4 LB 필요

# 처리 데몬 (Processor)  
replicas: 3-10
reason: CPU intensive, 수평 확장 용이 (RabbitMQ round-robin)

# DB 저장 데몬 (DB Exporter)
replicas: 1-2
reason: ClickHouse bulk insert, 단일 인스턴스 권장 (중복 저장 방지)

# 분석 데몬 (Analysis Engine)
replicas: 1-3
reason: 실시간 탐지, fanout 구독으로 독립 동작

# API 서버
replicas: 2-5
reason: HTTP 부하 분산
```

### Redis 필요성 재평가

**❌ 제거 항목:**
1. **중복 제거**: Processor 데몬 내 in-memory LRU로 충분 (5초 윈도우)
2. **세션 관리**: Processor 데몬 내 sync.Map으로 충분 (단일 인스턴스당 독립)
3. **GeoIP 캐싱**: in-memory LRU로 충분 (95%+ 히트율)

**⚠️ 선택적 도입 (Phase 3+):**
1. **멀티 Processor 세션 공유**: 필요시 Redis 도입
2. **API Rate Limiting**: 멀티 인스턴스 시 Redis 필요
3. **Distributed Locking**: 특정 작업 동기화 필요 시

**결론**: Phase 1-2에서는 RabbitMQ만 사용, Redis는 나중에 필요시 추가

---

## 🔄 메시지 포맷

### Raw Message (netflow.raw queue)
```go
type RawMessage struct {
    ReceivedAt  time.Time   `json:"received_at"`
    ExporterIP  string      `json:"exporter_ip"`
    Protocol    string      `json:"protocol"`     // "netflow-v5", "netflow-v9", "sflow"
    RawData     []byte      `json:"raw_data"`     // 원본 UDP 패킷
}
```

### Processed Message (netflow.processed queue)
```go
type ProcessedMessage struct {
    ID            string      `json:"id"`           // Flow ID (dedup용)
    Timestamp     time.Time   `json:"timestamp"`
    ExporterIP    string      `json:"exporter_ip"`
    SrcIP         string      `json:"src_ip"`
    DstIP         string      `json:"dst_ip"`
    SrcPort       uint16      `json:"src_port"`
    DstPort       uint16      `json:"dst_port"`
    Protocol      uint8       `json:"protocol"`
    Bytes         uint64      `json:"bytes"`
    Packets       uint64      `json:"packets"`
    TCPFlags      uint8       `json:"tcp_flags"`
    SamplingRate  uint32      `json:"sampling_rate"`
    ActualBytes   uint64      `json:"actual_bytes"`  // 샘플링 보정 후
    ActualPackets uint64      `json:"actual_packets"`
}
```

### Alert Message (netflow.alerts queue)
```go
type AlertMessage struct {
    ID        string      `json:"id"`
    Type      string      `json:"type"`         // "ddos", "port_scan", "syn_flood"
    Severity  string      `json:"severity"`     // "low", "medium", "high", "critical"
    Timestamp time.Time   `json:"timestamp"`
    SourceIP  string      `json:"source_ip"`
    TargetIP  string      `json:"target_ip"`
    Details   string      `json:"details"`
    Metrics   map[string]interface{} `json:"metrics"`
}
```

---

## 📦 디렉토리 구조 (RabbitMQ 기반)

```
netflow/
├── cmd/
│   ├── receiver/           # 1. Receiver 데몬 (UDP → RabbitMQ)
│   │   └── main.go
│   ├── processor/          # 2. Processor 데몬 (RabbitMQ → Parse → RabbitMQ)
│   │   └── main.go
│   ├── exporter/           # 3. DB Exporter 데몬 (RabbitMQ → ClickHouse)
│   │   └── main.go
│   ├── analyzer/           # 4. Analysis 데몬 (RabbitMQ → Detect → RabbitMQ)
│   │   └── main.go
│   ├── api/                # 5. API 서버
│   │   └── main.go
│   ├── cli/                # CLI 관리 도구
│   │   └── main.go
│   └── migrator/           # Database migration tool
│       └── main.go
│
├── internal/
│   ├── receiver/           # Receiver 데몬 로직
│   │   ├── listener.go     # UDP listener
│   │   ├── validator.go    # Basic validation
│   │   └── publisher.go    # RabbitMQ publisher
│   │
│   ├── processor/          # Processor 데몬 로직
│   │   ├── consumer.go     # RabbitMQ consumer
│   │   ├── decoder/
│   │   │   ├── netflow_v5.go
│   │   │   ├── netflow_v9.go
│   │   │   ├── ipfix.go
│   │   │   └── sflow.go
│   │   ├── normalizer.go   # Data normalization
│   │   ├── deduplicator.go # In-memory LRU deduplication
│   │   ├── validator.go    # Data validation
│   │   ├── session.go      # NetFlow session management
│   │   ├── sampling.go     # sFlow sampling correction
│   │   └── publisher.go    # RabbitMQ publisher
│   │
│   ├── exporter/           # DB Exporter 데몬 로직
│   │   ├── consumer.go     # RabbitMQ consumer
│   │   ├── enrichment.go   # GeoIP/ASN enrichment
│   │   ├── writer.go       # Bulk writer
│   │   ├── aggregator.go   # Time-window aggregation
│   │   └── storage/
│   │       ├── clickhouse.go
│   │       └── timescale.go
│   │
│   ├── analyzer/           # Analyzer 데몬 로직
│   │   ├── consumer.go     # RabbitMQ consumer
│   │   ├── detector/
│   │   │   ├── ddos.go     # DDoS detection
│   │   │   ├── syn_flood.go
│   │   │   └── port_scan.go
│   │   ├── trend/
│   │   │   ├── trend.go    # Long-term trend analysis
│   │   │   └── baseline.go
│   │   ├── correlation/
│   │   │   └── correlator.go
│   │   └── publisher.go    # Alert publisher
│   │
│   ├── api/                # API 서버 로직
│   │   ├── server.go       # HTTP server
│   │   ├── handlers/
│   │   │   ├── stats.go
│   │   │   ├── top.go
│   │   │   ├── query.go
│   │   │   └── alerts.go
│   │   ├── websocket/
│   │   │   ├── hub.go      # WebSocket hub
│   │   │   └── client.go
│   │   └── middleware/
│   │       ├── auth.go
│   │       └── ratelimit.go
│   │
│   ├── notifier/           # Alert 전송
│   │   ├── notifier.go
│   │   ├── webhook.go
│   │   └── slack.go
│   │
│   ├── mq/                 # RabbitMQ 공통 유틸리티
│   │   ├── connection.go   # Connection pool
│   │   ├── publisher.go    # Publisher wrapper
│   │   ├── consumer.go     # Consumer wrapper
│   │   └── setup.go        # Exchange/Queue setup
│   │
│   ├── models/             # 데이터 모델
│   │   ├── raw.go          # RawMessage
│   │   ├── flow.go         # ProcessedMessage
│   │   ├── alert.go        # AlertMessage
│   │   └── stats.go
│   │
│   ├── metrics/            # Prometheus metrics
│   │   └── metrics.go
│   │
│   └── config/             # Configuration
│       ├── config.go
│       └── loader.go
│
├── pkg/                    # Public packages
│   ├── flowid/             # Flow ID generation
│   ├── iputil/             # IP utilities
│   └── cache/              # LRU cache utilities
│
├── configs/                # Configuration files
│   ├── receiver.yaml
│   ├── processor.yaml
│   ├── exporter.yaml
│   ├── analyzer.yaml
│   ├── api.yaml
│   └── rabbitmq.yaml
│
├── deployments/            # Deployment configs
│   ├── docker/
│   │   ├── Dockerfile.receiver
│   │   ├── Dockerfile.processor
│   │   ├── Dockerfile.exporter
│   │   ├── Dockerfile.analyzer
│   │   ├── Dockerfile.api
│   │   └── docker-compose.yml
│   └── kubernetes/
│       ├── receiver-deployment.yaml
│       ├── processor-deployment.yaml
│       ├── exporter-deployment.yaml
│       ├── analyzer-deployment.yaml
│       ├── api-deployment.yaml
│       ├── rabbitmq-statefulset.yaml
│       └── opensearch-statefulset.yaml
│
├── web/                    # 커스텀 웹 대시보드 (Phoenix 테마)
│   ├── index.html          # 메인 대시보드 진입점
│   ├── assets/
│   │   ├── css/
│   │   │   ├── phoenix.min.css     # Phoenix 테마
│   │   │   └── dashboard.css       # 커스텀 스타일
│   │   ├── js/
│   │   │   ├── echarts.min.js      # Apache ECharts
│   │   │   ├── dashboard.js        # 대시보드 메인 로직
│   │   │   ├── charts/
│   │   │   │   ├── traffic.js      # System Traffic 라인 차트
│   │   │   │   ├── protocol.js     # Protocol Top N 파이 차트
│   │   │   │   ├── conversation.js # Top 5 Conversation Sankey
│   │   │   │   └── location.js     # Location Top N 차트
│   │   │   ├── components/
│   │   │   │   ├── filter-bar.js   # 상단 필터/검색 바
│   │   │   │   ├── ip-table.js     # IP/Port 상세 테이블
│   │   │   │   └── realtime.js     # 실시간 WebSocket 처리
│   │   │   └── config/
│   │   │       ├── segment.js      # 구간 설정 팝업
│   │   │       └── location.js     # Location 설정 팝업
│   │   └── fonts/
│   └── pages/
│       ├── dashboard.html  # 메인 대시보드
│       └── config.html     # 설정 페이지
│
├── migrations/             # Database migrations
│   ├── opensearch/
│   │   ├── 001_index_template_raw.json
│   │   ├── 002_index_template_aggregated.json
│   │   ├── 003_index_template_alerts.json
│   │   └── 004_ism_policy.json
│   └── rabbitmq/
│       └── setup.sh        # RabbitMQ setup script
│
├── scripts/                # Utility scripts
│   ├── setup.sh
│   ├── benchmark.sh
│   └── rabbitmq-setup.sh
│
├── docs/                   # Documentation
│   ├── api.md
│   ├── deployment.md
│   ├── architecture.md
│   └── rabbitmq.md
│
├── go.mod
├── go.sum
├── README.md
└── Makefile
```

---

## 🔧 컴포넌트별 상세 구현 계획

### 1. Receiver Daemon (수신 데몬)

#### 책임
- 멀티 프로토콜 UDP 수신
- 최소한의 검증 (corrupt packet 필터링)
- RabbitMQ로 즉시 전송

#### 핵심 구조체

```go
type RawMessage struct {
    ReceivedAt  time.Time   `json:"received_at"`
    ExporterIP  string      `json:"exporter_ip"`
    Protocol    string      `json:"protocol"`     // "netflow-v5", "netflow-v9", "sflow"
    RawData     []byte      `json:"raw_data"`     // 원본 UDP 패킷
}
```

#### 구현 세부사항

- **UDP Listener**: 각 포트별 goroutine (2055: NetFlow v5, 2056: v9/IPFIX, 6343: sFlow)
- **Receive Buffer**: 25MB로 설정하여 패킷 드롭 최소화
- **Basic Validation**: 최소 패킷 길이, Magic number 검증만 수행
- **RabbitMQ Publisher**:
  - Persistent delivery mode
  - Publisher confirms 활성화
  - Connection pool (재연결 로직)
  - Routing key: `raw.{protocol}` (예: `raw.netflow-v5`)

#### 성능 목표

- 초당 50만 패킷 수신
- UDP → RabbitMQ 레이턴시 < 1ms
- 패킷 드롭률 < 0.1%

---

### 2. Processor Daemon (처리 데몬)

#### 책임
- RabbitMQ에서 raw 메시지 소비
- 프로토콜별 디코딩
- 정규화 및 검증
- 중복 제거
- 샘플링 보정
- 세션 집계

#### 핵심 구조체

```go
type ProcessedMessage struct {
    ID            string      `json:"id"`           // Flow ID (SHA256)
    Timestamp     time.Time   `json:"timestamp"`
    ExporterIP    string      `json:"exporter_ip"`
    SrcIP         string      `json:"src_ip"`
    DstIP         string      `json:"dst_ip"`
    SrcPort       uint16      `json:"src_port"`
    DstPort       uint16      `json:"dst_port"`
    Protocol      uint8       `json:"protocol"`     // 6=TCP, 17=UDP
    Bytes         uint64      `json:"bytes"`
    Packets       uint64      `json:"packets"`
    TCPFlags      uint8       `json:"tcp_flags"`
    SamplingRate  uint32      `json:"sampling_rate"`
    ActualBytes   uint64      `json:"actual_bytes"`  // 샘플링 보정 후
    ActualPackets uint64      `json:"actual_packets"`
    InterfaceIn   uint32      `json:"interface_in"`
    InterfaceOut  uint32      `json:"interface_out"`
    SessionID     string      `json:"session_id"`    // NetFlow 세션 ID
}
```

#### 구현 세부사항

- **RabbitMQ Consumer**:
  - Prefetch count: 1000 (배치 처리)
  - Manual ACK (처리 완료 후)
  - 멀티 goroutine 처리 (worker pool)
- **Deduplication**: 
  - In-memory LRU cache (10만 엔트리, ~10MB)
  - TTL: 5초
  - Flow ID: SHA256(src_ip + dst_ip + ports + protocol + timestamp)
- **Session Management** (NetFlow):
  - `sync.Map` 기반 세션 추적
  - 5-tuple 키
  - TTL: 5분
  - 백그라운드 cleanup goroutine (1분마다)
- **Sampling Correction** (sFlow):
  - `ActualBytes = Bytes × SamplingRate`
  - `ActualPackets = Packets × SamplingRate`
- **Validation**:
  - IP 주소 유효성 (loopback/multicast 제외)
  - 타임스탬프 범위 (미래 or 1시간 이상 과거 제외)
  - Bytes/Packets 논리 검증

#### 성능 목표

- 초당 30만 flow 처리 (단일 인스턴스)
- 처리 레이턴시 < 10ms (p95)
- 수평 확장: 3-10 인스턴스

---

### 3. DB Exporter Daemon (저장 데몬)

#### 책임
- Raw flow 벌크 저장
- 시간 단위 집계 (1분/5분/1시간)
- 메타데이터 enrichment

#### 데이터베이스 스키마 (ClickHouse)

**Raw Flows Table**
```sql
CREATE TABLE flows_raw (
    timestamp DateTime64(3),
    exporter_ip IPv4,
    src_ip IPv6,
    dst_ip IPv6,
    src_port UInt16,
    dst_port UInt16,
    protocol UInt8,
    bytes UInt64,
    packets UInt64,
    tcp_flags UInt8,
    sampling_rate UInt32,
    interface_in UInt32,
    interface_out UInt32
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (timestamp, src_ip, dst_ip)
TTL timestamp + INTERVAL 7 DAY;  -- 7일 후 자동 삭제
```

**Aggregated Table (1분)**
```sql
CREATE TABLE flows_aggregated_1m (
    timestamp DateTime,
    src_ip IPv6,
    dst_ip IPv6,
    protocol UInt8,
    total_bytes UInt64,
    total_packets UInt64,
    flow_count UInt32,
    first_seen DateTime,
    last_seen DateTime
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, src_ip, dst_ip, protocol)
TTL timestamp + INTERVAL 90 DAY;
```

**Metadata Table**
```sql
CREATE TABLE ip_metadata (
    ip IPv6,
    country FixedString(2),
    city String,
    asn UInt32,
    as_org String,
    latitude Float32,
    longitude Float32,
    updated_at DateTime DEFAULT now()
) ENGINE = ReplacingMergeTree(updated_at)
ORDER BY ip;
```

#### 구현 세부사항
- **Bulk Insert**: 5000개 단위 또는 5초마다 flush
- **Aggregation Windows**: 
  - 별도 goroutine per window (1m, 5m, 1h)
  - `sync.Map` 사용으로 동시 집계
  - Ticker 기반 자동 flush
- **Metadata Enrichment**:
  - MaxMind GeoIP2 라이브러리
  - LRU 캐시 (10만 엔트리)
  - 캐시 히트율 > 95% 목표

---

### 4. Analyzer Daemon (분석 데몬)

#### 책임
- RabbitMQ에서 processed 메시지 소비 (fanout)
- 실시간 이상 탐지
- 알림 생성 및 전송
- 장기 트렌드 분석 (선택)

#### 실시간 탐지 알고리즘

**DDoS Detection**
```go
// Threshold 설정
PPS_THRESHOLD = 100,000  // packets per second
BPS_THRESHOLD = 1Gbps
SYN_THRESHOLD = 10,000   // SYN packets per second

// 10초 sliding window
if (pps > PPS_THRESHOLD) || (bps > BPS_THRESHOLD) {
    alert("DDoS detected", target_ip)
}
```

**Port Scan Detection**
```go
// 30초 내 100개 이상 다른 포트 접속
WINDOW = 30 seconds
PORT_THRESHOLD = 100

if unique_ports_count > PORT_THRESHOLD {
    alert("Port scan detected", source_ip)
}
```

**SYN Flood Detection**
```go
// SYN/ACK 비율 이상
if (syn_count / ack_count) > 10 && syn_count > 1000 {
    alert("SYN flood detected", target_ip)
}
```

#### 장기 트렌드 분석
- 일별/주별 트래픽 비교
- 성장률 계산
- Baseline 학습 (이동 평균)
- 피크 타임 분석

---

### 5. Alert & Visualization (알림 및 시각화)

#### REST API 엔드포인트

```
GET  /api/v1/stats/realtime           # 실시간 통계 (1분)
GET  /api/v1/stats/historical         # 과거 통계 (시간 범위)
GET  /api/v1/top/talkers              # Top N 송신자
GET  /api/v1/top/listeners            # Top N 수신자
GET  /api/v1/top/applications         # Top N 애플리케이션
GET  /api/v1/top/countries            # Top N 국가
POST /api/v1/query                    # 커스텀 쿼리
GET  /api/v1/alerts                   # 알림 목록
GET  /api/v1/alerts/:id               # 알림 상세
GET  /api/v1/ws                       # WebSocket 연결
GET  /metrics                         # Prometheus metrics
```

#### WebSocket 실시간 이벤트
- Flow 스트림 (샘플링)
- 알림 스트림
- 통계 업데이트 (1초마다)

#### Alert 전송
- Webhook (일반)
- Slack (ChatOps)
- Email (중요 알림)
- PagerDuty (긴급)

---

## 🛠️ 기술 스택

### Core (보안 백엔드)
- **Language**: Go 1.22+
- **Concurrency**: Goroutines + Channels
- **Serialization**: Protocol Buffers (선택사항)

### Frontend (Dashboard)
- **Framework**: Vanilla JS + HTML5 + CSS3
- **UI 테마**: Phoenix Admin Theme
- **차트 라이브러리**: Apache ECharts (Line, Pie, Sankey)
- **실시간 통신**: WebSocket (Go 백엔드)
- **데이터 형식**: REST API JSON

### Libraries

```go
// Flow parsing
github.com/cloudflare/goflow/v3
github.com/google/gopacket

// RabbitMQ (필수)
github.com/rabbitmq/amqp091-go

// Database (OpenSearch)
github.com/opensearch-project/opensearch-go/v4

// Cache (in-memory, Redis는 선택사항)
github.com/hashicorp/golang-lru/v2

// GeoIP
github.com/oschwald/geoip2-golang
github.com/oschwald/maxminddb-golang

// Web Framework
github.com/gin-gonic/gin
github.com/gorilla/websocket

// Metrics
github.com/prometheus/client_golang

// Config
github.com/spf13/viper
gopkg.in/yaml.v3

// Logging
go.uber.org/zap

// Testing
github.com/stretchr/testify
```

### Infrastructure

**필수 컴포넌트:**

- **Message Queue**: RabbitMQ 3.12+ (클러스터 모드 권장)
- **Database**: OpenSearch 2.x+ (풀텍스트 검색 + 시계열 집계)
- **Dashboard**: 커스텀 웹 UI (Phoenix 테마, HTML/JS/CSS)
- **Orchestration**: Kubernetes or Docker Compose

**선택적 컴포넌트:**

- **Cache**: Redis 7.x+ (멀티 인스턴스 세션 공유 필요 시)
- **Message Queue**: Kafka (RabbitMQ 대체, 대용량 처리)
- **CI/CD**: GitHub Actions, GitLab CI

---

## 📅 개발 로드맵

### Phase 1: MVP (Week 1-2)

**목표**: NetFlow v5 수집 + RabbitMQ + 기본 저장

- [ ] 프로젝트 구조 초기화 (RabbitMQ 기반)
- [ ] RabbitMQ 공통 유틸리티 (`internal/mq`)
- [ ] Receiver 데몬: NetFlow v5 UDP listener → RabbitMQ
- [ ] Processor 데몬: NetFlow v5 decoder + 정규화
- [ ] DB Exporter 데몬: OpenSearch bulk insert
- [ ] 기본 REST API (실시간 통계)
- [ ] Docker Compose 환경 (RabbitMQ + OpenSearch + 3 daemons)
- [ ] 단위 테스트 작성

**산출물**: NetFlow v5를 RabbitMQ를 통해 수집하여 DB에 저장하고 API로 조회 가능

---

### Phase 2: Multi-Protocol (Week 3-4)

**목표**: NetFlow v9, IPFIX, sFlow 지원

- [ ] Receiver: 멀티 포트 리스너 (2055, 2056, 6343)
- [ ] Processor: NetFlow v9 decoder (템플릿 관리)
- [ ] Processor: IPFIX decoder
- [ ] Processor: sFlow v5 decoder
- [ ] Processor: 샘플링 보정 로직 (sFlow)
- [ ] Processor: 세션 관리 (NetFlow, in-memory)
- [ ] Processor: 중복 제거 (LRU cache)
- [ ] 통합 테스트 (멀티 프로토콜 동시 처리)
- [ ] 성능 벤치마크 (초당 10만 flow)

**산출물**: 모든 주요 프로토콜 수집 가능, RabbitMQ 파이프라인 안정화

---

### Phase 3: Aggregation & Enrichment (Week 5-6)

**목표**: 집계 및 메타데이터

- [ ] DB Exporter: Time-window aggregator (1분/5분/1시간)
- [ ] DB Exporter: GeoIP/ASN enrichment (LRU 캐시)
- [ ] OpenSearch: 집계 인덱스 생성 및 저장 (1m/5m/1h)
- [ ] API: Top N 쿼리 (talkers, applications, countries)
- [ ] API: 시간 범위 쿼리
- [ ] 성능 벤치마크 (초당 30만 flow)
- [ ] RabbitMQ 모니터링 대시보드
- [ ] **Redis 필요성 재평가** (멀티 Processor 세션 공유 필요 시 도입)

**산출물**: 집계 데이터 및 메타데이터 enrichment, 운영 가능한 시스템

---

### Phase 4: Analysis & Alerting (Week 7-8)

**목표**: 실시간 탐지 및 알림

- [ ] Analyzer 데몬 구현 (RabbitMQ consumer)
- [ ] DDoS 탐지 알고리즘 (PPS/BPS threshold)
- [ ] Port Scan 탐지 (unique ports tracking)
- [ ] SYN Flood 탐지 (SYN/ACK ratio)
- [ ] Alert 메시지 생성 → RabbitMQ alerts queue
- [ ] Notifier: Webhook 알림
- [ ] Notifier: Slack 통합
- [ ] API: Alert 조회 엔드포인트
- [ ] API: WebSocket 실시간 알림 스트림
- [ ] Alert cooldown 및 deduplication

**산출물**: 이상 트래픽 실시간 탐지 및 알림, 완전한 이벤트 기반 아키텍처

---

### Phase 5: Dashboard & Visualization (Week 9-10)
**목표**: 커스텀 웹 대시보드 구현 (Phoenix 테마)

**레이아웃 구성 (3단 그리드)**:
- [ ] 상단 필터 바: 수집 구간 선택, 기간 설정 (달력 + 시/분), 실시간 모드 토글(1분 주기), 구간/Location 설정 팝업 버튼
- [ ] System Traffic 위젯: 1분 단위 Packet/Byte 선형 차트 (ECharts Line)
- [ ] Protocol Top N 위젯: TCP/UDP/HTTP 등 점유율 파이 차트 (ECharts Pie)
- [ ] Source/Destination IP&Port 위젯: 트래픽 추이 차트 + 상위 IP/Port 테이블 (Byte, Packet, Domain, Application 표시)
- [ ] Location Top N 위젯: IP 대역별 부서/건물 트래픽 점유율 차트
- [ ] Top 5 Conversation 위젯: Src IP ↔ Dst IP 흐름 Sankey 다이어그램

**설정 화면**:
- [ ] 구간 설정 팝업: 수집 구간 명칭 + Collector IP 매핑 CRUD
- [ ] Location 설정 팝업: IP 대역(CIDR/Range) + 부서명 + 건물명 등록/수정/삭제

**운영 도구**:
- [ ] WebSocket 실시간 스트림 연동
- [ ] 커스텀 쿼리 API 엔드포인트
- [ ] Health check 엔드포인트
- [ ] Kubernetes 배포 설정
- [ ] 문서화 (API, 운영 가이드)

**산출물**: Phoenix 테마 기반 프로덕션 레디 대시보드

---

### Phase 6: Advanced Features (Week 11-12)
**목표**: 고급 분석 및 최적화

- [ ] 장기 트렌드 분석
- [ ] Baseline 학습
- [ ] 보안 상관관계 분석
- [ ] 트래픽 예측 (간단한 통계 기반)
- [ ] 분산 수집 (collector cluster)
- [ ] 성능 최적화 (프로파일링)
- [ ] 부하 테스트 (초당 50만 flow)
- [ ] 장애 복구 테스트

**산출물**: 엔터프라이즈급 기능 완성

---

## 🎯 성능 목표

### Throughput
- **목표**: 초당 50만 flow 처리 (단일 노드)
- **확장**: 수평 확장으로 초당 수백만 flow

### Latency
- **수집 → 저장**: < 1초 (p99)
- **API 응답**: < 100ms (p95)
- **실시간 탐지**: < 5초

### Resource Usage
- **CPU**: 코어당 10만 flow/sec
- **Memory**: 8GB 이하 (100만 active session 기준)
- **Network**: 1Gbps 이상

### Reliability
- **Uptime**: 99.9%
- **Packet Drop Rate**: < 0.1%
- **Data Loss**: 0% (적절한 버퍼링)

---

## 🧪 테스트 전략

### 단위 테스트
- 각 decoder별 테스트 (v5/v9/IPFIX/sFlow)
- Normalizer 테스트
- Aggregator 테스트
- Detector 알고리즘 테스트
- **Coverage 목표**: > 80%

### 통합 테스트
- End-to-end flow 처리
- 멀티 프로토콜 동시 수신
- 데이터베이스 저장/조회
- API 엔드포인트

### 성능 테스트
- Flow generator로 부하 생성
- 초당 10만/50만/100만 flow 테스트
- 메모리 프로파일링
- CPU 프로파일링

### 장애 테스트
- 데이터베이스 연결 끊김
- 메모리 부족 시나리오
- Graceful shutdown

---

## 🚀 배포 전략

### Development (Docker Compose)

```yaml
version: '3.8'
services:
  rabbitmq:
    image: rabbitmq:3.12-management
    ports:
      - "5672:5672"
      - "15672:15672"
    volumes:
      - rabbitmq_data:/var/lib/rabbitmq
  
  clickhouse:
    image: clickhouse/clickhouse-server:23.8
    ports:
      - "9000:9000"
      - "8123:8123"
    volumes:
      - clickhouse_data:/var/lib/clickhouse
  
  receiver:
    build:
      context: .
      dockerfile: deployments/docker/Dockerfile.receiver
    ports:
      - "2055:2055/udp"
      - "2056:2056/udp"
      - "6343:6343/udp"
    depends_on:
      - rabbitmq
  
  processor:
    build:
      context: .
      dockerfile: deployments/docker/Dockerfile.processor
    deploy:
      replicas: 3
    depends_on:
      - rabbitmq
  
  exporter:
    build:
      context: .
      dockerfile: deployments/docker/Dockerfile.exporter
    depends_on:
      - rabbitmq
      - clickhouse
  
  analyzer:
    build:
      context: .
      dockerfile: deployments/docker/Dockerfile.analyzer
    depends_on:
      - rabbitmq
  
  api:
    build:
      context: .
      dockerfile: deployments/docker/Dockerfile.api
    ports:
      - "8080:8080"
    depends_on:
      - clickhouse
      - rabbitmq
  
  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    volumes:
      - grafana_data:/var/lib/grafana

volumes:
  rabbitmq_data:
  clickhouse_data:
  grafana_data:
```

### Production (Kubernetes)

```yaml
# 주요 컴포넌트
Components:
  - StatefulSet: rabbitmq (3 replicas, cluster mode)
  - StatefulSet: clickhouse (3 replicas, replication)
  - Deployment: receiver (1-3 replicas, NodePort UDP)
  - Deployment: processor (3-10 replicas, HPA)
  - Deployment: exporter (1-2 replicas)
  - Deployment: analyzer (1-3 replicas)
  - Deployment: api (2-5 replicas, HPA)
  
Auto-scaling:
  - HPA: processor (CPU > 70%)
  - HPA: api (CPU > 60% or Request rate)
  - VPA: 메모리 자동 조정 (선택)

High Availability:
  - PodDisruptionBudget: 최소 2 replicas 유지
  - AntiAffinity: 같은 노드에 같은 Pod 배치 방지
  - ReadinessProbe: 트래픽 전 health check
  - LivenessProbe: 장애 Pod 자동 재시작
```

### Monitoring
- Prometheus metrics (flows/sec, errors, latency)
- Grafana dashboards
- Alertmanager (시스템 알림)
- Log aggregation (ELK/Loki)

---

## 📝 설정 예시

### RabbitMQ 설정 (rabbitmq.yaml)

```yaml
# rabbitmq.yaml
rabbitmq:
  host: localhost
  port: 5672
  username: guest
  password: guest
  vhost: /
  
  connection_pool:
    size: 10
    max_idle: 5
  
  publisher:
    confirm_mode: true
    mandatory: true
    persistent: true
  
  consumer:
    prefetch_count: 1000
    auto_ack: false
    requeue_on_error: true
  
  exchanges:
    - name: netflow.topic
      type: topic
      durable: true
  
  queues:
    - name: netflow.raw
      durable: true
      ttl: 3600000        # 1시간
      max_length: 1000000
    - name: netflow.processed
      durable: true
      ttl: 1800000        # 30분
    - name: netflow.alerts
      durable: true
      ttl: 86400000       # 24시간
```

### Receiver 설정 (receiver.yaml)

```yaml
# receiver.yaml
receiver:
  listeners:
    - protocol: netflow-v5
      port: 2055
      buffer_size: 26214400  # 25MB
    - protocol: netflow-v9
      port: 2056
      buffer_size: 26214400
    - protocol: sflow
      port: 6343
      buffer_size: 26214400
  
  validation:
    min_packet_size: 20
    check_magic_number: true
  
  rabbitmq:
    routing_key_prefix: "raw"
    batch_size: 100
    flush_interval: 1s

metrics:
  listen: ":9091"
  path: "/metrics"

logging:
  level: info
  format: json
```

### Processor 설정 (processor.yaml)

```yaml
# processor.yaml
processor:
  rabbitmq:
    queue: netflow.raw
    prefetch: 1000
    workers: 10
  
  deduplication:
    enabled: true
    cache_size: 100000
    ttl: 5s
  
  session:
    enabled: true
    ttl: 5m
    cleanup_interval: 1m
  
  validation:
    max_future_offset: 1m
    max_past_offset: 1h
    reject_private_ip: false
  
  output:
    routing_key: "processed"
    batch_size: 500

metrics:
  listen: ":9092"

logging:
  level: info
```

### Exporter 설정 (exporter.yaml)

```yaml
# exporter.yaml
exporter:
  rabbitmq:
    queue: netflow.processed
    prefetch: 5000
  
  database:
    type: clickhouse
    host: localhost:9000
    database: netflow
    username: default
    password: ""
    
    connection_pool:
      max_open: 10
      max_idle: 5
  
  bulk_insert:
    batch_size: 5000
    flush_interval: 5s
    max_retries: 3
  
  aggregation:
    enabled: true
    windows: [1m, 5m, 1h]
  
  enrichment:
    geoip:
      enabled: true
      db_path: /data/GeoLite2-City.mmdb
      cache_size: 100000
    asn:
      enabled: true
      db_path: /data/GeoLite2-ASN.mmdb

metrics:
  listen: ":9093"
```

### Analyzer 설정 (analyzer.yaml)

```yaml
# analyzer.yaml
analyzer:
  rabbitmq:
    queue: netflow.processed
    prefetch: 1000
  
  detection:
    ddos:
      enabled: true
      pps_threshold: 100000
      bps_threshold: 1000000000  # 1Gbps
      syn_threshold: 10000
      window: 10s
    
    port_scan:
      enabled: true
      port_threshold: 100
      window: 30s
    
    syn_flood:
      enabled: true
      syn_ack_ratio: 10
      min_syn_count: 1000
  
  alerting:
    cooldown: 5m
    deduplication: true
    routing_key: "alert"

metrics:
  listen: ":9094"
```

### API 설정 (api.yaml)

```yaml
# api.yaml
api:
  listen: ":8080"
  
  database:
    type: clickhouse
    host: localhost:9000
    database: netflow
    username: default
    password: ""
  
  rabbitmq:
    alert_queue: netflow.alerts
  
  cors:
    enabled: true
    origins: ["*"]
  
  rate_limit:
    enabled: true
    requests_per_second: 100
    burst: 200
  
  websocket:
    enabled: true
    path: "/ws"
    ping_interval: 30s
  
  notifier:
    webhook:
      enabled: true
      url: "https://hooks.slack.com/..."
      timeout: 5s
    slack:
      enabled: false
      token: ""
      channel: "#alerts"

metrics:
  listen: ":9095"
```

---

## 🔐 보안 고려사항

### Network
- UDP 포트 방화벽 제한 (trusted exporter만)
- Rate limiting (per exporter IP)

### API
- API key 인증
- Rate limiting
- CORS 설정

### Data
- IP 주소 마스킹 옵션 (GDPR)
- 데이터 retention 정책
- 접근 로그

---

## 📚 참고 문서

### RFCs
- RFC 3954: NetFlow v5
- RFC 3954: NetFlow v9
- RFC 7011: IPFIX
- RFC 3176: sFlow v5

### 기존 프로젝트
- CloudFlare GoFlow
- ElastiFlow
- pmacct
- nfdump

---

## ✅ 체크리스트

### 개발 시작 전

- [ ] Go 1.22+ 설치
- [ ] Docker/Docker Compose 설치
- [ ] RabbitMQ 로컬 환경 구성 (Management UI 활성화)
- [ ] OpenSearch 로컬 환경 구성 (OpenSearch Dashboards 옵션)
- [ ] MaxMind GeoIP 데이터베이스 다운로드
- [ ] 개발 환경 설정 (IDE, linter, formatter)
- [ ] RabbitMQ 기본 개념 숙지 (Exchange, Queue, Routing)

### MVP 완료 기준

- [ ] NetFlow v5 수신 및 파싱
- [ ] RabbitMQ 파이프라인 동작 (raw → processed)
- [ ] DB 저장 성공
- [ ] 단위 테스트 통과
- [ ] API로 데이터 조회 가능
- [ ] Docker Compose로 전체 시스템 실행 가능
- [ ] RabbitMQ Management UI에서 큐 상태 확인 가능

### Production Ready 기준

- [ ] 모든 프로토콜 지원 (v5/v9/IPFIX/sFlow)
- [ ] 초당 50만 flow 처리 성공 (부하 테스트)
- [ ] RabbitMQ 클러스터 모드 테스트
- [ ] 데이터 유실 0% (장애 시나리오 테스트)
- [ ] 테스트 커버리지 > 80%
- [ ] 문서화 완료 (API, 운영, 아키텍처)
- [ ] Kubernetes 배포 성공
- [ ] 24시간 안정성 테스트 통과
- [ ] 보안 검토 완료
- [ ] 모니터링 대시보드 구성 (Grafana)

---

## 🤝 기여 가이드

### 코드 스타일
- `gofmt` 사용
- `golangci-lint` 통과
- 함수 주석 작성 (exported functions)

### Commit Convention
```
feat: Add NetFlow v9 decoder
fix: Fix memory leak in session manager
docs: Update API documentation
test: Add unit tests for aggregator
perf: Optimize bulk insert performance
```

### PR 프로세스
1. Feature branch 생성
2. 코드 작성 + 테스트
3. PR 생성 (템플릿 사용)
4. Code review
5. CI 통과 후 merge

---

## 📞 문의 및 지원

### 이슈 트래킹
- GitHub Issues 사용
- 버그 리포트 템플릿
- Feature request 템플릿

### 문서
- API 문서: `/docs/api.md`
- 배포 가이드: `/docs/deployment.md`
- 아키텍처: `/docs/architecture.md`

---

---

## 📊 아키텍처 결정 요약

### ✅ 채택된 기술

| 컴포넌트 | 기술 | 이유 |
|---------|------|------|
| Message Queue | RabbitMQ | 수신/처리 분리, 백프레셔 처리, 재시도 가능, 데이터 유실 방지 |
| Database | OpenSearch | 풀텍스트 검색 + 시계열 집계, ISM 기반 수명주기, Prometheus 불필요 |
| Cache | In-memory LRU | 중복 제거/GeoIP 캐싱에 충분, 운영 복잡도 낮음 |
| Web Framework | Gin | 고성능, 미들웨어 풍부, Go 생태계 표준 |
| Dashboard | HTML/JS/CSS (Phoenix 테마) | 커스텀 UI, 외부 의존 없음, ECharts 차트 |

### ❌ 제외된 기술 (초기)

| 기술 | 제외 이유 | 재검토 시점 |
|------|----------|-----------|
| Redis | 메모리 캐시로 충분, 추가 인프라 불필요 | Phase 3+ (멀티 인스턴스 세션 공유 필요 시) |
| Kafka | RabbitMQ로 충분, 운영 복잡도 높음 | 초당 100만 flow 이상 필요 시 |
| Grafana | 커스텀 대시보드로 대체 | 특수 시각화 요구 발생 시 |
| Prometheus | OpenSearch 시스템 지표 적재로 대체 | 기존 Prometheus 생태계 연동 필요 시 |

### 🎯 핵심 아키텍처 특징

1. **이벤트 기반 (Event-Driven)**: RabbitMQ 기반 비동기 파이프라인
2. **마이크로서비스**: 5개 독립 데몬 (Receiver, Processor, Exporter, Analyzer, API)
3. **수평 확장**: 각 데몬 독립적 스케일링
4. **데이터 안전성**: RabbitMQ persistent + ACK, 재시도 로직
5. **느슨한 결합**: 컴포넌트 간 직접 의존 없음
6. **커스텀 대시보드**: Phoenix 테마 기반 HTML/JS/CSS 단일 페이지 앱

---

## 🔀 아키텍처 대안: 프로토콜별 데몬 분리

### 논의 배경

초기 설계는 **기능별 분리** (Receiver, Processor 등)로 구성했으나, **프로토콜별 분리** (v5, v9, sFlow 각각 독립 데몬) 옵션도 고려해야 함.

### 옵션 비교

#### 옵션 A: 기능별 분리 (현재 구조) ✅ 채택

```
Receiver (통합) → Processor (통합) → Exporter
  ├─ v5                ├─ v5 decoder
  ├─ v9                ├─ v9 decoder
  └─ sFlow             └─ sFlow decoder

총 5개 데몬
```

**장점:**
- ✅ 빠른 개발 (코드 중복 최소)
- ✅ 운영 단순 (5개 데몬만 관리)
- ✅ 리소스 효율 (중복 실행 없음)
- ✅ 공통 로직 공유 (정규화, 검증)

**단점:**
- ⚠️ 프로토콜별 장애 격리 약함
- ⚠️ 프로토콜별 독립 스케일링 제한

#### 옵션 B: 프로토콜별 완전 분리

```
Receiver-v5 → Processor-v5 → Exporter
Receiver-v9 → Processor-v9 → Exporter
Receiver-SF → Processor-SF → Exporter

총 9개 데몬
```

**장점:**
- ✅ 완벽한 장애 격리
- ✅ 프로토콜별 독립 스케일링
- ✅ 프로토콜별 최적화 용이

**단점:**
- ❌ 코드 중복 (3배)
- ❌ 운영 복잡도 (9개 데몬)
- ❌ 리소스 낭비 (중복 실행)

#### 옵션 C: 하이브리드 (수신만 분리)

```
Receiver-NetFlow → Processor (통합) → Exporter
Receiver-sFlow   →

총 7개 데몬
```

**장점:**
- ✅ UDP 수신 장애 격리
- ⚠️ Processor 코드 공유

**단점:**
- ⚠️ Processor 장애는 전체 영향

### 결정 사항

#### Phase 1-2 (현재): 기능별 분리 유지 ✅

**근거:**
1. **빠른 MVP 검증**: 코드 중복 없이 신속 개발
2. **운영 경험 부족**: 단순 구조로 학습 곡선 최소화
3. **트래픽 패턴 미확인**: 프로토콜별 특성 파악 필요
4. **리소스 제약**: 개발 초기 인프라 비용 절감

**인터페이스 기반 설계로 전환 대비:**

```go
// 나중에 분리 가능한 구조
type Decoder interface {
    Decode([]byte) (*Flow, error)
    Protocol() string
}

// 프로토콜별 메트릭 수집
prometheus.NewCounterVec("flows_total", []string{"protocol"})
prometheus.NewHistogramVec("decode_latency", []string{"protocol"})
```

#### Phase 3+ (프로덕션): 조건부 전환 검토 ⚠️

**전환 조건:**

```python
if UDP_packet_drop_rate > 1%:
    # 수신 분리 검토
    consider_split_receiver()

if protocol_traffic_ratio_diff > 10x:
    # 프로토콜별 스케일링 필요
    consider_hybrid_architecture()

if protocol_processing_time_diff > 5x:
    # Processor 완전 분리 검토
    consider_full_separation()

if team_size > 5 and protocol_ownership_clear:
    # 팀별 프로토콜 담당 시
    consider_full_separation()
```

**전환 시 RabbitMQ Routing 활용:**

```yaml
# 현재: 통합 큐
raw.* → netflow.raw

# 전환: 프로토콜별 큐
raw.v5 → netflow.raw.v5
raw.v9 → netflow.raw.v9
raw.sflow → netflow.raw.sflow

# Consumer 필터링
processor-v5: netflow.raw.v5만 구독
processor-v9: netflow.raw.v9만 구독
```

### 실제 운영 고려사항

#### 프로토콜 유사성

- **NetFlow v5/v9/IPFIX**: 구조 유사 (템플릿 유무 차이), 통합 가능
- **sFlow**: 완전히 다른 구조 (샘플링 기반), 분리 고려 가치 있음

#### 일반적인 운영 패턴

```yaml
트래픽 분포:
  - 대부분 단일 프로토콜 dominant (70%+)
  - 혼재 사용은 드묾

장애 패턴:
  - UDP 버퍼 오버플로 (수신 계층)
  - 파서 버그는 드묾 (검증된 라이브러리 사용)

스케일링 필요:
  - 전체 트래픽 증가가 일반적
  - 프로토콜별 차등 스케일링은 드묾
```

### 모니터링 기반 의사결정

**수집할 메트릭:**

```go
// 프로토콜별 처리 시간
decode_duration_seconds{protocol="netflow-v5"} 0.001
decode_duration_seconds{protocol="netflow-v9"} 0.005
decode_duration_seconds{protocol="sflow"} 0.010

// 프로토콜별 에러율
decode_errors_total{protocol="netflow-v5"} 10
decode_errors_total{protocol="netflow-v9"} 50
decode_errors_total{protocol="sflow"} 5

// 프로토콜별 트래픽 비율
flows_received_total{protocol="netflow-v5"} 100000
flows_received_total{protocol="netflow-v9"} 50000
flows_received_total{protocol="sflow"} 10000
```

**6개월 후 재평가:**
- 메트릭 분석으로 병목 지점 파악
- 장애 이력 분석으로 격리 필요성 판단
- 비용/복잡도 trade-off 재계산

### 요약

| 결정 | 근거 |
|------|------|
| ✅ Phase 1-2: 기능별 분리 유지 | 빠른 개발, 운영 단순, 트래픽 패턴 파악 |
| ⚠️ Phase 3+: 조건부 전환 검토 | 메트릭 기반 의사결정, 점진적 전환 |
| 🔧 인터페이스 기반 설계 | 나중에 분리 전환 용이하게 준비 |

---

**Last Updated**: 2026-05-21  
**Version**: 2.1 (프로토콜 분리 논의 추가)  
**Status**: Planning Phase  
**Architecture**: Event-Driven Microservices (기능별 분리)
