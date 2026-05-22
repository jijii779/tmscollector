# TRD (Technical Requirements Document)
# TMS (Traffic Monitoring System) Collector

**문서 버전**: 1.0  
**작성일**: 2026-05-21  
**상태**: Draft  
**담당자**: TMS Tech Team

---

## 1. 기술 스택

### 1.1 핵심 기술

| 카테고리 | 기술 | 버전 | 선택 이유 |
|---------|------|------|----------|
| 언어 | Go | 1.22+ | 고성능, 동시성, 네트워크 프로그래밍 최적화 |
| Message Queue | RabbitMQ | 3.12+ | 이벤트 기반 아키텍처, 백프레셔 처리 |
| Database | ClickHouse | 23.x+ | 시계열 데이터 최적화, 집계 쿼리 성능 |
| 모니터링 | Prometheus | 2.x+ | 시계열 메트릭, 표준 |
| 시각화 | Grafana | 10.x+ | 대시보드, Prometheus 연동 |
| 컨테이너 | Docker | 24.x+ | 개발 환경 |
| 오케스트레이션 | Kubernetes | 1.28+ | 프로덕션 배포 |

### 1.2 Go 라이브러리

```go
// Flow 파싱
github.com/cloudflare/goflow/v3           // NetFlow/IPFIX/sFlow decoder
github.com/google/gopacket                // 패킷 파싱 유틸

// RabbitMQ
github.com/rabbitmq/amqp091-go           // AMQP 0.9.1 클라이언트

// Database
github.com/ClickHouse/clickhouse-go/v2   // ClickHouse 드라이버

// 캐시
github.com/hashicorp/golang-lru/v2       // LRU 캐시

// GeoIP
github.com/oschwald/geoip2-golang        // MaxMind GeoIP2
github.com/oschwald/maxminddb-golang     // MaxMind DB reader

// Web Framework
github.com/gin-gonic/gin                 // HTTP 프레임워크
github.com/gorilla/websocket             // WebSocket

// 메트릭
github.com/prometheus/client_golang      // Prometheus 클라이언트

// 설정
github.com/spf13/viper                   // 설정 관리
gopkg.in/yaml.v3                         // YAML 파서

// 로깅
go.uber.org/zap                          // 구조화 로깅

// 테스트
github.com/stretchr/testify              // 테스트 유틸
```

---

## 2. 시스템 아키텍처

### 2.1 컴포넌트 구조

```
┌────────────────────────────────────────────────────┐
│  Network Devices (Routers/Switches)               │
│  - NetFlow v5/v9 Exporter                         │
│  - IPFIX Exporter                                  │
│  - sFlow Agent                                     │
└─────────────────┬──────────────────────────────────┘
                  │ UDP (2055, 2056, 6343)
┌─────────────────▼──────────────────────────────────┐
│  1. Receiver Daemon (Go)                           │
│     - UDP Listeners (goroutine per port)           │
│     - Basic Validation                             │
│     - RabbitMQ Publisher                           │
└─────────────────┬──────────────────────────────────┘
                  │ RabbitMQ (netflow.raw)
┌─────────────────▼──────────────────────────────────┐
│  2. Processor Daemon (Go) [3-10 instances]         │
│     - Protocol Decoder                             │
│     - Normalization                                │
│     - Deduplication (LRU)                          │
│     - Sampling Correction                          │
└─────────────────┬──────────────────────────────────┘
                  │ RabbitMQ (netflow.processed)
        ┌─────────┼─────────┐
        │         │         │
┌───────▼──┐  ┌──▼──────┐  ┌▼──────────┐
│ 3. DB    │  │ 4. Ana  │  │ 5. API    │
│ Exporter │  │ lyzer   │  │ Server    │
└──────────┘  └─────────┘  └───────────┘
```

### 2.2 데이터 흐름

1. **수집**: Network Device → UDP → Receiver Daemon
2. **큐잉**: Receiver → RabbitMQ (raw queue)
3. **처리**: RabbitMQ → Processor Daemon → 정규화/검증
4. **재큐잉**: Processor → RabbitMQ (processed queue)
5. **분기**:
   - DB Exporter → ClickHouse 저장
   - Analyzer → 실시간 탐지 → RabbitMQ (alerts queue)
6. **조회**: API Server ← ClickHouse 쿼리
7. **알림**: API Server ← RabbitMQ (alerts queue) → Webhook/Slack

---

## 3. 데이터 모델

### 3.1 RabbitMQ 메시지

#### Raw Message (netflow.raw queue)

```go
type RawMessage struct {
    ReceivedAt  time.Time   `json:"received_at"`
    ExporterIP  string      `json:"exporter_ip"`
    Protocol    string      `json:"protocol"`     // "netflow-v5", "netflow-v9", "sflow"
    RawData     []byte      `json:"raw_data"`     // 원본 UDP 패킷
}

// 크기: ~1-2KB per message
// TTL: 1시간
// 최대 큐 길이: 100만 메시지
```

#### Processed Message (netflow.processed queue)

```go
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
    ActualBytes   uint64      `json:"actual_bytes"`
    ActualPackets uint64      `json:"actual_packets"`
    InterfaceIn   uint32      `json:"interface_in"`
    InterfaceOut  uint32      `json:"interface_out"`
    SessionID     string      `json:"session_id"`
}

// 크기: ~500 bytes per message
// TTL: 30분
// 최대 큐 길이: 50만 메시지
```

#### Alert Message (netflow.alerts queue)

```go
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

// TTL: 24시간
```

### 3.2 ClickHouse 스키마

스키마는 별도 [database-design.md](database-design.md) 참조

---

## 4. 성능 요구사항

### 4.1 처리량

| 컴포넌트 | 목표 처리량 | 단위 |
|---------|------------|------|
| Receiver | 500,000 | packets/sec |
| Processor (단일) | 300,000 | flows/sec |
| Processor (10개) | 3,000,000 | flows/sec |
| DB Exporter | 500,000 | flows/sec |
| Analyzer | 500,000 | flows/sec |
| API Server | 1,000 | requests/sec |

### 4.2 레이턴시

| 경로 | 목표 레이턴시 | 측정 지점 |
|------|--------------|----------|
| UDP → RabbitMQ | < 1ms | Receiver 내부 |
| RabbitMQ → Process | < 10ms (p95) | Processor 내부 |
| Process → ClickHouse | < 100ms (p95) | Bulk insert |
| ClickHouse Query | < 100ms (p95) | API 응답 |
| End-to-End | < 1초 (p99) | UDP → DB |
| 실시간 탐지 | < 5초 | 탐지 → 알림 |

### 4.3 리소스 사용

#### Receiver Daemon

- **CPU**: 2 cores
- **Memory**: 1GB
- **Network**: 1Gbps
- **Disk**: 10GB (로그)

#### Processor Daemon (per instance)

- **CPU**: 4 cores
- **Memory**: 2GB (LRU 캐시 100MB, 세션 관리 500MB)
- **Network**: 500Mbps
- **Disk**: 10GB (로그)

#### DB Exporter Daemon

- **CPU**: 4 cores
- **Memory**: 4GB (집계 버퍼 2GB)
- **Network**: 1Gbps
- **Disk**: 10GB (로그)

#### Analyzer Daemon

- **CPU**: 2 cores
- **Memory**: 2GB (윈도우 버퍼 1GB)
- **Network**: 500Mbps
- **Disk**: 10GB (로그)

#### API Server

- **CPU**: 2 cores
- **Memory**: 1GB
- **Network**: 500Mbps
- **Disk**: 10GB (로그)

#### RabbitMQ

- **CPU**: 4 cores
- **Memory**: 8GB
- **Network**: 10Gbps
- **Disk**: 100GB (메시지 persistence)

#### ClickHouse

- **CPU**: 8 cores
- **Memory**: 16GB
- **Network**: 10Gbps
- **Disk**: 2TB (SSD 권장)

---

## 5. 네트워크 요구사항

### 5.1 포트 매핑

| 컴포넌트 | 포트 | 프로토콜 | 용도 |
|---------|------|---------|------|
| Receiver | 2055 | UDP | NetFlow v5 |
| Receiver | 2056 | UDP | NetFlow v9/IPFIX |
| Receiver | 6343 | UDP | sFlow |
| Receiver | 9091 | TCP | Prometheus metrics |
| Processor | 9092 | TCP | Prometheus metrics |
| Exporter | 9093 | TCP | Prometheus metrics |
| Analyzer | 9094 | TCP | Prometheus metrics |
| API Server | 8080 | TCP | REST API |
| API Server | 9095 | TCP | Prometheus metrics |
| RabbitMQ | 5672 | TCP | AMQP |
| RabbitMQ | 15672 | TCP | Management UI |
| ClickHouse | 9000 | TCP | Native protocol |
| ClickHouse | 8123 | TCP | HTTP interface |
| Grafana | 3000 | TCP | Web UI |
| Prometheus | 9090 | TCP | Web UI |

### 5.2 방화벽 규칙

```yaml
# Exporter → Receiver
source: trusted_network_devices
destination: receiver
ports: 2055/udp, 2056/udp, 6343/udp
action: allow

# Receiver → RabbitMQ
source: receiver
destination: rabbitmq
ports: 5672/tcp
action: allow

# Processor → RabbitMQ
source: processor
destination: rabbitmq
ports: 5672/tcp
action: allow

# Exporter → ClickHouse
source: exporter
destination: clickhouse
ports: 9000/tcp
action: allow

# API → ClickHouse
source: api
destination: clickhouse
ports: 9000/tcp
action: allow

# Client → API
source: any (with authentication)
destination: api
ports: 8080/tcp
action: allow

# Prometheus → All
source: prometheus
destination: all_daemons
ports: 909x/tcp
action: allow
```

---

## 6. 보안 요구사항

### 6.1 인증 및 인가

#### API 인증

- **방식**: API Key (Header: `X-API-Key`)
- **저장**: 환경 변수 또는 설정 파일
- **검증**: Middleware에서 처리
- **Rate Limiting**: 초당 100 요청 (per API key)

```go
// Middleware 예시
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("X-API-Key")
        if !validateAPIKey(apiKey) {
            c.JSON(401, gin.H{"error": "Unauthorized"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

#### RabbitMQ 인증

- **사용자**: 데몬별 전용 계정
- **권한**: 최소 권한 원칙
  - Receiver: `netflow.raw` 큐에만 Publish
  - Processor: `netflow.raw` 큐에서 Consume, `netflow.processed` 큐에 Publish
  - Exporter: `netflow.processed` 큐에서 Consume
  - Analyzer: `netflow.processed` 큐에서 Consume, `netflow.alerts` 큐에 Publish

#### ClickHouse 인증

- **사용자**: `netflow_writer` (Exporter), `netflow_reader` (API)
- **권한**:
  - Writer: INSERT only
  - Reader: SELECT only

### 6.2 데이터 보안

#### 전송 중 암호화 (선택사항)

- **RabbitMQ**: TLS 1.3
- **ClickHouse**: TLS 1.3
- **API**: HTTPS (Let's Encrypt)

#### 저장 데이터 암호화 (선택사항)

- **ClickHouse**: Disk encryption (LUKS)

#### IP 주소 마스킹 (GDPR)

```go
// 설정 옵션
mask_private_ip: true
mask_last_octet: true  // 192.168.1.100 → 192.168.1.0

// 구현
func maskIP(ip net.IP, config MaskConfig) net.IP {
    if config.MaskLastOctet {
        ip[3] = 0  // IPv4
    }
    return ip
}
```

### 6.3 로깅

- **로그 레벨**: INFO (프로덕션), DEBUG (개발)
- **포맷**: JSON (구조화)
- **로그 저장**: stdout → 컨테이너 로그 → ELK/Loki
- **민감 정보**: API Key, Password 등은 로그에서 제외

---

## 7. 배포 아키텍처

### 7.1 개발 환경 (Docker Compose)

```yaml
# docker-compose.yml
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
```

### 7.2 프로덕션 환경 (Kubernetes)

#### Deployment 전략

- **StatefulSet**: RabbitMQ, ClickHouse (상태 유지)
- **Deployment**: Receiver, Processor, Exporter, Analyzer, API (무상태)

#### 스케일링 전략

- **HPA (Horizontal Pod Autoscaler)**:
  - Processor: CPU > 70% 시 스케일 아웃
  - API: CPU > 60% or Request rate > 500/sec
- **VPA (Vertical Pod Autoscaler)**: 메모리 자동 조정 (선택)

#### 고가용성

- **PodDisruptionBudget**: 최소 2 replicas 유지
- **AntiAffinity**: 같은 노드에 같은 Pod 배치 방지
- **ReadinessProbe**: 트래픽 전 health check
- **LivenessProbe**: 장애 Pod 자동 재시작

```yaml
# processor-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: netflow-processor
spec:
  replicas: 5
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    spec:
      containers:
      - name: processor
        image: netflow-processor:v1.0.0
        resources:
          requests:
            cpu: 2000m
            memory: 2Gi
          limits:
            cpu: 4000m
            memory: 4Gi
        livenessProbe:
          httpGet:
            path: /health
            port: 9092
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 9092
          initialDelaySeconds: 10
          periodSeconds: 5
```

---

## 8. 모니터링 및 관찰성

### 8.1 Prometheus 메트릭

#### Receiver 메트릭

```
# Counters
netflow_packets_received_total{protocol="netflow-v5"}
netflow_packets_dropped_total{protocol="netflow-v5"}
netflow_packets_invalid_total{protocol="netflow-v5"}
netflow_rabbitmq_publish_total
netflow_rabbitmq_publish_errors_total

# Histograms
netflow_packet_size_bytes{protocol="netflow-v5"}
netflow_publish_duration_seconds
```

#### Processor 메트릭

```
# Counters
netflow_flows_processed_total{protocol="netflow-v5"}
netflow_flows_deduplicated_total
netflow_flows_invalid_total
netflow_decode_errors_total{protocol="netflow-v5"}

# Histograms
netflow_decode_duration_seconds{protocol="netflow-v5"}
netflow_processing_duration_seconds

# Gauges
netflow_dedup_cache_size
netflow_session_count
```

#### Exporter 메트릭

```
# Counters
netflow_db_inserts_total
netflow_db_errors_total
netflow_enrichment_cache_hits_total
netflow_enrichment_cache_misses_total

# Histograms
netflow_db_insert_duration_seconds
netflow_enrichment_duration_seconds

# Gauges
netflow_db_buffer_size
```

#### Analyzer 메트릭

```
# Counters
netflow_alerts_generated_total{type="ddos"}
netflow_alerts_sent_total{type="ddos"}
netflow_alerts_failed_total{type="ddos"}

# Histograms
netflow_detection_duration_seconds{type="ddos"}
```

#### API 메트릭

```
# Counters
netflow_http_requests_total{method="GET",path="/api/v1/stats/realtime"}
netflow_http_errors_total{method="GET",path="/api/v1/stats/realtime",code="500"}

# Histograms
netflow_http_request_duration_seconds{method="GET",path="/api/v1/stats/realtime"}

# Gauges
netflow_websocket_connections
```

### 8.2 Grafana 대시보드

- **System Overview**: 전체 시스템 상태
- **Flow Statistics**: 트래픽 통계
- **Alert Dashboard**: 알림 히스토리
- **Performance Dashboard**: 성능 메트릭
- **RabbitMQ Dashboard**: 큐 상태
- **ClickHouse Dashboard**: DB 상태

### 8.3 로그 수집

- **구조화 로그**: JSON 형식
- **로그 레벨**: DEBUG, INFO, WARN, ERROR
- **로그 필드**:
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
- **로그 저장**: ELK Stack 또는 Loki

---

## 9. 장애 복구

### 9.1 데이터 유실 방지

- **RabbitMQ Persistence**: 메시지 디스크 저장
- **Publisher Confirms**: 전송 성공 확인
- **Manual ACK**: 처리 완료 후 ACK
- **DLQ (Dead Letter Queue)**: 처리 실패 메시지 보관

### 9.2 장애 시나리오 및 대응

| 장애 | 영향 | 복구 방법 | RTO |
|------|------|----------|-----|
| Receiver 다운 | 수신 중단 | Kubernetes 자동 재시작 | < 30초 |
| Processor 다운 | 처리 중단 | 자동 재시작, 다른 인스턴스 처리 | < 1분 |
| RabbitMQ 다운 | 전체 파이프라인 중단 | 클러스터 Failover | < 2분 |
| ClickHouse 다운 | 조회 불가, 저장 실패 | 복제본 Failover | < 2분 |
| API 다운 | 조회 불가 | 자동 재시작, LB 전환 | < 30초 |

### 9.3 백업 전략

- **ClickHouse 백업**: 일일 스냅샷 → S3
- **RabbitMQ 백업**: 설정 파일 백업
- **설정 파일**: Git 버전 관리

---

## 10. 테스트 요구사항

### 10.0 필수 개발 원칙 (NON-NEGOTIABLE)

모든 개발 작업은 다음 4가지 핵심 요구사항을 **반드시** 충족해야 합니다:

#### I. Code Quality (NON-NEGOTIABLE)
- Code review mandatory (minimum 1 approver)
- `golangci-lint` must pass
- Cyclomatic complexity < 15
- Test coverage ≥ 80%
- GoDoc on all exported symbols

#### II. Test-First Development (NON-NEGOTIABLE)
- TDD cycle: Test → Implement → Refactor
- Unit tests for all core logic
- Integration tests for E2E pipeline
- Performance tests for throughput/latency
- Failure tests for fault scenarios

#### III. UX Consistency (NON-NEGOTIABLE)
- RESTful API naming (plural nouns)
- Structured JSON logging (zap)
- YAML-based configuration
- Prometheus metric naming standard

#### IV. Performance Requirements (NON-NEGOTIABLE)
- Throughput: 50k/s (Phase 1) → 500k flows/sec (Phase 6)
- Latency: E2E <1s (p99), API <100ms (p95)
- Resource efficiency: 100k flows/sec per core
- Packet drop rate <0.1%

**Verification**: All PRs must include test results, lint output, and performance benchmarks.

### 10.1 단위 테스트

- **Coverage**: > 80%
- **도구**: `go test`, `testify`
- **대상**:
  - Decoder 함수
  - Normalizer 함수
  - Validator 함수
  - Detector 알고리즘

### 10.2 통합 테스트

- **도구**: Docker Compose + `go test`
- **시나리오**:
  - End-to-end flow 처리
  - RabbitMQ → Processor → ClickHouse
  - API 엔드포인트 테스트

### 10.3 성능 테스트

- **도구**: Custom Flow Generator (Go)
- **시나리오**:
  - 초당 10만 flow 부하
  - 초당 50만 flow 부하
  - 초당 100만 flow 부하
- **측정 지표**:
  - 처리 레이턴시 (p50, p95, p99)
  - 패킷 드롭률
  - CPU/Memory 사용률

### 10.4 장애 테스트

- **시나리오**:
  - RabbitMQ 강제 종료
  - ClickHouse 연결 끊김
  - 네트워크 지연 (tc 명령어)
  - 메모리 부족 (cgroup limits)
- **검증**:
  - 데이터 유실 0%
  - 자동 복구 시간 < 2분

---

## 11. CI/CD 파이프라인

### 11.1 빌드 파이프라인

```yaml
# .github/workflows/build.yml
name: Build
on: [push, pull_request]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.22'
      - run: make test
      - run: make build
      - run: make docker-build
      - run: docker push netflow-receiver:${{ github.sha }}
```

### 11.2 배포 파이프라인

```yaml
# .github/workflows/deploy.yml
name: Deploy
on:
  push:
    branches: [main]
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - run: kubectl apply -f k8s/
      - run: kubectl rollout status deployment/netflow-processor
```

---

## 12. 의존성 관리

### 12.1 Go Modules

```
go mod init github.com/yourorg/netflow
go mod tidy
go mod vendor  # 선택사항
```

### 12.2 버전 고정

- **Go**: 1.22+ (go.mod에 명시)
- **라이브러리**: semantic versioning (v1.2.3)
- **Docker 이미지**: 태그 고정 (rabbitmq:3.12.10, clickhouse:23.8.5)

---

## 13. 문서화 요구사항

### 13.1 코드 문서

- **GoDoc**: 모든 exported 함수/타입에 주석
- **README**: 각 패키지별 README.md

### 13.2 API 문서

- **OpenAPI 3.0**: API 명세서
- **Postman Collection**: API 테스트용

### 13.3 운영 문서

- [Deployment Guide](deployment.md)
- [Troubleshooting Guide](troubleshooting.md)
- [Runbook](runbook.md)

---

## 14. 승인

| 역할 | 이름 | 승인 여부 | 날짜 |
|------|------|----------|------|
| Tech Lead | | [ ] | |
| DevOps Lead | | [ ] | |
| Security Engineer | | [ ] | |
| QA Lead | | [ ] | |

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성
