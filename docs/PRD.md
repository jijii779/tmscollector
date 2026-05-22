# PRD (Product Requirements Document)
# TMS (Traffic Monitoring System) Collector

**문서 버전**: 1.0  
**작성일**: 2026-05-21  
**상태**: Draft  
**담당자**: TMS Team

---

## 1. 제품 개요

### 1.1 제품 비전

고성능 네트워크 트래픽 수집 및 분석 시스템으로, 실시간 트래픽 모니터링과 보안 위협 탐지를 통해 네트워크 운영 효율성과 보안을 향상시킨다.

### 1.2 비즈니스 목표

- **운영 효율성**: 네트워크 트래픽 가시성 제공으로 문제 해결 시간 단축
- **보안 강화**: 실시간 DDoS/Port Scan 탐지로 보안 사고 대응 시간 단축
- **비용 절감**: 대역폭 사용 최적화 및 용량 계획 개선
- **규정 준수**: 트래픽 로깅 및 감사 추적

### 1.3 타겟 사용자

| 사용자 유형 | 역할 | 주요 니즈 |
|------------|------|----------|
| 네트워크 관리자 | 네트워크 운영 및 모니터링 | 실시간 트래픽 대시보드, Top Talkers 조회 |
| 보안 관리자 | 보안 위협 탐지 및 대응 | 실시간 알림, 이상 트래픽 분석 |
| 시스템 관리자 | 시스템 배포 및 유지보수 | 모니터링, 로그, 성능 튜닝 |
| DevOps 엔지니어 | 인프라 자동화 | API 연동, 메트릭 수집 |

---

## 2. 기능 요구사항

### 2.1 핵심 기능 (Must Have)

#### F1. 멀티 프로토콜 트래픽 수집

**설명**: 다양한 네트워크 장비에서 전송하는 flow 데이터 수집

**요구사항**:
- NetFlow v5 프로토콜 지원 (Cisco 레거시 장비)
- NetFlow v9 프로토콜 지원 (템플릿 기반)
- IPFIX 프로토콜 지원 (RFC 7011)
- sFlow v5 프로토콜 지원 (샘플링 기반)
- UDP 멀티 포트 동시 리스닝 (2055, 2056, 6343)
- 초당 50만 flow 처리 능력

**우선순위**: P0 (Phase 1-2)

**성공 기준**:
- [ ] 4가지 프로토콜 모두 수집 가능
- [ ] 패킷 드롭률 < 0.1%
- [ ] 처리 레이턴시 < 1초 (p99)

---

#### F2. 실시간 트래픽 통계

**설명**: 수집된 트래픽 데이터의 실시간 집계 및 조회

**요구사항**:
- 시간 단위 집계 (1분, 5분, 1시간)
- Top N Talkers (송신자 상위 N개)
- Top N Listeners (수신자 상위 N개)
- 프로토콜별 트래픽 분포
- 애플리케이션별 트래픽 (포트 기반)
- 시간 범위 쿼리 (1시간 ~ 90일)

**우선순위**: P0 (Phase 3)

**성공 기준**:
- [ ] 1분 집계 데이터 실시간 조회 가능
- [ ] API 응답 시간 < 100ms (p95)
- [ ] 90일 히스토리 데이터 보관

---

#### F3. 실시간 보안 위협 탐지

**설명**: 비정상 트래픽 패턴 실시간 탐지 및 알림

**요구사항**:
- **DDoS 공격 탐지**: PPS/BPS 임계값 기반
- **Port Scan 탐지**: 30초 내 100개 이상 포트 접속
- **SYN Flood 탐지**: SYN/ACK 비율 이상 감지
- 실시간 알림 (Webhook, Slack)
- 알림 중복 제거 (Cooldown 5분)

**우선순위**: P0 (Phase 4)

**성공 기준**:
- [ ] 탐지 레이턴시 < 5초
- [ ] False Positive Rate < 5%
- [ ] 알림 전송 성공률 > 99%

---

#### F4. RESTful API

**설명**: 외부 시스템 연동을 위한 REST API 제공

**요구사항**:
- 실시간 통계 조회 API
- Top N 조회 API (talkers, listeners, countries)
- 알림 조회 API
- 커스텀 쿼리 API
- WebSocket 실시간 스트림
- API Key 인증
- Rate Limiting (초당 100 요청)

**우선순위**: P0 (Phase 1, 3, 4)

**엔드포인트**:
```
GET  /api/v1/stats/realtime
GET  /api/v1/stats/historical
GET  /api/v1/top/talkers
GET  /api/v1/top/listeners
GET  /api/v1/top/countries
POST /api/v1/query
GET  /api/v1/alerts
GET  /api/v1/ws
```

**성공 기준**:
- [ ] API 응답 시간 < 100ms (p95)
- [ ] API 가용성 > 99.9%
- [ ] OpenAPI 3.0 문서 제공

---

### 2.2 중요 기능 (Should Have)

#### F5. GeoIP/ASN Enrichment

**설명**: IP 주소에 대한 지리적/네트워크 메타데이터 추가

**요구사항**:
- GeoIP 데이터베이스 연동 (MaxMind)
- 국가, 도시, 위도/경도 정보
- ASN (Autonomous System Number) 정보
- AS 조직명
- LRU 캐시 (캐시 히트율 > 95%)

**우선순위**: P1 (Phase 3)

---

#### F6. 대시보드 시각화

**설명**: Grafana 기반 트래픽 시각화 대시보드

**요구사항**:
- 실시간 트래픽 그래프
- Top Talkers 테이블
- 국가별 트래픽 맵
- 프로토콜 분포 파이 차트
- 알림 히스토리

**우선순위**: P1 (Phase 5)

---

#### F7. 장기 트렌드 분석

**설명**: 트래픽 패턴 분석 및 예측

**요구사항**:
- 일별/주별 트래픽 비교
- 성장률 계산
- Baseline 학습 (이동 평균)
- 피크 타임 분석
- 이상 탐지 (Baseline 기반)

**우선순위**: P1 (Phase 6)

---

### 2.3 선택 기능 (Nice to Have)

#### F8. 트래픽 예측

- 통계 기반 트래픽 예측
- 용량 계획 리포트

**우선순위**: P2 (Phase 6)

---

#### F9. 커스텀 알림 규칙

- 사용자 정의 임계값
- 복합 조건 알림
- 알림 그룹핑

**우선순위**: P2 (Future)

---

## 3. 비기능 요구사항

### 3.0 필수 개발 원칙 (NON-NEGOTIABLE)

모든 기능 개발은 다음 4가지 핵심 요구사항을 **반드시** 충족해야 합니다:

#### I. Code Quality (NON-NEGOTIABLE)
- **코드 리뷰 필수**: 모든 PR은 최소 1명의 승인 필요
- **Linting**: golangci-lint 통과 (gofmt, govet, staticcheck, errcheck)
- **복잡도 제한**: Cyclomatic complexity < 15, 함수 길이 < 50 lines
- **테스트 커버리지**: 최소 80% (Phase 1: 60% → Phase 6: 80%)
- **문서화**: GoDoc, inline comments, README/API 문서 최신 유지

#### II. Test-First Development (NON-NEGOTIABLE)
- **TDD 원칙**: 테스트 먼저 작성 → 구현 → 리팩토링
- **테스트 종류**:
  - Unit tests (모든 core 로직)
  - Integration tests (End-to-end 파이프라인)
  - Performance tests (처리량, 레이턴시)
  - Failure tests (장애 시나리오)
- **테스트 구조**: Given-When-Then, table-driven, mock/stub

#### III. UX Consistency (NON-NEGOTIABLE)
- **API 일관성**: RESTful 네이밍, 표준 HTTP 코드, 통일된 에러 포맷
- **로그 일관성**: 구조화된 JSON (zap), 표준 레벨, context 정보
- **설정 일관성**: YAML 기반, 환경 변수 오버라이드, 예시 제공
- **메트릭 일관성**: Prometheus 네이밍 규칙 (`namespace_subsystem_name_unit`)

#### IV. Performance Requirements (NON-NEGOTIABLE)
- **처리량**: Phase 1: 5만/초 → Phase 6: 50만 flows/sec
- **레이턴시**: UDP→RabbitMQ <1ms, E2E <1초 (p99), API <100ms (p95)
- **리소스 효율성**: 코어당 10만 flows/sec, 패킷 드롭률 <0.1%
- **검증**: 벤치마크 테스트, 프로파일링, 부하 테스트

**중요**: 이 4가지 요구사항은 모든 기능 개발의 전제 조건이며, PR 승인 전 필수 체크 항목입니다.

### 3.1 성능 요구사항

| 항목 | 요구사항 | 측정 방법 |
|------|---------|----------|
| 처리량 | 초당 50만 flow (단일 노드) | 부하 테스트 |
| 수신 레이턴시 | UDP → DB < 1초 (p99) | 타임스탬프 비교 |
| API 응답 시간 | < 100ms (p95) | API 부하 테스트 |
| 탐지 레이턴시 | < 5초 (실시간 탐지) | 알림 시간 측정 |
| 패킷 드롭률 | < 0.1% | UDP 통계 모니터링 |

### 3.2 확장성 요구사항

- **수평 확장**: Processor 데몬 3-10개 인스턴스 지원
- **수직 확장**: 코어당 10만 flow/sec 처리
- **데이터 증가**: 일일 1TB 데이터 처리 가능

### 3.3 가용성 요구사항

- **시스템 가용성**: 99.9% (월 43분 다운타임 허용)
- **데이터 유실**: 0% (RabbitMQ persistence + ACK)
- **장애 복구**: 자동 재시작 (Kubernetes LivenessProbe)

### 3.4 보안 요구사항

- **API 인증**: API Key 기반 인증
- **네트워크 보안**: UDP 포트 방화벽 제한 (trusted exporter만)
- **데이터 보안**: IP 주소 마스킹 옵션 (GDPR 준수)
- **접근 로그**: 모든 API 요청 로깅

### 3.5 운영 요구사항

- **모니터링**: Prometheus + Grafana
- **로깅**: 구조화된 JSON 로그 (zap)
- **배포**: Docker Compose (개발), Kubernetes (프로덕션)
- **백업**: ClickHouse 자동 백업
- **문서**: API 문서 (OpenAPI), 운영 가이드

---

## 4. 사용자 스토리

### US1. 네트워크 관리자 - 실시간 트래픽 조회

**As a** 네트워크 관리자  
**I want to** 실시간 트래픽 통계를 조회하고  
**So that** 네트워크 상태를 모니터링할 수 있다

**인수 기준**:
- [ ] 대시보드에서 1분 단위 실시간 트래픽 확인
- [ ] Top 10 Talkers 리스트 조회
- [ ] 특정 IP 주소 트래픽 검색
- [ ] 시간 범위 선택 (1시간 ~ 90일)

---

### US2. 보안 관리자 - 이상 트래픽 탐지

**As a** 보안 관리자  
**I want to** DDoS 공격을 실시간으로 탐지하고  
**So that** 신속하게 대응할 수 있다

**인수 기준**:
- [ ] DDoS 공격 발생 시 5초 내 알림 수신 (Slack)
- [ ] 알림 메시지에 공격 대상 IP, PPS/BPS 정보 포함
- [ ] 대시보드에서 알림 히스토리 확인
- [ ] False Positive 최소화 (< 5%)

---

### US3. DevOps 엔지니어 - API 연동

**As a** DevOps 엔지니어  
**I want to** REST API로 트래픽 데이터를 조회하고  
**So that** 자동화 스크립트에 활용할 수 있다

**인수 기준**:
- [ ] API Key로 인증
- [ ] JSON 형식으로 트래픽 통계 조회
- [ ] OpenAPI 문서 참조
- [ ] Rate Limiting 내에서 안정적 호출

---

### US4. 시스템 관리자 - 시스템 모니터링

**As a** 시스템 관리자  
**I want to** 시스템 성능 메트릭을 모니터링하고  
**So that** 문제를 조기에 발견할 수 있다

**인수 기준**:
- [ ] Prometheus에서 flows/sec, latency 메트릭 확인
- [ ] Grafana 대시보드에서 RabbitMQ 큐 상태 확인
- [ ] CPU/Memory 사용률 모니터링
- [ ] 패킷 드롭률 < 0.1% 유지

---

## 5. 제약 사항

### 5.1 기술적 제약

- **프로토콜 제한**: NetFlow v5/v9, IPFIX, sFlow만 지원 (J-Flow, NetStream 미지원)
- **샘플링**: sFlow는 샘플링 기반이므로 정확한 바이트 수 계산 불가
- **DPI 제한**: 애플리케이션 분류는 포트 기반 (DPI 엔진 미포함)
- **UDP 특성**: 패킷 유실 가능성 존재 (TCP 재전송 없음)

### 5.2 운영 제약

- **GeoIP 라이선스**: MaxMind GeoLite2 데이터베이스 필요 (무료 또는 유료)
- **스토리지**: 일일 1TB 데이터 저장 가능한 스토리지 필요
- **네트워크**: Exporter와 Collector 간 네트워크 연결 필요

### 5.3 규정 준수

- **GDPR**: IP 주소 마스킹 옵션 제공
- **데이터 보관**: 90일 보관 후 자동 삭제 (TTL)

---

## 6. 성공 지표 (KPI)

| 지표 | 목표 | 측정 방법 |
|------|------|----------|
| 시스템 가용성 | > 99.9% | Uptime 모니터링 |
| 처리 성능 | 초당 50만 flow | 부하 테스트 |
| API 응답 시간 | < 100ms (p95) | API 모니터링 |
| 탐지 정확도 | False Positive < 5% | 알림 검증 |
| 사용자 만족도 | > 4.0/5.0 | 설문 조사 |
| 문서 완성도 | 100% | 문서 체크리스트 |

---

## 7. 릴리즈 계획

### Phase 1: MVP (Week 1-2)
- NetFlow v5 수집
- 기본 API
- Docker Compose 배포

### Phase 2: Multi-Protocol (Week 3-4)
- NetFlow v9, IPFIX, sFlow 지원
- 성능 최적화

### Phase 3: Enrichment (Week 5-6)
- GeoIP/ASN enrichment
- Top N 쿼리
- 집계 데이터

### Phase 4: Security (Week 7-8)
- 실시간 탐지
- 알림 시스템

### Phase 5: Operations (Week 9-10)
- Grafana 대시보드
- Kubernetes 배포
- 운영 문서

### Phase 6: Advanced (Week 11-12)
- 트렌드 분석
- 성능 최적화
- 부하 테스트

---

## 8. 위험 요소 및 대응

| 위험 | 영향도 | 확률 | 대응 방안 |
|------|--------|------|----------|
| UDP 패킷 드롭 | 높음 | 중간 | 버퍼 크기 증가, 수평 확장 |
| RabbitMQ 장애 | 높음 | 낮음 | 클러스터 모드, 모니터링 |
| ClickHouse 성능 저하 | 중간 | 중간 | 파티셔닝, TTL 설정 |
| GeoIP DB 오래됨 | 낮음 | 높음 | 자동 업데이트 스크립트 |
| False Positive 과다 | 중간 | 중간 | 임계값 튜닝, Baseline 학습 |

---

## 9. 의존성

### 9.1 외부 의존성

- MaxMind GeoIP2 데이터베이스
- RabbitMQ 3.12+
- ClickHouse 23.x+
- Go 1.22+
- Docker / Kubernetes

### 9.2 내부 의존성

- 네트워크 장비에서 NetFlow/sFlow export 설정 필요
- Prometheus/Grafana 인프라 준비

---

## 10. FAQ

**Q1. 왜 Redis를 사용하지 않나요?**  
A1. Phase 1-2에서는 in-memory LRU 캐시로 충분합니다. Redis는 Phase 3+에서 멀티 인스턴스 세션 공유가 필요할 때 도입 검토합니다.

**Q2. Kafka 대신 RabbitMQ를 선택한 이유는?**  
A2. RabbitMQ가 운영이 간단하고 초당 50만 flow 처리에 충분합니다. Kafka는 초당 100만 flow 이상 필요 시 검토합니다.

**Q3. DPI(Deep Packet Inspection)를 지원하나요?**  
A3. Phase 1-6에서는 포트 기반 애플리케이션 분류만 지원합니다. 정확한 DPI는 nDPI 연동으로 향후 추가 가능합니다.

**Q4. IPv6를 지원하나요?**  
A4. 네, ClickHouse IPv6 타입을 사용하여 완벽 지원합니다.

---

## 11. 승인

| 역할 | 이름 | 승인 여부 | 날짜 |
|------|------|----------|------|
| Product Owner | | [ ] | |
| Tech Lead | | [ ] | |
| DevOps Lead | | [ ] | |
| Security Lead | | [ ] | |

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성
