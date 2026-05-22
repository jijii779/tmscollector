# Feature Specification: tmscollector — TMS 네트워크 데이터 수집 데몬

**Feature Branch**: `001-tms-collector`

**Created**: 2026-05-22

**Status**: Draft

---

## 개요

tmscollector는 XpertViewer3 통합 네트워크 관리 시스템(NMS)의 수집 노드(Data Collector) 역할을 하는 Go 기반 경량 데몬이다.
네트워크 장비에서 실시간 성능 데이터, 장애 이벤트, 구성 정보를 다중 프로토콜로 수집하고, 1차 정규화 및 분류를 수행한 후 RabbitMQ를 통해 관리서버로 비동기 전달한다.
기존 C# 기반 수집 데몬(XV2)을 Go(Goroutine 동시성 모델)로 전면 재작성하여 경량화, 고성능, 크로스 플랫폼 운영을 달성한다.

**확정 기술 스택**: Go 1.22+ (수집 백엔드) · RabbitMQ 3.12+ (메시지 큐) · OpenSearch 2.x (저장/분석) · HTML/JS/CSS Phoenix 테마 (대시보드)

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 — 멀티 프로토콜 동시 수집 및 RabbitMQ 전송 (Priority: P1)

운영자는 수백~수만 대의 네트워크 장비로부터 SNMP, ICMP, Syslog, Trap 등 다양한 프로토콜로 성능·장애 데이터를 끊김 없이 수집하고, 수집 즉시 RabbitMQ로 관리서버에 전달되어야 한다.

**Why this priority**: 수집과 전송은 tmscollector의 핵심 존재 이유다. 이 기능 없이는 어떤 하위 기능도 의미가 없다.

**Independent Test**: SNMP 폴링 설정이 완료된 테스트 장비 1대를 대상으로 데몬을 실행하고, RabbitMQ 큐에 `application/json` Content-Type의 JSON 메시지가 도달하는지 확인함으로써 단독 검증 가능하다.

**Acceptance Scenarios**:

1. **Given** 장비 IP와 SNMP 커뮤니티가 설정된 수집 설정 파일이 존재하고, **When** 데몬을 시작하면, **Then** 지정된 수집 주기마다 SNMP 폴링이 실행되고 결과 메시지가 JSON(payload format: JSON, Content-Type: `application/json`)으로 RabbitMQ `tms.device.performance` 익스체인지에 발행된다.
2. **Given** 여러 장비(SNMP, ICMP, Syslog, Trap)가 동시에 데이터를 전송하는 상황에서, **When** 데몬이 동작 중이면, **Then** 각 프로토콜의 데이터가 병렬로 수집되고 누락 없이 큐에 적재된다.
3. **Given** RabbitMQ 연결이 일시적으로 단절된 경우, **When** 연결이 복구되면, **Then** 단절 기간 동안 수집된 데이터가 Go channel 기반 in-memory 큐에 최대 10,000건까지 보관되며 oldest-first drop 정책을 적용한 뒤 순서대로 재전송된다.

---

### User Story 2 — 1차 정규화 및 상태 분류 (Priority: P2)

수집된 원시 데이터는 공통 포맷으로 변환되고, 설정된 임계치를 기준으로 정상/경고/장애 상태로 분류되어야 한다. 운영자는 관리서버에서 항상 정제된 데이터만 처리하게 된다.

**Why this priority**: 원시 데이터를 그대로 전송하면 관리서버 부하가 증가하고, 이상 탐지 정확도도 낮아진다. 정규화와 분류는 수집 다음으로 중요한 단계다.

**Independent Test**: Mock 장비에서 수집한 원시 SNMP 응답을 입력으로 넣고, 출력 메시지의 상태 필드(normal/warning/fault)와 공통 포맷 구조를 검증한다.

**Acceptance Scenarios**:

1. **Given** CPU 사용률 임계치가 80%(경고)/90%(장애)로 설정되어 있고, **When** 수집된 CPU 값이 85%이면, **Then** 상태 필드가 `warning`으로 분류된 메시지가 RabbitMQ에 발행된다.
2. **Given** sFlow 수집 설정에 샘플링 비율(예: 1/1000)이 정의된 경우, **When** sFlow 패킷을 수신하면, **Then** 샘플링 비율을 반영해 실제 트래픽 양으로 보정된 값이 메시지에 포함된다.
3. **Given** 서로 다른 프로토콜(SNMP, gNMI, Telemetry)로 수집된 데이터가 있을 때, **When** 정규화를 거치면, **Then** 모든 메시지가 동일한 공통 포맷(장치 ID, 타임스탬프, 메트릭명, 값, 단위, 상태)을 갖는다.

---

### User Story 3 — 관리서버 REST API를 통한 원격 제어 (Priority: P3)

관리서버 운영자는 xv3 관리서버(XVNM-3.0.2) 연동 기준의 HTTP/JSON REST API를 통해 실행 중인 수집 데몬의 수집 주기, 임계치, 대상 장비 목록을 재시작 없이 동적으로 변경할 수 있어야 한다.

**Why this priority**: 운영 중 파라미터 변경 능력은 안정적 운영에 필요하지만, 수집·정규화 기능이 먼저 작동해야 의미가 있다.

**Independent Test**: xv3 관리서버(XVNM-3.0.2) 호환 HTTP/JSON REST API 엔드포인트에 수집 주기 변경 요청을 보내고, 이후 실제 수집 간격이 변경된 것을 타임스탬프 비교로 확인한다.

**Acceptance Scenarios**:

1. **Given** 데몬이 실행 중이고, **When** xv3 관리서버(XVNM-3.0.2)가 특정 장비의 수집 주기를 60초→30초로 변경하는 HTTP/JSON REST 요청을 전송하면, **Then** 해당 장비에 대한 다음 수집이 30초 주기로 실행된다.
2. **Given** 관리서버가 신규 장비 추가 명령을 전송하면, **When** 수집 데몬이 명령을 수신하면, **Then** 재시작 없이 해당 장비가 수집 대상에 추가되고 다음 주기부터 데이터가 수집된다.
3. **Given** 잘못된 임계치 값(음수)이 포함된 변경 요청이 오면, **When** 데몬이 수신하면, **Then** 변경을 거부하고 오류 코드와 설명을 포함한 응답을 반환하며 기존 설정을 유지한다.

---

### User Story 4 — 로컬 In-memory 버퍼링 및 오프라인 내성 (Priority: P4)

네트워크 단절 또는 관리서버 장애 상황에서도 수집 데이터가 즉시 소실되지 않도록 Go channel 기반 in-memory 큐에 임시 저장하고, 연결 복구 후 자동 재전송해야 한다. SQLite 의존성은 두지 않는다.

**Why this priority**: 데이터 손실 없는 수집은 운영 신뢰성의 근간이다. 연결 불안정 환경에서 특히 중요하다.

**Independent Test**: RabbitMQ를 의도적으로 중단한 상태에서 데몬을 실행하고 데이터가 Go channel 기반 in-memory 큐에 적재되는지 확인한 후, RabbitMQ 재시작 후 자동 재전송 여부와 최대 10,000건 초과 시 oldest-first drop 동작을 검증한다.

**Acceptance Scenarios**:

1. **Given** RabbitMQ 연결이 끊긴 상태에서, **When** 수집 주기가 도래하면, **Then** 수집 데이터가 Go channel 기반 in-memory 큐에 저장되고 경고 로그가 기록된다.
2. **Given** in-memory 큐에 미전송 데이터가 쌓여 있는 상태에서, **When** RabbitMQ 연결이 복구되면, **Then** 적재된 순서대로 자동 재전송되고 전송 완료된 항목은 큐에서 제거된다.
3. **Given** in-memory 큐에 미전송 데이터가 10,000건까지 쌓인 상태에서, **When** 새 데이터가 들어오면, **Then** 가장 오래된 메시지부터 삭제(oldest-first drop)하고 최신 메시지를 큐에 유지한다.

---

### User Story 5 — 그레이스풀 셧다운 및 운영 관측성 (Priority: P5)

운영자는 데몬을 중단할 때 진행 중인 수집·전송 작업이 완전히 완료된 후 종료되는 것을 보장받아야 하고, 운영 관측성은 OpenSearch system-metrics 인덱스에 JSON 이벤트로 적재하여 구현한다. Prometheus/Grafana는 사용하지 않는다.

**Why this priority**: 운영 가시성과 안전한 셧다운은 장기 운영 안정성에 필수지만, 핵심 수집 기능보다는 후순위다.

**Independent Test**: SIGTERM 신호를 보낸 후 5초 이내에 프로세스가 종료되고, 그 시점까지 수집 완료된 모든 메시지가 큐에 전달되었는지 확인한다.

**Acceptance Scenarios**:

1. **Given** 데몬이 데이터 전송 중일 때, **When** SIGTERM 신호를 수신하면, **Then** 진행 중인 메시지 전송을 완료한 후 5초 이내에 종료된다.
2. **Given** 데몬이 실행 중일 때, **When** 운영 지표 수집 주기가 도래하면, **Then** 수집 처리량(messages/sec), 에러율, 큐 지연, 프로토콜별 수집 카운트가 OpenSearch system-metrics 인덱스에 JSON 이벤트로 적재되며, 커스텀 웹 대시보드(Phoenix 테마)를 통해 실시간 조회 가능하다.
3. **Given** `LOG_FORMAT=json` 환경변수가 설정된 경우, **When** 이벤트가 발생하면, **Then** 모든 로그가 구조화 JSON 형식으로 출력되고 각 항목에 머신-리더블 오류 코드가 포함된다.

---

### Edge Cases

- 장비가 SNMP 타임아웃을 반복할 때 재시도 횟수와 백오프 전략은 TBD이다.
- sFlow 샘플링 비율이 0 또는 비정상 값으로 전달된 경우 보정 로직은 TBD이다.
- RabbitMQ 백프레셔 발생 시 수집 루프가 블록되지 않도록 Go channel 기반 in-memory 큐(최대 10,000 메시지, oldest-first drop)와 비동기 전송 워커로 흐름 제어를 수행한다.
- 동일 장비로부터 동일 타임스탬프의 중복 메시지 처리 정책은 TBD이다.
- 설정 파일 부재 또는 파싱 실패 시 시작/복구 정책은 TBD이다.
- 오프라인 버퍼는 영속 저장소가 아닌 in-memory 큐를 사용하므로 프로세스 재시작 이후 잔여 데이터 유지 전략은 TBD이다.

---

## Requirements *(mandatory)*

### Functional Requirements

**수집 엔진**

- **FR-001**: 시스템은 SNMP v1/v2c/v3, gNMI, Streaming Telemetry, ICMP, Telnet/SSH, Syslog, SNMP Trap 프로토콜을 동시에 수집할 수 있어야 한다.
- **FR-002**: 시스템은 장비별, 지표별로 수집 주기와 임계치를 독립적으로 설정하고 동적으로 변경할 수 있어야 한다.
- **FR-003**: 시스템은 수집 데이터를 공통 포맷(장치 ID, 타임스탬프, 메트릭명, 값, 단위, 프로토콜 출처)으로 정규화해야 한다.
- **FR-004**: 시스템은 수집 즉시 설정된 임계치와 비교하여 `normal`, `warning`, `fault` 상태로 분류해야 한다.
- **FR-005**: 시스템은 sFlow 데이터의 샘플링 비율을 수집 설정에서 읽어 실제 트래픽 양으로 자동 보정해야 한다.
- **FR-006**: 시스템은 NetFlow 데이터를 세션 단위로 집계해야 한다.

**메시지 전송 (RabbitMQ)**

- **FR-007**: 시스템은 정규화된 데이터를 JSON 직렬화(payload format: JSON, Content-Type: `application/json`)하여 RabbitMQ AMQP 채널을 통해 비동기로 관리서버에 전송해야 한다.
- **FR-008**: RabbitMQ 익스체인지/큐 이름은 `<domain>.<entity>.<event>` 패턴(예: `tms.device.performance`, `tms.device.fault`)을 따라야 하며, 해당 라우팅으로 전달되는 메시지 페이로드는 JSON이고 메시지 Content-Type은 `application/json`이어야 한다.
- **FR-009**: 시스템은 RabbitMQ 연결 단절 시 자동 재연결을 시도하고, 단절 기간 동안 발생한 데이터를 Go channel 기반 in-memory 로컬 버퍼에 보관해야 한다.
- **FR-010**: 시스템은 RabbitMQ 백프레셔 상황에서 수집 루프를 차단하지 않도록 최대 10,000 메시지 크기의 비동기 in-memory 큐 기반 전송 처리를 해야 하며, 큐 포화 시 oldest-first drop 정책을 적용해야 한다.

**원격 제어 (REST API)**

- **FR-011**: 시스템은 xv3 관리서버(XVNM-3.0.2) 연동 기준의 HTTP/JSON REST API로부터 수집 주기, 임계치, 대상 장비 목록 변경 명령을 수신하고 재시작 없이 적용해야 한다.
- **FR-012**: 시스템은 잘못된 제어 명령(유효성 검증 실패)에 대해 HTTP 상태 코드, 머신-리더블 오류 코드, 사람이 읽을 수 있는 설명을 포함한 JSON 응답을 반환해야 한다.

**로컬 버퍼링**

- **FR-013**: 시스템은 수집 메시지를 로컬 SQLite 없이 Go channel 기반 in-memory 큐에 임시 저장하고, RabbitMQ 네트워크 단절 시에도 연결 복구 전까지 버퍼링해야 한다.
- **FR-014**: 시스템은 in-memory 큐 버퍼 크기를 최대 10,000 메시지로 제한하고, 한계 도달 시 가장 오래된 메시지부터 삭제(oldest-first drop)해야 한다.
- **FR-015**: 수집 데이터는 RabbitMQ를 통해 처리 후 OpenSearch에 저장된다. InfluxDB는 사용하지 않는다.

**운영 및 관측성**

- **FR-016**: 시스템은 SIGTERM 수신 후 진행 중인 메시지 전송을 완료하고 5초 이내에 그레이스풀 셧다운해야 한다.
- **FR-017**: 시스템은 수집 처리량, 에러율, 프로토콜별 카운터, 큐 상태를 OpenSearch `netflow-system-metrics-{yyyy.MM.dd}` 인덱스에 주기적으로 JSON 이벤트로 적재해야 한다.
- **FR-018**: 시스템은 `LOG_FORMAT` 환경 변수에 따라 프로덕션 모드에서는 구조화 JSON 로그, 개발 모드에서는 key=value 사람-읽기 형식 로그를 출력해야 한다.
- **FR-018a**: 운영 관측성 스택은 OpenSearch system-metrics 인덱스 기반으로 확정한다. Prometheus/Grafana는 사용하지 않으며, 메트릭은 JSON 이벤트로 OpenSearch에 직접 적재한다.
- **FR-019**: 시스템은 단일 바이너리로 빌드되어 Linux(amd64/arm64)와 Windows에서 동일하게 배포·실행되어야 한다.

**설정 관리**

- **FR-020**: 시스템 설정은 TOML 형식의 단일 설정 파일을 기본으로 하며, 환경 변수가 설정 파일 값보다 우선 적용되어야 한다.

---

### Key Entities

- **CollectorConfig**: 수집 데몬 전체 설정 — RabbitMQ 연결 정보, REST API 수신 포트, in-memory 버퍼 크기(기본 10,000), OpenSearch 연결/인덱스 설정, 로그 포맷, system-metrics 적재 주기
- **DeviceTarget**: 개별 수집 대상 장비 — 장비 ID, IP 주소, 프로토콜 유형, SNMP 버전·커뮤니티·OID 목록, gNMI 경로, 수집 주기, 임계치 맵
- **RawMetric**: 수집 직후 정규화 전 원시 데이터 — 수신 시각, 출처 IP, 프로토콜, 원시 페이로드
- **NormalizedMetric**: 1차 정규화 완료 메시지 — 장치 ID, 타임스탬프, 메트릭명, 값, 단위, 상태(normal/warning/fault), 프로토콜 출처, 샘플링 보정 여부, JSON 직렬화 대상 페이로드
- **BufferedMessage**: Go channel 기반 in-memory 큐에 적재된 미전송 메시지 — JSON 직렬화된 정규화 메시지 페이로드, 생성 시각, 재전송 시도 횟수, 상태(pending/sending/sent/dropped)
- **ControlCommand**: 관리서버(XVNM-3.0.2)에서 HTTP/JSON REST API로 수신한 제어 명령 — 명령 유형(add-device/remove-device/update-threshold/update-interval), 대상 장비 ID, 파라미터 맵, 요청 ID
- **CollectorMetrics**: 운영 관측성 지표 — 프로토콜별 수집 카운트, 큐 지연(p50/p99), 에러율, 활성 장비 수, in-memory 버퍼 크기, OpenSearch `netflow-system-metrics` 인덱스에 JSON 이벤트로 주기 적재

---

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 단일 수집 인스턴스(4 vCPU / 8 GB RAM)에서 초당 10,000 메시지 이상의 처리량을 60초 연속으로 유지한다.
- **SC-002**: 수집 데이터의 RabbitMQ 발행까지 p99 종단간 지연이 50ms 이하이다.
- **SC-003**: 정상 처리량 기준 데몬의 메모리 상주 크기(RSS)가 256 MB를 초과하지 않는다.
- **SC-004**: SIGTERM 수신 후 5초 이내에 모든 인-플라이트 메시지가 전송되고 프로세스가 종료된다.
- **SC-005**: RabbitMQ 단절 상태에서 수집된 메시지는 최대 10,000건까지 in-memory 큐에 보관되며, 버퍼 한도 내 메시지의 연결 복구 후 재전송 누락률이 0%이다.
- **SC-006**: 지원하는 모든 수집 프로토콜(SNMP v1/v2c/v3, gNMI, Telemetry, ICMP, Syslog, Trap)에 대한 단위·통합 테스트 라인 커버리지가 80% 이상이다.
- **SC-007**: 제어 명령의 잘못된 파라미터에 대해 100% 유효성 검증 오류 응답이 반환되며 기존 설정이 변경되지 않는다.
- **SC-008**: 운영자가 커스텀 웹 대시보드(Phoenix 테마)를 통해 수집 처리량, 에러율, 큐 상태를 실시간으로 확인할 수 있으며, OpenSearch system-metrics 인덱스를 통한 API 조회도 가능하다.

---

## Assumptions

- 관리서버(XVNM-3.0.2)와의 원격 제어 인터페이스는 HTTP/JSON REST API를 사용하며, 본 spec은 수집 데몬의 수신(consumer) 측 동작만 다룬다.
- RabbitMQ 브로커는 관리서버 측에서 운영되며, tmscollector는 클라이언트(Publisher)로만 동작하고 메시지 페이로드는 JSON(Content-Type: `application/json`)으로 전송한다.
- 네트워크 장비의 SNMP OID 맵, gNMI 경로 목록은 설정 파일 또는 관리서버 제어 명령으로 주입되며, 데몬 자체에 하드코딩하지 않는다.
- 수집 데이터는 RabbitMQ → Processor → OpenSearch 경로로 저장된다. InfluxDB는 사용하지 않는다.
- 대시보드는 Go API 서버가 서빙하는 HTML/JS/CSS 정적 파일 기반이며, Apache ECharts로 차트를 렌더링하고 Phoenix 테마를 적용한다.
- 무선 인프라(AP/Controller) Telemetry 수집은 Enterprise Edition 전용이며, 본 spec의 MVP 범위에는 포함하지 않는다.
- XV2 마이그레이션 도구는 별도 프로젝트 범위로, 본 spec에서는 다루지 않는다.
- 수집 대상 장비 인증 정보(SNMP 커뮤니티 문자열, SSH 자격증명 등)의 암호화 저장 방식은 운영 환경 보안 정책에 따라 별도 결정된다.
- Linux amd64 / arm64가 1차 지원 플랫폼이며, Windows 지원은 동등 수준이나 성능 기준 측정의 기준 환경은 Linux이다.
