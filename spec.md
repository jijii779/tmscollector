# TMS (Traffic Monitoring System) Collector - Technical Specification

**Version**: 1.0  
**Date**: 2026-05-21  
**Status**: Draft  
**Owner**: TMS Tech Team

---

## 1. Executive Summary

### 1.1 Project Vision

고성능 네트워크 트래픽 수집 및 분석 시스템으로, 실시간 트래픽 모니터링과 보안 위협 탐지를 통해 네트워크 운영 효율성과 보안을 향상시킨다.

### 1.2 Core Capabilities

- **Multi-Protocol Collection**: NetFlow v5/v9, IPFIX, sFlow 지원
- **High Performance**: 초당 50만 flow 처리
- **Real-time Analysis**: DDoS, Port Scan, SYN Flood 실시간 탐지
- **Time-Series Storage**: 90일 히스토리 데이터 보관
- **Rich API**: RESTful API 및 WebSocket 실시간 스트림

### 1.3 Architecture Pattern

**Event-Driven Microservices** with **Message Queue** (RabbitMQ)

```
Network Devices (Exporter) → Collector → Pre-Processor → Database Exporter → Analysis → Alert/Visualization
                                  ↓            ↓                ↓                ↓              ↓
                              수신/저장    프로토콜 디코딩    DB 적재/집계      실시간 탐지    대시보드/알림
```

**Architecture Diagram**: See `tms시스템.png` and `tms시스템2.png` for detailed component flow and optimization strategies.

**Key Components**:
1. **Collector**: Exporter에서 전송된 데이터 수신, 데이터 정규화, 중복 제거, 오류 검증 수행
2. **Pre-Processor**: 원시 데이터 주요 필드(IP, Port, Protocol, Byte/Packet 수 등) 추출, sFlow 샘플링 비율 보정, NetFlow 세션 단위 집계 수행
3. **Database Exporter**: Raw 데이터 저장, Aggregated 집계 저장, Metadata (ASN, Geo, Application) 보조 정보 저장
4. **Analysis**: 실시간 탐지 (DDoS, Port Scan), 장기 분석 (트래픽 트렌드, 용량 계획, 보안 이벤트 상관관계 분석)
5. **Alert/Visualization**: 대시보드/리포트, 사격화된 운영자 알림

---

## 2. System Architecture

### 2.1 Design Principles

| Principle | Description | Impact |
|-----------|-------------|--------|
| **Loose Coupling** | 수신/처리/저장 완전 분리 | 독립적 배포 및 확장 |
| **Horizontal Scalability** | 각 데몬 독립적 스케일링 | 트래픽 증가 대응 |
| **Data Durability** | RabbitMQ persistence + ACK | 데이터 유실 방지 |
| **Fault Tolerance** | DLQ + 재시도 로직 | 장애 복구 |
| **Observability** | 모든 컴포넌트 메트릭 노출 | 운영 가시성 |
| **Code Quality** | 80% coverage, linting, code review | 유지보수성 |
| **Test-First** | TDD 원칙, unit/integration/performance tests | 안정성 |
| **UX Consistency** | API/로그/설정/메트릭 표준화 | 사용 편의성 |
| **Performance** | 50만 flows/sec, <1s latency | 실시간 처리 |

### 2.2 Non-Negotiable Requirements

모든 개발 작업은 다음 4가지 핵심 요구사항을 **반드시** 충족해야 합니다:

#### I. Code Quality (NON-NEGOTIABLE)

**Standards**:
- Code review mandatory (minimum 1 approver)
- `golangci-lint` must pass (gofmt, govet, staticcheck, errcheck)
- Cyclomatic complexity < 15
- Function length < 50 lines
- Test coverage ≥ 80% (Phase 1: 60% → Phase 6: 80%)

**Documentation**:
- GoDoc comments on all exported functions/types
- Inline comments for complex logic
- Up-to-date README and API documentation

**Verification**:
```bash
make lint          # golangci-lint run
make test-coverage # Test coverage report
```

#### II. Test-First Development (NON-NEGOTIABLE)

**TDD Cycle**: Test → Implement → Refactor

**Test Coverage**:
- **Unit Tests**: All core logic (decoder, normalizer, validator, detector)
- **Integration Tests**: End-to-end pipeline (UDP → RabbitMQ → ClickHouse)
- **Performance Tests**: Throughput, latency benchmarks
- **Failure Tests**: Fault injection scenarios (RabbitMQ down, network delays)

**Test Structure**:
- Given-When-Then pattern
- Table-driven tests (Go idiom)
- Mock/Stub with testify/mock

**Verification**:
```bash
make test       # Run all tests
make test-race  # Race condition detection
make test-bench # Performance benchmarks
```

#### III. UX Consistency (NON-NEGOTIABLE)

**API Consistency**:
- RESTful naming: plural nouns (`/api/v1/flows`, `/api/v1/alerts`)
- Standard HTTP status codes (200, 201, 400, 404, 500)
- Unified error response format:
  ```json
  {
    "error": "error_code",
    "message": "Human-readable message",
    "details": {...}
  }
  ```

**Logging Consistency**:
- Structured JSON logs (zap)
- Log levels: DEBUG, INFO, WARN, ERROR
- Context fields: request_id, component, flow_id

**Configuration Consistency**:
- YAML-based configuration
- Environment variable overrides
- Example configs provided (`configs/*.yaml.example`)

**Metrics Consistency**:
- Prometheus naming: `<namespace>_<subsystem>_<name>_<unit>`
- Example: `netflow_flows_processed_total`, `netflow_decode_duration_seconds`

#### IV. Performance Requirements (NON-NEGOTIABLE)

**Throughput Targets**:
- Phase 1: 50k flows/sec (MVP)
- Phase 2: 100k flows/sec (Multi-Protocol)
- Phase 3: 300k flows/sec (Aggregation)
- Phase 6: 500k flows/sec (Production-Ready)

**Latency Targets**:
- UDP → RabbitMQ: < 1ms
- RabbitMQ → Processing: < 10ms (p95)
- Processing → ClickHouse: < 100ms (p95)
- End-to-End: < 1s (p99)
- API Response: < 100ms (p95)

**Resource Efficiency**:
- CPU: 100k flows/sec per core
- Memory: LRU cache limits (dedup 100k entries, GeoIP 100k entries)
- Network: Packet drop rate < 0.1%

**Verification**:
```bash
make benchmark  # Load testing with Flow Generator
make profile    # CPU/Memory profiling (pprof)
make load-test  # API load testing (k6 or vegeta)
```

---

### 2.3 Component Architecture

### 2.2 Component Architecture

#### 2.2.1 Receiver Daemon

**책임**: UDP 수신 및 RabbitMQ 전송

```go
// 핵심 구조체
type RawMessage struct {
    ReceivedAt  time.Time   `json:"received_at"`
    ExporterIP  string      `json:"exporter_ip"`
    Protocol    string      `json:"protocol"`     // "netflow-v5", "netflow-v9", "sflow"
    RawData     []byte      `json:"raw_data"`     // 원본 UDP 패킷
}
```

**성능 요구사항**:
- Throughput: 50만 packets/sec
- Latency: UDP → RabbitMQ < 1ms
- Packet Drop Rate: < 0.1%

**구현 세부사항**:
- UDP 버퍼: 25MB per port
- Goroutine per port (2055, 2056, 6343)
- RabbitMQ persistent delivery + confirms
- Connection pool with auto-reconnect

#### 2.2.2 Processor Daemon

**책임**: 프로토콜 디코딩, 정규화, 검증, 중복 제거

```go
// 핵심 구조체
type ProcessedMessage struct {
    ID            string      `json:"id"`           // SHA256 hash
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
    SessionID     string      `json:"session_id"`    // NetFlow 세션 ID
}
```

**성능 요구사항**:
- Throughput: 30만 flows/sec (단일 인스턴스)
- Latency: 처리 < 10ms (p95)
- Scalability: 3-10 인스턴스 수평 확장

**구현 세부사항**:
- RabbitMQ consumer (prefetch: 1000)
- Worker pool (10 goroutines)
- Deduplication: LRU cache (10만 엔트리, 5초 TTL)
- Session management: sync.Map (5분 TTL)
- Protocol decoders: v5/v9/IPFIX/sFlow
- Sampling correction (sFlow)

#### 2.2.3 DB Exporter Daemon

**책임**: 벌크 저장, 집계, Enrichment

**성능 요구사항**:
- Throughput: 50만 flows/sec
- Bulk Insert: 5000 batch or 5s interval
- Enrichment Cache Hit Rate: > 95%

**구현 세부사항**:
- RabbitMQ consumer (prefetch: 5000)
- GeoIP/ASN enrichment (LRU 10만 엔트리)
- Time-window aggregation (1m/5m/1h)
- ClickHouse bulk insert with retries

#### 2.2.4 Analyzer Daemon

**책임**: 실시간 탐지, 알림 생성

```go
// 핵심 구조체
type AlertMessage struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`      // "ddos", "port_scan", "syn_flood"
    Severity  string                 `json:"severity"`  // "low", "medium", "high", "critical"
    Timestamp time.Time              `json:"timestamp"`
    SourceIP  string                 `json:"source_ip"`
    TargetIP  string                 `json:"target_ip"`
    Details   string                 `json:"details"`
    Metrics   map[string]interface{} `json:"metrics"`
}
```

**Detection Algorithms**:

1. **DDoS Detection**
   - PPS Threshold: 100,000 packets/sec
   - BPS Threshold: 1 Gbps
   - Window: 10 seconds

2. **Port Scan Detection**
   - Port Threshold: 100 unique ports
   - Window: 30 seconds

3. **SYN Flood Detection**
   - SYN/ACK Ratio: > 10
   - Minimum SYN Count: 1,000

**구현 세부사항**:
- Sliding window buffers
- Cooldown: 5분 (중복 알림 방지)
- RabbitMQ alerts queue publish

#### 2.2.5 API Server

**책임**: REST API, WebSocket, 알림 전송

**Endpoints**:
```
GET  /api/v1/stats/realtime           # 실시간 통계
GET  /api/v1/stats/historical         # 히스토리 통계
GET  /api/v1/top/talkers              # Top N 송신자
GET  /api/v1/top/listeners            # Top N 수신자
GET  /api/v1/top/countries            # Top N 국가
POST /api/v1/query                    # 커스텀 쿼리
GET  /api/v1/alerts                   # 알림 목록
GET  /api/v1/ws                       # WebSocket
GET  /metrics                         # Prometheus
```

**성능 요구사항**:
- Throughput: 1,000 requests/sec
- Latency: < 100ms (p95)
- WebSocket: 실시간 스트림

---

## 3. Data Model

### 3.1 RabbitMQ Queues

#### Raw Queue (netflow.raw)
```yaml
durable: true
ttl: 3600000 (1시간)
max_length: 1000000
overflow: drop-head
dead_letter_exchange: netflow.dlx
```

#### Processed Queue (netflow.processed)
```yaml
durable: true
ttl: 1800000 (30분)
max_length: 500000
```

#### Alerts Queue (netflow.alerts)
```yaml
durable: true
ttl: 86400000 (24시간)
```

### 3.2 ClickHouse Schema

**Database Design**: 4개 주요 테이블 (참고: `tms시스템.png`)

| 테이블 | 설명 | 비고 |
|--------|------|------|
| **Flow_Raw** | 원시 흐름/샘플링 데이터 저장 | NetFlow: 모든 흐름 기록, sFlow: 샘플링 비율 포함 저장 |
| **Flow_Aggregated** | 집계 데이터 저장 | 분석 시 주요 활용되는 집계 테이블, OLAP 최적화 |
| **Flow_Metadata** | 보조 정보 저장 | 도메인 특성 분석 및 보안 이벤트 탐지에 활용 |
| **Alert_log** | 이상 탐지 결과 기록 | 실시간 탐지 결과 로그, 운영 계획 및 보안 아웃풋 상관관계 분석 |

#### flows_raw Table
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
TTL timestamp + INTERVAL 7 DAY;
```

#### flows_aggregated_1m Table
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

#### ip_metadata Table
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

---

## 4. Technology Stack

### 4.1 Core Technologies

| Category | Technology | Version | Rationale |
|----------|-----------|---------|-----------|
| Language | Go | 1.22+ | 고성능, 동시성, 네트워크 최적화 |
| Message Queue | RabbitMQ | 3.12+ | 이벤트 기반, 백프레셔 처리 |
| Database | ClickHouse | 23.x+ | 시계열 최적화, 집계 성능 |
| Monitoring | Prometheus | 2.x+ | 표준 메트릭 |
| Visualization | Grafana | 10.x+ | 대시보드 |
| Orchestration | Kubernetes | 1.28+ | 프로덕션 배포 |

### 4.2 Go Libraries

```go
// Flow parsing
github.com/cloudflare/goflow/v3           // NetFlow/IPFIX/sFlow decoder
github.com/google/gopacket                // 패킷 파싱

// RabbitMQ
github.com/rabbitmq/amqp091-go           // AMQP 클라이언트

// Database
github.com/ClickHouse/clickhouse-go/v2   // ClickHouse 드라이버

// Cache
github.com/hashicorp/golang-lru/v2       // LRU 캐시

// GeoIP
github.com/oschwald/geoip2-golang        // MaxMind GeoIP2

// Web Framework
github.com/gin-gonic/gin                 // HTTP 프레임워크
github.com/gorilla/websocket             // WebSocket

// Metrics
github.com/prometheus/client_golang      // Prometheus

// Config
github.com/spf13/viper                   // 설정 관리

// Logging
go.uber.org/zap                          // 구조화 로깅

// Testing
github.com/stretchr/testify              // 테스트 유틸
```

---

## 5. Performance Requirements

### 5.1 Throughput

| Component | Target | Unit |
|-----------|--------|------|
| Receiver | 500,000 | packets/sec |
| Processor (단일) | 300,000 | flows/sec |
| Processor (10개) | 3,000,000 | flows/sec |
| DB Exporter | 500,000 | flows/sec |
| Analyzer | 500,000 | flows/sec |
| API Server | 1,000 | requests/sec |

### 5.2 Latency

| Path | Target | Percentile |
|------|--------|-----------|
| UDP → RabbitMQ | < 1ms | - |
| RabbitMQ → Process | < 10ms | p95 |
| Process → ClickHouse | < 100ms | p95 |
| ClickHouse Query | < 100ms | p95 |
| End-to-End | < 1s | p99 |
| Detection → Alert | < 5s | - |

### 5.3 Resource Usage (Per Instance)

#### Receiver
- CPU: 2 cores
- Memory: 1GB
- Network: 1Gbps
- Disk: 10GB (logs)

#### Processor
- CPU: 4 cores
- Memory: 2GB
- Network: 500Mbps
- Disk: 10GB (logs)

#### DB Exporter
- CPU: 4 cores
- Memory: 4GB
- Network: 1Gbps
- Disk: 10GB (logs)

#### Analyzer
- CPU: 2 cores
- Memory: 2GB
- Network: 500Mbps
- Disk: 10GB (logs)

#### API Server
- CPU: 2 cores
- Memory: 1GB
- Network: 500Mbps
- Disk: 10GB (logs)

---

## 6. Scalability Strategy

### 6.1 Component Scaling

| Component | Replicas | Strategy | Trigger |
|-----------|----------|----------|---------|
| Receiver | 1-3 | Manual | UDP packet drop > 0.5% |
| Processor | 3-10 | HPA | CPU > 70% |
| DB Exporter | 1-2 | Manual | Queue backlog > 100k |
| Analyzer | 1-3 | Manual | Detection latency > 10s |
| API Server | 2-5 | HPA | CPU > 60% or RPS > 500 |

### 6.2 Data Scaling

- **Partitioning**: ClickHouse 일별 파티션
- **TTL**: Raw data 7일, Aggregated 90일
- **Compression**: ZSTD level 3
- **Replication**: 3 replicas (optional)

---

## 7. Security Requirements

### 7.1 Authentication & Authorization

#### API Authentication
- Method: API Key (Header: `X-API-Key`)
- Storage: Environment variable or config file
- Rate Limiting: 100 requests/sec per key

#### RabbitMQ Authentication
- Per-daemon dedicated accounts
- Least privilege principle
- TLS 1.3 (optional)

#### ClickHouse Authentication
- Writer account: INSERT only
- Reader account: SELECT only
- TLS 1.3 (optional)

### 7.2 Data Security

#### Privacy (GDPR)
- IP masking option
- Last octet masking (192.168.1.100 → 192.168.1.0)
- Configurable retention period

#### Logging
- Structured JSON logs
- No sensitive data (API keys, passwords)
- Access logs for all API requests

---

## 8. Monitoring & Observability

### 8.1 Prometheus Metrics

#### Receiver Metrics
```
netflow_packets_received_total{protocol}
netflow_packets_dropped_total{protocol}
netflow_rabbitmq_publish_total
netflow_publish_duration_seconds
```

#### Processor Metrics
```
netflow_flows_processed_total{protocol}
netflow_flows_deduplicated_total
netflow_decode_duration_seconds{protocol}
netflow_dedup_cache_size
```

#### Exporter Metrics
```
netflow_db_inserts_total
netflow_db_errors_total
netflow_enrichment_cache_hits_total
netflow_db_insert_duration_seconds
```

#### Analyzer Metrics
```
netflow_alerts_generated_total{type}
netflow_alerts_sent_total{type}
netflow_detection_duration_seconds{type}
```

#### API Metrics
```
netflow_http_requests_total{method,path}
netflow_http_request_duration_seconds{method,path}
netflow_websocket_connections
```

### 8.2 Grafana Dashboards

- System Overview
- Flow Statistics
- Alert Dashboard
- Performance Dashboard
- RabbitMQ Dashboard
- ClickHouse Dashboard

### 8.3 Logging

```json
{
  "timestamp": "2026-05-21T10:00:00Z",
  "level": "INFO",
  "component": "processor",
  "message": "Flow processed successfully",
  "flow_id": "abc123",
  "protocol": "netflow-v5",
  "latency_ms": 5.2
}
```

---

## 9. Deployment Architecture

### 9.1 Development (Docker Compose)

```yaml
services:
  rabbitmq:
    image: rabbitmq:3.12-management
    replicas: 1
  
  clickhouse:
    image: clickhouse/clickhouse-server:23.8
    replicas: 1
  
  receiver:
    image: netflow-receiver:latest
    replicas: 1
    ports: [2055, 2056, 6343]
  
  processor:
    image: netflow-processor:latest
    replicas: 3
  
  exporter:
    image: netflow-exporter:latest
    replicas: 1
  
  analyzer:
    image: netflow-analyzer:latest
    replicas: 1
  
  api:
    image: netflow-api:latest
    replicas: 1
    ports: [8080]
```

### 9.2 Production (Kubernetes)

#### Deployment Strategy
- **StatefulSet**: RabbitMQ, ClickHouse
- **Deployment**: All daemons (stateless)
- **Service**: ClusterIP for internal, LoadBalancer for API
- **Ingress**: HTTPS for API

#### High Availability
- PodDisruptionBudget: min 2 replicas
- AntiAffinity: spread across nodes
- ReadinessProbe: health check
- LivenessProbe: auto-restart

---

## 10. Testing Strategy

### 10.1 Unit Tests
- Coverage: > 80%
- All decoders (v5/v9/IPFIX/sFlow)
- Normalizers, validators
- Detection algorithms

### 10.2 Integration Tests
- End-to-end flow processing
- Multi-protocol simultaneous
- Database insert/query
- API endpoints

### 10.3 Performance Tests
- 100k flows/sec
- 500k flows/sec
- 1M flows/sec
- Memory profiling
- CPU profiling

### 10.4 Failure Tests
- RabbitMQ down
- ClickHouse down
- Network latency
- Memory pressure

---

## 11. Operational Requirements

### 11.1 Monitoring
- Prometheus + Grafana
- 모든 컴포넌트 메트릭 노출
- 알림 규칙 설정

### 11.2 Logging
- Structured JSON logs
- Log level: INFO (prod), DEBUG (dev)
- Log aggregation: ELK/Loki

### 11.3 Backup
- ClickHouse: 일일 스냅샷 → S3
- RabbitMQ: 설정 파일 백업
- Config: Git 버전 관리

### 11.4 Documentation
- API documentation (OpenAPI 3.0)
- Deployment guide
- Troubleshooting guide
- Runbook

---

## 12. Success Criteria

### 12.1 Functional
- [ ] All protocols supported (v5/v9/IPFIX/sFlow)
- [ ] Real-time detection working
- [ ] API endpoints functional
- [ ] Dashboard operational

### 12.2 Performance
- [ ] 500k flows/sec throughput
- [ ] < 1s end-to-end latency (p99)
- [ ] < 100ms API response (p95)
- [ ] < 0.1% packet drop rate

### 12.3 Reliability
- [ ] 99.9% uptime
- [ ] 0% data loss
- [ ] Auto-recovery < 2min

### 12.4 Quality
- [ ] > 80% test coverage
- [ ] < 5% false positive rate
- [ ] All documentation complete

---

## 13. Risk Assessment

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| UDP packet drop | High | Medium | 버퍼 증가, 수평 확장 |
| RabbitMQ failure | High | Low | 클러스터 모드, 모니터링 |
| ClickHouse perf | Medium | Medium | 파티셔닝, TTL |
| GeoIP stale | Low | High | 자동 업데이트 |
| False positives | Medium | Medium | 임계값 튜닝 |

---

## 14. Constraints & Limitations

### 14.1 Technical Constraints
- Protocol support: v5/v9/IPFIX/sFlow only
- Sampling: sFlow는 정확한 바이트 수 계산 불가
- Application: 포트 기반 분류만 (DPI 없음)
- UDP: 패킷 유실 가능성

### 14.2 Operational Constraints
- GeoIP license: MaxMind 필요
- Storage: 일일 1TB 처리 가능 스토리지
- Network: Exporter와 Collector 간 연결 필요

### 14.3 Compliance
- GDPR: IP 마스킹 옵션
- Retention: 90일 보관 후 삭제

---

## 14. Performance Optimization Strategies

이 섹션은 `tms시스템2.png`에서 정의된 성능 최적화 전략을 상세히 기술합니다.

### 14.1 Data Collection Phase Optimization

#### 14.1.1 Sampling Rate Configuration
- **sFlow 샘플링 비율 조정**: 기본 1/1000 비율로 트래픽 샘플링
- **목적**: 고속 네트워크(1Gbps+)에서 Collector 부하 감소
- **Trade-off**: 정확도 vs 처리량 균형 유지
- **보정**: Pre-Processor에서 샘플링 비율 곱셈으로 실제 트래픽 추정

#### 14.1.2 Collector Distribution Strategy
- **여러 Collector 분산 배치**: 지리적/논리적 분산
- **목적**: 단일 Collector 병목 방지, UDP 패킷 드롭 최소화
- **구현**: 
  - 라우터별 Collector 할당
  - L4 Load Balancer (ECMP) 활용
  - 데이터센터별 독립 Collector

#### 14.1.3 UDP Packet Processing Optimization
- **NetFlow/sFlow UDP 기반 프로토콜**: 패킷 손실 허용성이 있으나 최소화 필요
- **최적화 기법**:
  - **큰 수신 버퍼**: 25MB per port (`SO_RCVBUF`)
  - **비블로킹 I/O**: Goroutine per port
  - **빠른 검증**: 최소한의 Validation 수행 (Collector 단계)
  - **즉시 큐잉**: RabbitMQ로 즉시 전송 (메모리 버퍼링 최소화)

#### 14.1.4 Batch vs Streaming Processing
- **Batch 처리**: 대량 적재 시 CPU, I/O 점유 감소
  - Database Exporter: 5000개 단위 bulk insert
  - 5초 timeout으로 지연 최소화
- **Streaming 처리**: 실시간 탐지 시 지연 시간 단축 필수
  - Analyzer: 실시간 스트림 처리 (<5s latency)
  - 1개씩 처리하되 경량 알고리즘 사용

### 14.2 Database Storage Optimization

#### 14.2.1 Partitioning Strategy
- **timestamp 기준 파티셔닝**: 테이블 분할로 쿼리 성능 향상
- **구현**:
  - `flows_raw`: 일별 파티션 (`toYYYYMMDD(timestamp)`)
  - `flows_aggregated_*`: 월별 파티션 (`toYYYYMM(timestamp)`)
- **효과**:
  - 오래된 파티션 DROP으로 빠른 TTL 삭제
  - 날짜 범위 쿼리 시 partition pruning
  - 백업/복구 단위 최적화

#### 14.2.2 Index Design
- **복합 인덱스**: `(timestamp, src_ip, dst_ip)`
- **추가 인덱스**: IP, Port, Protocol 등 자주 조회되는 컬럼
- **Bloom Filter Index**: 고 Cardinality 컬럼 (IP 주소)
- **효과**: WHERE 절 필터링 속도 향상

#### 14.2.3 Compression and Archiving
- **오래된 Raw 데이터 압축**: ClickHouse 자동 압축 (ZSTD, 30:1 비율)
- **압축 전략**:
  - 최근 3일: 압축 없음 (빠른 쓰기)
  - 3-7일: 자동 압축
  - 7일+: TTL 삭제
- **아카이빙** (optional):
  - 집계 데이터는 90일 보관
  - S3/Object Storage로 장기 아카이빙 가능

### 14.3 Analysis Phase Optimization

#### 14.3.1 Query Optimization
- **집계 쿼리 최적화**: 
  - Raw 테이블 대신 집계 테이블 우선 사용
  - `flows_aggregated_1m` → 실시간 대시보드
  - `flows_aggregated_1h` → 트렌드 분석
- **인덱스 활용**: 
  - ORDER BY 절에 맞춰 쿼리 작성
  - PREWHERE 절 자동 적용
- **Materialized View** (Phase 3+):
  - 자주 사용되는 집계 쿼리 사전 계산
  - Top N Talkers, 국가별 트래픽 등

#### 14.3.2 ETL Scheduling
- **Raw → Aggregated 변환**: 비동기 ETL 파이프라인
- **스케줄**:
  - 1분 집계: 실시간 (Database Exporter 내장)
  - 5분/1시간 집계: 백그라운드 (1분마다 실행)
- **구현**: 
  - ClickHouse Materialized View (자동)
  - 또는 별도 ETL 데몬 (Phase 3+)

#### 14.3.3 Alert Priority Management
- **Severity 기반 우선순위**:
  - Critical: 즉시 알림 (Slack, PagerDuty)
  - High: 5분 이내 알림
  - Medium: 30분 배치 알림
  - Low: 일일 리포트
- **Cooldown 관리**: 5분간 동일 타겟 중복 알림 방지
- **De-duplication**: Alert ID 기반 중복 제거

#### 14.3.4 Asynchronous Alert Processing
- **비동기 알람 처리**: RabbitMQ alerts queue 활용
- **구현**:
  - Analyzer → alerts queue (publish)
  - API Server → alerts queue (consume)
  - Webhook/Slack 호출 (비동기)
- **효과**: 
  - Analyzer 블로킹 방지
  - 외부 API 장애가 분석 파이프라인에 영향 없음
  - 재시도 로직 구현 용이

### 14.4 Resource Management

#### 14.4.1 CPU Optimization
- **쿼리 최적화**: 집계 인덱스 활용, 불필요한 전체 테이블 스캔 방지
- **병렬 처리**: Worker pool 패턴 (Processor 10 goroutines)
- **CPU 바운드 작업**: 
  - 프로토콜 디코딩
  - 암호화 (TLS, optional)
  - 압축/압축 해제

#### 14.4.2 Memory Optimization
- **LRU 캐시 크기 제한**:
  - Deduplication: 100k 엔트리 (~10MB)
  - GeoIP: 100k 엔트리 (~50MB)
- **배치 버퍼 제한**: 5000개 × 500 bytes = 2.5MB
- **메모리 프로파일링**: pprof로 메모리 누수 감지

#### 14.4.3 Network Optimization
- **대역폭 관리**:
  - Exporter → Collector: 샘플링으로 트래픽 감소
  - Collector → RabbitMQ: 압축 전송 (optional)
  - API → Client: JSON 압축 (gzip)

### 14.5 Performance Monitoring

#### 14.5.1 Key Performance Indicators (KPI)
- **Throughput**: flows/sec, packets/sec, bytes/sec
- **Latency**: p50, p95, p99 레이턴시
- **Resource Usage**: CPU, Memory, Disk I/O, Network
- **Error Rate**: 패킷 드롭률, 디코딩 에러율

#### 14.5.2 Prometheus Metrics
- 각 컴포넌트별 메트릭 노출 (`:909x/metrics`)
- Grafana 대시보드로 실시간 모니터링
- Alert Rules:
  - UDP packet drop > 0.5%
  - RabbitMQ queue depth > 100k
  - ClickHouse query latency > 500ms
  - CPU usage > 80%

---

## 15. Future Considerations

### Phase 7+ (Not in Current Scope)

- [ ] DPI (Deep Packet Inspection)
- [ ] Machine Learning anomaly detection
- [ ] Multi-tenant support
- [ ] Geo-distributed deployment
- [ ] Kafka integration
- [ ] Redis cluster for distributed cache

---

## Appendix A: Glossary

| Term | Definition |
|------|------------|
| Flow | 5-tuple (src IP, dst IP, src port, dst port, protocol) 네트워크 세션 |
| Exporter | NetFlow/sFlow를 전송하는 네트워크 장비 |
| Collector | Flow 데이터를 수집하는 시스템 (본 프로젝트) |
| Sampling | 패킷 일부만 샘플링하여 전송 (sFlow) |
| TTL | Time To Live, 데이터 보관 기간 |
| DLQ | Dead Letter Queue, 처리 실패 메시지 보관 |

---

## Appendix B: References

### RFCs
- RFC 3954: NetFlow v5
- RFC 3954: NetFlow v9
- RFC 7011: IPFIX
- RFC 3176: sFlow v5

### Libraries
- CloudFlare GoFlow: https://github.com/cloudflare/goflow
- RabbitMQ Go Client: https://github.com/rabbitmq/amqp091-go
- ClickHouse Go Driver: https://github.com/ClickHouse/clickhouse-go

---

**Document History**:
- 2026-05-21: v1.0 Initial specification based on PRD/TRD/plan.md
- 2026-05-21: v1.1 Updated based on architecture diagrams (tms시스템.png, tms시스템2.png)
  - Added detailed component architecture diagram
  - Added performance optimization strategies (data collection, database, analysis phases)
  - Updated database schema to align with 4-table design
  - Added resource management and monitoring strategies

**Approval**:

| Role | Name | Approved | Date |
|------|------|----------|------|
| Product Owner | | [ ] | |
| Tech Lead | | [ ] | |
| DevOps Lead | | [ ] | |
| Security Lead | | [ ] | |
