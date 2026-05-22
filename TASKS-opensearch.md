# TASKS - TMS Collector (OpenSearch Edition)

**프로젝트**: TMS (Traffic Monitoring System) Collector  
**아키텍처 기준**: RabbitMQ + OpenSearch + 커스텀 웹 대시보드 (Phoenix 테마)  
**시작일**: 2026-05-22  
**목표 완료일**: 2026-08-13 (12주)

---

## 0. 전환 원칙

- 기존 `TASKS.md`는 ClickHouse + Prometheus 기준 원안으로 유지
- 본 문서는 OpenSearch 중심 v3 실행 계획
- 수집 백엔드: Go, 대시보드: HTML/JS/CSS (Phoenix 테마, Apache ECharts)
- 초기 2주간 dual-write/병행 검증 후 단일 경로 전환

---

## 1. NON-NEGOTIABLE Requirements

### I. Code Quality
- 코드 리뷰 필수 (최소 1명 승인)
- `golangci-lint` 통과 필수
- 함수 길이 < 50 lines, cyclomatic complexity < 15
- 테스트 커버리지 목표: 80% (단계적 상향)

### II. Test-First Development
- TDD 사이클 준수: Test -> Implement -> Refactor
- Unit/Integration/Performance/Failure 테스트 필수

### III. Query & Index Consistency
- 인덱스 네이밍 표준: `netflow-{type}-{window}-{yyyy.MM.dd}`
- OpenSearch 쿼리 표준 템플릿 사용
- 에러 응답 포맷 통일

### IV. Performance Targets
- Phase 1: 50k flows/sec
- Phase 2: 100k flows/sec
- Phase 3: 300k flows/sec
- Phase 6: 500k flows/sec

---

## 2. Phase 1 (Week 1-2): OpenSearch 기반 MVP

### Infra & Bootstrapping
- [ ] `TASK-OS-001` OpenSearch 클러스터 기동 (dev/prod 템플릿 분리)
- [ ] `TASK-OS-002` Snapshot Repository 구성 (S3/NFS)
- [ ] `TASK-OS-003` Index Template 생성
  - [ ] `netflow-raw-*`
  - [ ] `netflow-alerts-*`
- [ ] `TASK-OS-004` ISM 기본 정책 생성
  - [ ] raw 14일
  - [ ] alerts 365일

### Exporter 전환
- [ ] `TASK-OS-005` `internal/exporter/storage/opensearch.go` 작성
- [ ] `TASK-OS-006` Bulk API writer 구현 (배치 2k~5k, 재시도)
- [ ] `TASK-OS-007` 멱등성 키(`flow_id`) 기반 upsert/중복 제어
- [ ] `TASK-OS-008` RabbitMQ -> OpenSearch 저장 통합 테스트

### API 최소 전환
- [ ] `TASK-OS-009` `/api/v1/stats/realtime` OpenSearch 조회로 전환
- [ ] `TASK-OS-010` `/api/v1/alerts` OpenSearch alerts index 조회 지원

산출물:
- raw/alerts 데이터 OpenSearch 저장 가능
- 기본 조회 API 동작

---

## 3. Phase 2 (Week 3-4): 집계 인덱스(1m/5m/1h)

### 집계 파이프라인
- [ ] `TASK-OS-011` 1m 집계 인덱스 생성 파이프라인
- [ ] `TASK-OS-012` 5m 집계 인덱스 생성 파이프라인
- [ ] `TASK-OS-013` 1h 집계 인덱스 생성 파이프라인
- [ ] `TASK-OS-014` 집계 인덱스 템플릿/매핑 최적화

### 조회 API 고도화
- [ ] `TASK-OS-015` `/api/v1/top/talkers` 집계 쿼리 전환
- [ ] `TASK-OS-016` `/api/v1/top/applications` 집계 쿼리 전환
- [ ] `TASK-OS-017` `/api/v1/top/countries` 집계 쿼리 전환
- [ ] `TASK-OS-018` 기간 조회 API pagination/search_after 적용

산출물:
- 1m/5m/1h 인덱스 기반 대시보드용 API 완성

---

## 4. Phase 3 (Week 5-6): 분석/탐지 체계 정렬

### Analyzer + DB 역할 분리
- [ ] `TASK-OS-019` DDoS/PortScan/SYN 탐지는 Analyzer 유지
- [ ] `TASK-OS-020` 탐지 결과를 `netflow-alerts-*`에 저장
- [ ] `TASK-OS-021` 통계성 이상치 보조 분석 쿼리 구현

### 운영 지표 대체 (Prometheus 제거)
- [ ] `TASK-OS-022` `netflow-system-metrics-*` 인덱스 정의
- [ ] `TASK-OS-023` 각 데몬 상태 지표를 JSON 이벤트로 적재
  - [ ] flows_received_total
  - [ ] flows_processed_total
  - [ ] decode_errors_total
  - [ ] queue_lag
  - [ ] pipeline_latency_ms
- [ ] `TASK-OS-024` 커스텀 웹 대시보드용 시스템 지표 API 제공

산출물:
- Prometheus 없이도 운영 지표 조회/경보 가능한 상태

---

## 5. Phase 4 (Week 7-8): 운영 안정화

### OpenSearch 튜닝
- [ ] `TASK-OS-025` 샤드/레플리카 튜닝 기준 수립
- [ ] `TASK-OS-026` refresh interval/merge 정책 튜닝
- [ ] `TASK-OS-027` 고카디널리티 필드 매핑 점검

### 신뢰성
- [ ] `TASK-OS-028` Snapshot 일일 백업 자동화
- [ ] `TASK-OS-029` 복구 리허설(runbook 포함)
- [ ] `TASK-OS-030` 디스크 watermark 대응 자동화

산출물:
- 운영 리스크 대응 자동화

---

## 6. Phase 5 (Week 9-10): 커스텀 웹 대시보드 (Phoenix 테마)

### 환경 기반 구성
- [ ] `TASK-DASH-001` `web/` 디렉토리 구조 초기화 (Phoenix 테마 적용)
- [ ] `TASK-DASH-002` Apache ECharts 통합 (Line, Pie, Sankey)
- [ ] `TASK-DASH-003` API 서버 정적 파일 서빙 설정 (`/web` 라우트)
- [ ] `TASK-DASH-004` WebSocket 실시간 스트림 클라이언트 연동

### 상단 필터 바 (Filter & Control Bar)
- [ ] `TASK-DASH-005` 수집 구간(Segment) 드롭다운 선택 UI
- [ ] `TASK-DASH-006` 기간 설정: 달력 날짜 선택 + 시/분 단위 시간 입력
- [ ] `TASK-DASH-007` 실시간 모니터링 토글 (체크박스 + 조회 주기 설정, 기본 1분)
- [ ] `TASK-DASH-008` '구간 설정' 팝업 버튼 배치
- [ ] `TASK-DASH-009` 'Location 설정' 팝업 버튼 배치

### 주요 위젯 (Main Widgets)
- [ ] `TASK-DASH-010` **System Traffic 위젯**: 1분 단위 Packet/Byte 선형 차트 (ECharts Line)
  - X축: 시간, Y축: Packets/Bytes 이중 축
  - 실시간 갱신 (WebSocket)
- [ ] `TASK-DASH-011` **Protocol Top N 위젯**: TCP/UDP/HTTP 등 점유율 파이 차트 (ECharts Pie)
  - 상위 N개 프로토콜 + 기타 합산
  - 필터 기간 연동
- [ ] `TASK-DASH-012` **Source IP Top N 위젯**: 상위 송신 IP 트래픽 추이 차트
- [ ] `TASK-DASH-013` **Destination IP Top N 위젯**: 상위 수신 IP 트래픽 추이 차트
- [ ] `TASK-DASH-014` **IP/Port 상세 테이블 위젯**:
  - 컬럼: IP, Port, Bytes, Packets, Domain(옵션), Application(옵션)
  - 정렬, 페이지네이션 지원
- [ ] `TASK-DASH-015` **Location Top N 위젯**: IP 대역(부서/건물) 별 트래픽 점유율 차트
  - Location 설정 기반 동적 그룹핑
- [ ] `TASK-DASH-016` **Top 5 Conversation 위젯**: Src IP ↔ Dst IP 흐름 Sankey 다이어그램 (ECharts Sankey)
  - 상위 5개 IP 쌍, Bytes/Packets 흐름 가시화

### 3단 그리드 레이아웃
- [ ] `TASK-DASH-017` 반응형 3단 그리드 CSS 레이아웃 구현
- [ ] `TASK-DASH-018` 위젯 배치: 상단(필터 바) / 중단(Traffic+Protocol+Conversation) / 하단(IP Table+Location)

### 설정 화면 (Configuration Popups)
- [ ] `TASK-DASH-019` **구간 설정 팝업** (Segment Setting):
  - 수집 구간 명칭 등록/수정/삭제
  - Collector IP 매핑 입력
  - API: `GET/POST/PUT/DELETE /api/v1/config/segments`
- [ ] `TASK-DASH-020` **Location 설정 팝업** (Location Setting):
  - IP 대역 입력: CIDR (예: 192.168.1.0/24) 또는 Range (예: 10.0.0.1-10.0.0.100)
  - 부서명(Department) + 건물명(Building) 입력
  - API: `GET/POST/PUT/DELETE /api/v1/config/locations`
  - 유효성 검증: CIDR/Range 포맷, 중복 대역 경고

### API 엔드포인트 (대시보드 전용)
- [ ] `TASK-DASH-021` `GET /api/v1/dashboard/traffic` — 시스템 트래픽 (1분 단위 집계)
- [ ] `TASK-DASH-022` `GET /api/v1/dashboard/protocols` — 프로토콜 점유율 Top N
- [ ] `TASK-DASH-023` `GET /api/v1/dashboard/top-talkers` — 상위 송신 IP
- [ ] `TASK-DASH-024` `GET /api/v1/dashboard/top-listeners` — 상위 수신 IP
- [ ] `TASK-DASH-025` `GET /api/v1/dashboard/ip-detail` — IP/Port 상세 테이블 (페이지네이션)
- [ ] `TASK-DASH-026` `GET /api/v1/dashboard/locations` — Location 그룹별 트래픽
- [ ] `TASK-DASH-027` `GET /api/v1/dashboard/conversations` — Top 5 Src-Dst IP 쌍
- [ ] `TASK-DASH-028` `GET /api/v1/config/segments` + CRUD — 구간 설정
- [ ] `TASK-DASH-029` `GET /api/v1/config/locations` + CRUD — Location 설정

산출물:
- Phoenix 테마 기반 3단 그리드 대시보드
- 7개 핵심 위젯 (Traffic, Protocol, Src/Dst IP, Location, Conversation)
- 구간/Location 설정 팝업 CRUD
- 실시간 WebSocket 갱신

---

## 7. Phase 6 (Week 9-10): 보안/권한/멀티테넌시

- [ ] `TASK-OS-031` TLS/mTLS 적용
- [ ] `TASK-OS-032` RBAC 및 인덱스 권한 분리
- [ ] `TASK-OS-033` API key/tenant 기반 조회 제어
- [ ] `TASK-OS-034` 감사 로그 및 접근 추적

산출물:
- 엔터프라이즈 운영 가능한 접근 통제 체계

---

## 8. Phase 7 (Week 11-12): 성능 검증 및 전환 완료

- [ ] `TASK-OS-035` 300k flows/sec 부하 검증
- [ ] `TASK-OS-036` 500k flows/sec 목표 검증
- [ ] `TASK-OS-037` dual-write 종료 판단 리포트
- [ ] `TASK-OS-038` ClickHouse/Prometheus 의존 코드 정리
- [ ] `TASK-OS-039` 대시보드 최종 E2E 검증 (모든 위젯, 설정 팝업)
- [ ] `TASK-OS-040` 문서/운영가이드 최종 업데이트

전환 완료 기준:
- [ ] OpenSearch 단일 경로에서 기능/성능/비용 기준 충족
- [ ] 복구 테스트 통과
- [ ] 운영 대시보드/알림 체계 검증 완료
- [ ] 대시보드 전 위젯 실 데이터 연동 확인

---

## 8. 사전 설계 체크리스트

- [ ] 일일 유입량(GB/day) 산정
- [ ] 보관 기간(raw/agg/alerts) 확정
- [ ] 샤드/레플리카 초기값 확정
- [ ] JVM heap/OS 커널 파라미터 확정
- [ ] Snapshot 저장소 및 RPO/RTO 목표 확정
- [ ] 무료/유료 경계(관리형 서비스 사용 여부) 확정

---

## 9. 위험요소 및 대응

1. 인덱스 폭증
- 대응: ISM 강제, 월간/일간 인덱스 전략, alias 표준화

2. ingest 병목
- 대응: bulk 크기/worker 수 조정, ingest/query 노드 분리

3. 쿼리 지연
- 대응: 집계 인덱스 우선 조회, raw 직접 조회 제한

4. 비용 상승
- 대응: raw 보관 단축, warm/cold tier 적용

---

## 9. OpenSearch 운영/테스트 태스크

### 운영 필수 태스크
- [ ] `TASK-OS-OP-001` 인덱스 템플릿/ISM 정책 적용 자동화 스크립트 작성
- [ ] `TASK-OS-OP-002` 샤드/레플리카/디스크 상태 주기 점검 및 알림 연동
- [ ] `TASK-OS-OP-003` Snapshot(백업) 자동화 및 복구 리허설
- [ ] `TASK-OS-OP-004` 보안 설정(TLS, 계정, RBAC) 적용 및 점검
- [ ] `TASK-OS-OP-005` 운영 로그/Slowlog 주기 점검 및 분석

### 필수 테스트 항목
- [ ] 신규 인덱스 생성 시 템플릿/ISM 정책 자동 적용 여부
- [ ] 정책 변경 시 기존 인덱스에 수동 적용 테스트
- [ ] 샤드/레플리카 개수 변경 후 데이터 무결성 확인
- [ ] Bulk API 적재 정상 동작 (2k~5k 배치)
- [ ] 멱등성 키(flow_id) 기반 중복 제어
- [ ] 주요 쿼리(API) 응답 속도 < 1s (p95)
- [ ] Aggregation 쿼리(Top N, 기간별) 정확성
- [ ] Snapshot 자동화 및 수동 복구 테스트
- [ ] 복구 후 데이터/인덱스 무결성 검증
- [ ] TLS 적용 후 API 정상 동작
- [ ] 계정/권한별 접근 제어 테스트
- [ ] API Key 인증 테스트
- [ ] 디스크/Heap/GC/샤드 상태 모니터링
- [ ] 장애/지연 발생 시 알림 연동

### 분석/대시보드용 필수 API
- [ ] `/api/v1/dashboard/traffic` : 1분 단위 트래픽 집계
- [ ] `/api/v1/dashboard/protocols` : 프로토콜별 점유율
- [ ] `/api/v1/dashboard/top-talkers` : 상위 송신 IP
- [ ] `/api/v1/dashboard/top-listeners` : 상위 수신 IP
- [ ] `/api/v1/dashboard/ip-detail` : IP/Port 상세 테이블
- [ ] `/api/v1/dashboard/locations` : Location별 트래픽
- [ ] `/api/v1/dashboard/conversations` : Top 5 IP 쌍
- [ ] `/api/v1/config/segments` : 구간(Collector) 목록/설정
- [ ] `/api/v1/config/locations` : Location(CIDR/Range) 목록/설정

> 상세 쿼리/설정 예시는 `docs/opensearch-operation-guide.md` 참고
