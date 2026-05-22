# TASKS - TMS Collector Implementation

> OpenSearch 전환 실행본은 `TASKS-opensearch.md`를 사용한다. 본 문서는 ClickHouse + Prometheus 기준 원안이다.

**프로젝트**: TMS (Traffic Monitoring System) Collector  
**시작일**: 2026-05-21  
**목표 완료일**: 2026-08-13 (12주)

---

## 🔴 NON-NEGOTIABLE Requirements

모든 개발 작업은 다음 4가지 핵심 요구사항을 **반드시** 충족해야 합니다:

### I. Code Quality (NON-NEGOTIABLE)

- **코드 리뷰 필수**: 모든 PR은 최소 1명의 리뷰어 승인 필요
- **Linting**: `golangci-lint` 통과 필수
  - gofmt, govet, staticcheck, errcheck
  - cyclomatic complexity < 15
  - 함수 길이 < 50 lines
- **코드 커버리지**: 최소 80% (Phase 1: 60% → Phase 6: 80%)
- **문서화**:
  - 모든 exported 함수/타입에 GoDoc 주석
  - 복잡한 로직에 inline 주석
  - README, API 문서 최신 상태 유지

**검증 방법**:
```bash
make lint          # golangci-lint run
make test-coverage # go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### II. Test-First Development (NON-NEGOTIABLE)

- **TDD 원칙**: 테스트 먼저 작성 → 구현 → 리팩토링
- **테스트 종류**:
  - **Unit Tests**: 모든 core 로직 (decoder, normalizer, validator)
  - **Integration Tests**: End-to-end 파이프라인
  - **Performance Tests**: 처리량, 레이턴시 측정
  - **Failure Tests**: 장애 시나리오 (RabbitMQ down, ClickHouse disconnect)
- **테스트 구조**:
  - Given-When-Then 패턴
  - Table-driven tests (Go 관례)
  - Mock/Stub 사용 (testify/mock)

**검증 방법**:
```bash
make test           # go test -v ./...
make test-race      # go test -race ./...
make test-bench     # go test -bench=. ./...
```

### III. UX Consistency

- **API 일관성**:
  - RESTful 네이밍: 복수형 명사 (`/api/v1/flows`, `/api/v1/alerts`)
  - HTTP 상태 코드 표준 준수 (200, 201, 400, 404, 500)
  - 에러 응답 포맷 통일:
    ```json
    {
      "error": "error_code",
      "message": "Human-readable message",
      "details": {...}
    }
    ```
- **로그 일관성**:
  - 구조화된 JSON 로그 (zap)
  - 로그 레벨: DEBUG, INFO, WARN, ERROR
  - Context 정보 포함 (request_id, component, flow_id)
- **설정 일관성**:
  - YAML 기반 설정
  - 환경 변수 오버라이드 지원
  - 설정 예시 제공 (`configs/*.yaml.example`)
- **메트릭 일관성**:
  - Prometheus 메트릭 네이밍 규칙
  - `<namespace>_<subsystem>_<name>_<unit>`
  - 예: `netflow_flows_processed_total`, `netflow_decode_duration_seconds`

**검증 방법**:
- API 문서 리뷰 (OpenAPI 3.0 스펙)
- 로그 샘플 확인 (`jq` 파싱 가능 여부)
- Prometheus 메트릭 조회 (`/metrics` 엔드포인트)

### IV. Performance Requirements

- **처리량**:
  - Phase 1: 초당 5만 flow (MVP)
  - Phase 2: 초당 10만 flow (Multi-Protocol)
  - Phase 3: 초당 30만 flow (Aggregation)
  - Phase 6: 초당 50만 flow (Production-Ready)
- **레이턴시**:
  - UDP → RabbitMQ: < 1ms
  - RabbitMQ → Processing: < 10ms (p95)
  - Processing → ClickHouse: < 100ms (p95)
  - End-to-End: < 1초 (p99)
  - API 응답: < 100ms (p95)
- **리소스 효율성**:
  - CPU: 코어당 10만 flow/sec
  - Memory: LRU 캐시 크기 제한 (dedup 10만 엔트리, GeoIP 10만 엔트리)
  - Network: 패킷 드롭률 < 0.1%
- **확장성**:
  - Processor: 수평 확장 (3-10 인스턴스)
  - API: 수평 확장 (2-5 인스턴스)

**검증 방법**:
```bash
make benchmark     # 부하 테스트 (Flow Generator)
make profile       # CPU/Memory 프로파일링 (pprof)
make load-test     # k6 또는 vegeta로 API 부하 테스트
```

---

**중요**: 위 4가지 요구사항은 모든 Phase에 공통 적용되며, PR 승인 전 필수 체크 항목입니다.

---

## Phase 1: MVP (Week 1-2) - NetFlow v5 + RabbitMQ + Basic Storage

### Week 1: 프로젝트 초기화 및 기본 인프라

#### 📋 Setup & Infrastructure

- [ ] **TASK-001**: Go 프로젝트 초기화
  - [ ] `go mod init github.com/yourorg/netflow`
  - [ ] 디렉토리 구조 생성 (`cmd/`, `internal/`, `pkg/`, `configs/`)
  - [ ] `.gitignore` 설정 (vendor/, bin/, *.log)
  - [ ] `Makefile` 작성 (build, test, docker-build)
  - **담당**: DevOps  
  - **예상 시간**: 2h  
  - **의존성**: 없음

- [ ] **TASK-002**: Docker Compose 환경 구성
  - [ ] `docker-compose.yml` 작성
    - RabbitMQ (management UI 포함)
    - ClickHouse
    - Grafana (선택)
  - [ ] RabbitMQ 초기 설정 스크립트 (`scripts/rabbitmq-setup.sh`)
    - Exchange 생성 (`netflow.topic`)
    - Queue 생성 (`netflow.raw`, `netflow.processed`)
    - Binding 설정
  - **담당**: DevOps  
  - **예상 시간**: 3h  
  - **의존성**: TASK-001

- [ ] **TASK-003**: ClickHouse 스키마 생성
  - [ ] `migrations/clickhouse/001_create_flows_raw.sql`
  - [ ] `migrations/clickhouse/002_create_flows_aggregated.sql`
  - [ ] Migration 실행 스크립트
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-002

#### 🔧 Core Libraries

- [ ] **TASK-004**: RabbitMQ 공통 유틸리티 (`internal/mq`)
  - [ ] `connection.go`: Connection pool, 재연결 로직
  - [ ] `publisher.go`: Publisher wrapper (confirm mode)
  - [ ] `consumer.go`: Consumer wrapper (manual ACK)
  - [ ] `setup.go`: Exchange/Queue setup 헬퍼
  - **담당**: Backend  
  - **예상 시간**: 6h  
  - **의존성**: TASK-002

- [ ] **TASK-005**: 설정 관리 (`internal/config`)
  - [ ] `config.go`: 설정 구조체 정의
  - [ ] `loader.go`: YAML 로드 (viper)
  - [ ] 환경 변수 오버라이드 지원
  - [ ] 설정 파일 예시 (`configs/receiver.yaml`, `configs/processor.yaml`)
  - **담당**: Backend  
  - **예상 시간**: 3h  
  - **의존성**: TASK-001

- [ ] **TASK-006**: 로깅 및 메트릭 (`internal/metrics`)
  - [ ] `metrics.go`: Prometheus 메트릭 정의
    - `flows_received_total`, `flows_processed_total`, `decode_errors_total`
  - [ ] zap 로거 초기화
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-001

### Week 2: Receiver, Processor, Exporter 구현

#### 📡 Receiver Daemon

- [ ] **TASK-007**: UDP Listener 구현 (`internal/receiver`)
  - [ ] `listener.go`: UDP socket 생성, 버퍼 설정 (25MB)
  - [ ] Goroutine per port (2055, 2056, 6343)
  - [ ] Packet 수신 루프
  - **담당**: Backend  
  - **예상 시간**: 4h  
  - **의존성**: TASK-005

- [ ] **TASK-008**: Basic Validation 구현
  - [ ] `validator.go`: 최소 패킷 길이 검증
  - [ ] Magic number 체크 (NetFlow v5: 0x0005)
  - [ ] 패킷 드롭 카운터
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-007

- [ ] **TASK-009**: RabbitMQ Publisher 통합
  - [ ] `publisher.go`: RawMessage 생성 및 발행
  - [ ] Routing key 생성 (`raw.netflow-v5`)
  - [ ] Publisher confirms 처리
  - [ ] 에러 처리 및 재시도
  - **담당**: Backend  
  - **예상 시간**: 3h  
  - **의존성**: TASK-004, TASK-008

- [ ] **TASK-010**: Receiver Main 함수 (`cmd/receiver/main.go`)
  - [ ] 설정 로드
  - [ ] UDP Listeners 시작
  - [ ] Graceful shutdown (SIGINT/SIGTERM)
  - [ ] Metrics 엔드포인트 (:9091/metrics)
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-009

#### ⚙️ Processor Daemon

- [ ] **TASK-011**: NetFlow v5 Decoder (`internal/processor/decoder`)
  - [ ] `netflow_v5.go`: NetFlow v5 패킷 파싱
  - [ ] CloudFlare goflow 라이브러리 통합
  - [ ] Flow 구조체 변환
  - **담당**: Backend  
  - **예상 시간**: 5h  
  - **의존성**: TASK-004

- [ ] **TASK-012**: Normalizer 구현 (`internal/processor`)
  - [ ] `normalizer.go`: 공통 ProcessedMessage 포맷 변환
  - [ ] IP 주소 정규화 (IPv4 → IPv6)
  - [ ] 타임스탬프 정규화
  - **담당**: Backend  
  - **예상 시간**: 3h  
  - **의존성**: TASK-011

- [ ] **TASK-013**: Validator 구현
  - [ ] `validator.go`: IP 주소 유효성 (loopback/multicast 제외)
  - [ ] 타임스탬프 범위 체크 (미래 or 1시간 이상 과거 제외)
  - [ ] Bytes/Packets 논리 검증
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-012

- [ ] **TASK-014**: RabbitMQ Consumer + Publisher
  - [ ] `consumer.go`: raw 큐 소비 (prefetch: 1000)
  - [ ] Worker pool (10 goroutines)
  - [ ] `publisher.go`: processed 큐 발행
  - [ ] Manual ACK 처리
  - **담당**: Backend  
  - **예상 시간**: 4h  
  - **의존성**: TASK-004, TASK-013

- [ ] **TASK-015**: Processor Main 함수 (`cmd/processor/main.go`)
  - [ ] 설정 로드
  - [ ] RabbitMQ Consumer 시작
  - [ ] Graceful shutdown
  - [ ] Metrics 엔드포인트 (:9092/metrics)
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-014

#### 💾 DB Exporter Daemon

- [ ] **TASK-016**: ClickHouse Writer (`internal/exporter`)
  - [ ] `writer.go`: Bulk insert 로직 (5000개 또는 5초마다)
  - [ ] ClickHouse 드라이버 통합
  - [ ] 배치 버퍼 관리
  - **담당**: Backend  
  - **예상 시간**: 5h  
  - **의존성**: TASK-003

- [ ] **TASK-017**: RabbitMQ Consumer
  - [ ] `consumer.go`: processed 큐 소비 (prefetch: 5000)
  - [ ] 배치 단위 ACK
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-004, TASK-016

- [ ] **TASK-018**: Exporter Main 함수 (`cmd/exporter/main.go`)
  - [ ] 설정 로드
  - [ ] RabbitMQ Consumer 시작
  - [ ] ClickHouse 연결
  - [ ] Graceful shutdown
  - [ ] Metrics 엔드포인트 (:9093/metrics)
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-017

#### 🌐 Basic API

- [ ] **TASK-019**: API Server 기본 구조 (`internal/api`)
  - [ ] `server.go`: Gin 서버 초기화
  - [ ] ClickHouse 연결 풀
  - [ ] CORS, Rate Limiting 미들웨어
  - **담당**: Backend  
  - **예상 시간**: 3h  
  - **의존성**: TASK-003

- [ ] **TASK-020**: Realtime Stats 엔드포인트
  - [ ] `handlers/stats.go`
  - [ ] `GET /api/v1/stats/realtime`: 최근 1분 통계
  - [ ] ClickHouse 쿼리 (flows_raw 테이블)
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-019

- [ ] **TASK-021**: API Main 함수 (`cmd/api/main.go`)
  - [ ] 설정 로드
  - [ ] HTTP 서버 시작 (:8080)
  - [ ] Graceful shutdown
  - [ ] Metrics 엔드포인트 (:9095/metrics)
  - **담당**: Backend  
  - **예상 시간**: 2h  
  - **의존성**: TASK-020

#### 🧪 Testing & Documentation

- [ ] **TASK-022**: 단위 테스트 작성
  - [ ] Decoder 테스트 (NetFlow v5)
  - [ ] Normalizer 테스트
  - [ ] Validator 테스트
  - [ ] Coverage > 60%
  - **담당**: Backend  
  - **예상 시간**: 8h  
  - **의존성**: TASK-015

- [ ] **TASK-023**: 통합 테스트
  - [ ] Docker Compose up
  - [ ] Flow Generator로 NetFlow v5 패킷 전송
  - [ ] ClickHouse 데이터 확인
  - [ ] API 조회 테스트
  - **담당**: QA  
  - **예상 시간**: 4h  
  - **의존성**: TASK-021

- [ ] **TASK-024**: README 작성
  - [ ] 프로젝트 개요
  - [ ] 빠른 시작 (Docker Compose)
  - [ ] 개발 가이드
  - **담당**: Tech Writer  
  - **예상 시간**: 2h  
  - **의존성**: TASK-023

**Phase 1 완료 기준**:
- [ ] NetFlow v5 수신 → RabbitMQ → 처리 → ClickHouse 저장 성공
- [ ] API로 실시간 통계 조회 가능
- [ ] Docker Compose로 전체 시스템 실행 가능
- [ ] 단위 테스트 통과 (coverage > 60%)

---

## Phase 2: Multi-Protocol (Week 3-4)

### Week 3: NetFlow v9 & IPFIX

- [ ] **TASK-025**: NetFlow v9 Decoder
  - [ ] `decoder/netflow_v9.go`
  - [ ] 템플릿 관리 (in-memory map)
  - [ ] 데이터 레코드 파싱
  - **예상 시간**: 8h

- [ ] **TASK-026**: IPFIX Decoder
  - [ ] `decoder/ipfix.go`
  - [ ] NetFlow v9 코드 재사용
  - [ ] IPFIX 특화 필드 처리
  - **예상 시간**: 6h

- [ ] **TASK-027**: Receiver 멀티 포트 지원
  - [ ] 2055, 2056 동시 리스닝
  - [ ] 프로토콜별 routing key
  - **예상 시간**: 2h

- [ ] **TASK-028**: 단위 테스트 (v9/IPFIX)
  - [ ] Decoder 테스트
  - [ ] 템플릿 관리 테스트
  - **예상 시간**: 6h

### Week 4: sFlow

- [ ] **TASK-029**: sFlow Decoder
  - [ ] `decoder/sflow.go`
  - [ ] CloudFlare goflow sFlow 파서 통합
  - [ ] 샘플링 비율 추출
  - **예상 시간**: 8h

- [ ] **TASK-030**: 샘플링 보정 로직
  - [ ] `sampling.go`
  - [ ] `ActualBytes = Bytes × SamplingRate`
  - **예상 시간**: 2h

- [ ] **TASK-031**: Receiver sFlow 포트 (6343) 추가
  - [ ] UDP listener 추가
  - **예상 시간**: 1h

- [ ] **TASK-032**: 통합 테스트 (멀티 프로토콜)
  - [ ] v5/v9/sFlow 동시 전송 테스트
  - [ ] RabbitMQ 큐 확인
  - **예상 시간**: 4h

- [ ] **TASK-033**: 성능 벤치마크
  - [ ] Flow Generator (초당 10만 flow)
  - [ ] 레이턴시 측정
  - [ ] 패킷 드롭률 측정
  - **예상 시간**: 6h

**Phase 2 완료 기준**:
- [ ] NetFlow v5/v9, IPFIX, sFlow 모두 수집 가능
- [ ] 초당 10만 flow 처리 성공
- [ ] 패킷 드롭률 < 0.1%

---

## Phase 3: Aggregation & Enrichment (Week 5-6)

### Week 5: 집계

- [ ] **TASK-034**: Time-Window Aggregator
  - [ ] `aggregator.go`
  - [ ] 1분/5분/1시간 윈도우
  - [ ] sync.Map 기반 집계
  - [ ] Ticker 기반 자동 flush
  - **예상 시간**: 10h

- [ ] **TASK-035**: 집계 테이블 저장
  - [ ] flows_aggregated_1m 저장
  - [ ] flows_aggregated_5m 저장
  - [ ] flows_aggregated_1h 저장
  - **예상 시간**: 4h

- [ ] **TASK-036**: Deduplication (LRU)
  - [ ] `deduplicator.go`
  - [ ] LRU 캐시 (10만 엔트리)
  - [ ] Flow ID 생성 (SHA256)
  - **예상 시간**: 4h

### Week 6: Enrichment & Top N

- [ ] **TASK-037**: GeoIP/ASN Enrichment
  - [ ] `enrichment.go`
  - [ ] MaxMind GeoIP2 연동
  - [ ] LRU 캐시 (10만 엔트리)
  - [ ] ip_metadata 테이블 저장
  - **예상 시간**: 8h

- [ ] **TASK-038**: Top N 쿼리 API
  - [ ] `GET /api/v1/top/talkers`: Top 10 송신자
  - [ ] `GET /api/v1/top/listeners`: Top 10 수신자
  - [ ] `GET /api/v1/top/countries`: Top 10 국가
  - [ ] `GET /api/v1/top/applications`: Top 10 포트
  - **예상 시간**: 6h

- [ ] **TASK-039**: Historical 쿼리 API
  - [ ] `GET /api/v1/stats/historical?start=&end=`
  - [ ] 시간 범위 쿼리 (1시간 ~ 90일)
  - **예상 시간**: 4h

- [ ] **TASK-040**: 성능 벤치마크
  - [ ] 초당 30만 flow 처리
  - [ ] API 응답 시간 < 100ms
  - **예상 시간**: 4h

**Phase 3 완료 기준**:
- [ ] 1분/5분/1시간 집계 데이터 생성
- [ ] GeoIP/ASN enrichment 동작
- [ ] Top N API 정상 응답
- [ ] 초당 30만 flow 처리 성공

---

## Phase 4: Analysis & Alerting (Week 7-8)

### Week 7: 실시간 탐지

- [ ] **TASK-041**: Analyzer Daemon 기본 구조
  - [ ] `cmd/analyzer/main.go`
  - [ ] RabbitMQ Consumer (processed 큐)
  - **예상 시간**: 3h

- [ ] **TASK-042**: DDoS Detector
  - [ ] `detector/ddos.go`
  - [ ] PPS/BPS 임계값 탐지
  - [ ] Sliding window (10초)
  - **예상 시간**: 6h

- [ ] **TASK-043**: Port Scan Detector
  - [ ] `detector/port_scan.go`
  - [ ] Unique ports tracking (30초 윈도우)
  - [ ] 임계값: 100 포트
  - **예상 시간**: 5h

- [ ] **TASK-044**: SYN Flood Detector
  - [ ] `detector/syn_flood.go`
  - [ ] SYN/ACK 비율 계산
  - [ ] 임계값: 10:1
  - **예상 시간**: 5h

### Week 8: 알림 시스템

- [ ] **TASK-045**: Alert Message 생성
  - [ ] `publisher.go`
  - [ ] AlertMessage 구조체
  - [ ] RabbitMQ alerts 큐 발행
  - **예상 시간**: 3h

- [ ] **TASK-046**: Alert Cooldown & Deduplication
  - [ ] 5분 cooldown
  - [ ] 같은 타입/타겟 알림 중복 제거
  - **예상 시간**: 4h

- [ ] **TASK-047**: Webhook Notifier
  - [ ] `notifier/webhook.go`
  - [ ] HTTP POST 전송
  - [ ] 재시도 로직 (3회)
  - **예상 시간**: 3h

- [ ] **TASK-048**: Slack Notifier
  - [ ] `notifier/slack.go`
  - [ ] Slack Incoming Webhook 연동
  - [ ] 포맷팅 (색상, 필드)
  - **예상 시간**: 3h

- [ ] **TASK-049**: API Alert 엔드포인트
  - [ ] `GET /api/v1/alerts`: 알림 목록
  - [ ] `GET /api/v1/alerts/:id`: 알림 상세
  - [ ] ClickHouse alerts 테이블 쿼리
  - **예상 시간**: 4h

- [ ] **TASK-050**: WebSocket 실시간 알림
  - [ ] `websocket/hub.go`
  - [ ] `GET /api/v1/ws`: WebSocket 연결
  - [ ] RabbitMQ alerts 큐 구독
  - [ ] 클라이언트 브로드캐스트
  - **예상 시간**: 6h

- [ ] **TASK-051**: 통합 테스트 (탐지 및 알림)
  - [ ] DDoS 시뮬레이션 (Flow Generator)
  - [ ] Slack 알림 수신 확인
  - [ ] WebSocket 알림 확인
  - **예상 시간**: 4h

**Phase 4 완료 기준**:
- [ ] DDoS/Port Scan/SYN Flood 탐지 동작
- [ ] 탐지 레이턴시 < 5초
- [ ] Webhook/Slack 알림 전송 성공
- [ ] WebSocket 실시간 스트림 동작

---

## Phase 5: Visualization & Operations (Week 9-10)

### Week 9: Grafana 대시보드

- [ ] **TASK-052**: ClickHouse 데이터 소스 설정
  - [ ] Grafana ClickHouse plugin 설치
  - [ ] 데이터 소스 추가
  - **예상 시간**: 1h

- [ ] **TASK-053**: System Overview Dashboard
  - [ ] Row 1: Key Metrics (Stat panels)
  - [ ] Row 2: Traffic Rate (Time Series)
  - [ ] Row 3: Top Lists (Tables)
  - [ ] Row 4: Protocol Distribution (Pie Chart)
  - **예상 시간**: 8h

- [ ] **TASK-054**: Security Dashboard
  - [ ] Row 1: Alert Summary (Stat panels)
  - [ ] Row 2: Alert Timeline (Time Series)
  - [ ] Row 3: Recent Alerts (Table)
  - [ ] Row 4: Attack Sources (GeoMap)
  - **예상 시간**: 8h

- [ ] **TASK-055**: Performance Dashboard
  - [ ] RabbitMQ 큐 상태
  - [ ] Processor 성능 메트릭
  - [ ] ClickHouse 쿼리 성능
  - **예상 시간**: 4h

### Week 10: 운영 도구

- [ ] **TASK-056**: CLI 관리 도구 (`cmd/cli`)
  - [ ] `netflow-cli stats`: 통계 조회
  - [ ] `netflow-cli top-talkers`: Top N 조회
  - [ ] `netflow-cli alerts`: 알림 조회
  - [ ] Cobra 라이브러리 사용
  - **예상 시간**: 6h

- [ ] **TASK-057**: Health Check 엔드포인트
  - [ ] `GET /health`: 시스템 상태
  - [ ] `GET /ready`: 준비 상태 (Kubernetes)
  - [ ] RabbitMQ/ClickHouse 연결 체크
  - **예상 시간**: 3h

- [ ] **TASK-058**: Kubernetes 배포 설정
  - [ ] Deployment YAML (5개 데몬)
  - [ ] StatefulSet (RabbitMQ, ClickHouse)
  - [ ] Service, ConfigMap, Secret
  - [ ] HPA 설정 (Processor, API)
  - **예상 시간**: 10h

- [ ] **TASK-059**: CI/CD 파이프라인
  - [ ] GitHub Actions workflow
    - Build (go build)
    - Test (go test)
    - Docker build & push
    - Deploy to Kubernetes (선택)
  - **예상 시간**: 6h

- [ ] **TASK-060**: 운영 문서 작성
  - [ ] `docs/deployment.md`: 배포 가이드
  - [ ] `docs/troubleshooting.md`: 문제 해결
  - [ ] `docs/runbook.md`: 운영 매뉴얼
  - **예상 시간**: 8h

**Phase 5 완료 기준**:
- [ ] Grafana 대시보드 3개 작성
- [ ] CLI 도구 동작
- [ ] Kubernetes 배포 성공
- [ ] 운영 문서 완성

---

## Phase 6: Advanced Features (Week 11-12)

### Week 11: 장기 트렌드 분석

- [ ] **TASK-061**: Trend Analyzer
  - [ ] `trend/trend.go`
  - [ ] 일별/주별 트래픽 비교
  - [ ] 성장률 계산
  - **예상 시간**: 6h

- [ ] **TASK-062**: Baseline 학습
  - [ ] `trend/baseline.go`
  - [ ] 이동 평균 계산
  - [ ] 정상 패턴 학습
  - **예상 시간**: 6h

- [ ] **TASK-063**: 이상 탐지 (Baseline 기반)
  - [ ] Baseline 대비 임계값 초과 탐지
  - [ ] 알림 생성
  - **예상 시간**: 4h

- [ ] **TASK-064**: Trend API
  - [ ] `GET /api/v1/trend/daily`: 일별 트렌드
  - [ ] `GET /api/v1/trend/weekly`: 주별 트렌드
  - **예상 시간**: 3h

### Week 12: 최적화 및 테스트

- [ ] **TASK-065**: 성능 프로파일링
  - [ ] CPU 프로파일링 (pprof)
  - [ ] 메모리 프로파일링
  - [ ] 병목 지점 개선
  - **예상 시간**: 8h

- [ ] **TASK-066**: 부하 테스트
  - [ ] Flow Generator (초당 50만 flow)
  - [ ] 레이턴시 측정 (p50, p95, p99)
  - [ ] 리소스 사용량 측정
  - **예상 시간**: 6h

- [ ] **TASK-067**: 장애 복구 테스트
  - [ ] RabbitMQ 강제 종료 → 자동 재시작 확인
  - [ ] ClickHouse 연결 끊김 → 재연결 확인
  - [ ] Processor 다운 → 다른 인스턴스 처리 확인
  - [ ] 데이터 유실 0% 검증
  - **예상 시간**: 6h

- [ ] **TASK-068**: 보안 검토
  - [ ] API Key 인증 검증
  - [ ] 방화벽 규칙 검토
  - [ ] 로그 민감 정보 제거 확인
  - **예상 시간**: 4h

- [ ] **TASK-069**: API 문서 작성
  - [ ] OpenAPI 3.0 스펙 작성
  - [ ] `docs/api.md`: API 가이드
  - [ ] Postman Collection 생성
  - **예상 시간**: 6h

- [ ] **TASK-070**: 최종 테스트
  - [ ] End-to-end 시나리오 테스트
  - [ ] 24시간 안정성 테스트
  - [ ] 성능 목표 달성 확인
  - **예상 시간**: 8h

**Phase 6 완료 기준**:
- [ ] 초당 50만 flow 처리 성공
- [ ] 24시간 안정성 테스트 통과
- [ ] 보안 검토 완료
- [ ] 문서화 완료

---

## 추가 태스크 (선택사항)

### 보안 강화

- [ ] **TASK-071**: API HTTPS 지원
  - [ ] Let's Encrypt 연동
  - [ ] TLS 인증서 자동 갱신
  - **예상 시간**: 4h

- [ ] **TASK-072**: RabbitMQ TLS
  - [ ] TLS 설정
  - [ ] 클라이언트 인증서
  - **예상 시간**: 4h

### 추가 기능

- [ ] **TASK-073**: 커스텀 쿼리 API
  - [ ] `POST /api/v1/query`: SQL-like 쿼리
  - [ ] 쿼리 validation
  - **예상 시간**: 8h

- [ ] **TASK-074**: Export 기능
  - [ ] CSV 다운로드
  - [ ] JSON 다운로드
  - **예상 시간**: 4h

- [ ] **TASK-075**: Kafka Export (선택)
  - [ ] Kafka Producer 추가
  - [ ] processed 메시지 Kafka 발행
  - **예상 시간**: 8h

---

## 테스트 체크리스트

### 단위 테스트 (Target: > 80% coverage)

- [ ] Decoder (NetFlow v5/v9, IPFIX, sFlow)
- [ ] Normalizer
- [ ] Validator
- [ ] Deduplicator
- [ ] Aggregator
- [ ] Detector (DDoS, Port Scan, SYN Flood)
- [ ] Enrichment

### 통합 테스트

- [ ] End-to-end flow 처리
- [ ] RabbitMQ → Processor → ClickHouse
- [ ] API 엔드포인트 (모든 경로)
- [ ] WebSocket 연결

### 성능 테스트

- [ ] 초당 10만 flow (Phase 2)
- [ ] 초당 30만 flow (Phase 3)
- [ ] 초당 50만 flow (Phase 6)
- [ ] API 응답 시간 < 100ms (p95)
- [ ] 레이턴시 < 1초 (p99)

### 장애 테스트

- [ ] RabbitMQ 강제 종료
- [ ] ClickHouse 연결 끊김
- [ ] Processor 다운
- [ ] 네트워크 지연
- [ ] 메모리 부족

---

## 리스크 및 대응

| 리스크 | 발생 가능성 | 영향도 | 대응 방안 |
|--------|-----------|--------|----------|
| UDP 패킷 드롭 | 높음 | 높음 | 버퍼 크기 증가, Receiver 스케일 아웃 |
| RabbitMQ 성능 부족 | 중간 | 높음 | 클러스터 모드, Kafka 전환 고려 |
| ClickHouse 쿼리 느림 | 중간 | 중간 | 인덱스 최적화, 파티션 정리 |
| GeoIP DB 오래됨 | 높음 | 낮음 | 자동 업데이트 스크립트 |
| 일정 지연 | 중간 | 중간 | Phase별 우선순위 조정, MVP 먼저 완성 |

---

## 완료 기준 요약

### Phase 1 (MVP)
- ✅ NetFlow v5 수집 → RabbitMQ → ClickHouse
- ✅ 기본 API 동작
- ✅ Docker Compose 실행 가능

### Phase 2 (Multi-Protocol)
- ✅ NetFlow v9, IPFIX, sFlow 지원
- ✅ 초당 10만 flow 처리

### Phase 3 (Enrichment)
- ✅ GeoIP/ASN enrichment
- ✅ Top N API 동작
- ✅ 초당 30만 flow 처리

### Phase 4 (Security)
- ✅ 실시간 탐지 (DDoS/Port Scan/SYN Flood)
- ✅ Webhook/Slack 알림
- ✅ WebSocket 스트림

### Phase 5 (Operations)
- ✅ Grafana 대시보드 3개
- ✅ Kubernetes 배포
- ✅ 운영 문서 완성

### Phase 6 (Advanced)
- ✅ 초당 50만 flow 처리
- ✅ 24시간 안정성 테스트 통과
- ✅ 테스트 커버리지 > 80%

---

## 진행 상황 추적

**현재 Phase**: Phase 0 (계획)  
**완료된 태스크**: 0 / 75  
**진행률**: 0%

**다음 마일스톤**: Phase 1 MVP (Week 1-2)  
**예상 완료일**: 2026-06-04

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성 (75개 태스크, 6 Phase)
