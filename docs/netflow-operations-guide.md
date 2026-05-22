# NetFlow 운영 가이드 (요약)

작성일: 2026-05-22  
목적: 최근 논의한 NetFlow 운영/아키텍처 의사결정 내용을 실무 기준으로 정리

적용 기준:
- 재정의 계획: `docs/plan-opensearch-redefinition.md`
- 실행 태스크: `TASKS-opensearch.md`
- 본 문서는 OpenSearch 중심(v3 draft) 운영 기준을 우선 적용한다.

---

## 1. 메타데이터 수집 가능 범위

### 결론
- ASN: 수집/Enrichment 가능
- Geo: 수집/Enrichment 가능
- Application: 가능하나 현재는 포트 기반 분류 중심

### 주의사항
- Application 분류 정확도는 포트 기반 규칙에 의존
- DPI 미적용 환경에서는 암호화 트래픽, 비표준 포트 사용 시 정확도 저하 가능

---

## 2. Python 기반 구현의 Go 전환 가능성

### 결론
- 전체 전환 가능
- 권장 방식은 빅뱅 전환이 아닌 단계적 이관

### 권장 전환 순서
1. Receiver (수집)
2. Processor (디코드/정규화)
3. Exporter (저장/집계)
4. API/Analyzer

### 전환 원칙
- 기능 동일성 테스트를 먼저 작성
- RabbitMQ 라우팅 키 기준으로 Python/Go 병행 운영
- 트래픽을 점진적으로 Go 경로로 이관
- 성능/정확도 기준 충족 후 Python 경로 종료

---

## 3. 안정적인 Go NetFlow 수집 라이브러리

### 권장
- Cloudflare goflow v3

### 이유
- NetFlow v5/v9, IPFIX, sFlow 지원 범위가 넓음
- 운영 사례가 많고 Go 기반 수집기 구현에 적합
- 템플릿 기반 프로토콜(v9/IPFIX) 처리 구조와 잘 맞음

### 운영 체크포인트
- v9/IPFIX 템플릿 캐시 만료/갱신 전략
- sFlow 샘플링 보정
- 큐 백프레셔(prefetch, worker 수, ACK 전략)
- DLQ 및 재처리 정책

---

## 4. OpenSearch 사용 시 권장 사양 (대략)

아래 표는 기존 수집 규모 기준을 OpenSearch 인덱싱/복제본 오버헤드를 반영해 상향한 권장치이다.

| 구분 | 수집 대상 규모 | 권장 사양 (CPU / Memory / Disk) | 비고 |
|---|---|---|---|
| 소규모 | 장비 100대 미만, 인스턴스 1,000개 미만 | 8 Core / 32GB RAM / 500GB SSD | 운영은 단일 노드보다 2노드+스냅샷 권장 |
| 중규모 | 장비 100~500대, 인스턴스 1,000~5,000개 | 16 Core / 64GB RAM / 1~2TB NVMe SSD | 3노드 클러스터 권장 |
| 대규모 | 장비 500대 이상, 인스턴스 5,000개 이상 | 32 Core 이상 / 128GB+ RAM / 4TB+ NVMe SSD (RAID 10) | 3 마스터 + 3 데이터 이상 권장 |
| 네트워크 | 공통 | 10Gbps 권장 (최소 1Gbps) | 지연 5ms 이하 권장 |
| OS | 공통 | Ubuntu 24.04 LTS 권장 (RHEL/Rocky 8, 9 가능) | Linux 권장 |

### OpenSearch 운영 기준
- JVM Heap: 노드 메모리의 약 50%, 최대 31GB 권장
- Replica: 운영 환경 replica 1 이상
- 디스크 워터마크: 70/80/90 기준 운영
- ILM: Hot/Warm/Cold 정책 필수
- 운영 지표 저장: `netflow-system-metrics-*` 인덱스 권장 (Prometheus 대체)

### 용량 산정 공식 (대략)
- 필요 디스크 = 일일 원본 로그량 x 인덱싱 오버헤드(1.5~3.0) x 보관일수 x (replica+1) x 1.2(여유)

---

## 5. NetFlow 데이터 보관 베스트 프랙티스

### 핵심 원칙
- 원본은 짧게, 집계는 길게

### 일반적인 보관 모델
1. 수집 버퍼/큐: 수분~수시간
2. 원본 Flow: 7~30일
3. 1분/5분 집계: 90일 전후
4. 1시간 집계: 1년 전후
5. 보안 이벤트/알람: 컴플라이언스 기준에 맞춰 1년 이상

### 권장 저장 계층
- Hot: 최근 데이터, 빠른 SSD
- Warm: 중기 보관, 비용 최적화
- Cold/Archive: 장기 보관, 스냅샷/오브젝트 스토리지

### 자동화 권장
- 파티셔닝 + TTL 자동 삭제
- ILM 자동 티어 이동
- 정기 스냅샷 및 복구 리허설

---

## 6. 빠른 시작 정책 예시

초기 운영에서 바로 적용 가능한 보수적 권장안:

- 원본 Flow: 14일
- 1분 집계: 90일
- 1시간 집계: 365일
- 알람/이벤트: 365일 이상
- 스냅샷: 일 1회
- 디스크 여유: 20~30% 유지

이 정책은 트래픽 증가율과 컴플라이언스 요구에 따라 분기별 재평가한다.

---

## 7. 모니터링 정책 (Prometheus 제거 기준)

### 기본 원칙
- 시스템 운영 지표는 OpenSearch 인덱스로 수집/조회한다.
- 알림과 운영 대시보드는 커스텀 웹 또는 OpenSearch Dashboards를 사용한다.

### 권장 시스템 지표 인덱스
- `netflow-system-metrics-YYYY.MM.DD`

### 최소 수집 필드
- timestamp
- component (receiver/processor/exporter/analyzer/api)
- flows_received_total
- flows_processed_total
- decode_errors_total
- queue_lag
- pipeline_latency_ms

### 운영 주의사항
- 메트릭도 보관 정책을 분리(raw보다 짧거나 동일하게 운영)
- 고카디널리티 라벨 남용 금지(노드/프로토콜 외 과도한 태그 제한)
- 메트릭 인덱스 급증 방지를 위해 batch insert + rollover 정책 적용

---

## 8. 분석 기능 비교 요약 (ClickHouse vs OpenSearch)

### 핵심 비교
1. 실시간 규칙 탐지 정확도는 DB보다 Analyzer 로직 품질 영향이 큼
2. 대용량 집계/장기 리포트는 ClickHouse가 일반적으로 유리
3. 검색/탐색형 분석 UX는 OpenSearch가 일반적으로 유리
4. OpenSearch 단일화 시 raw 보관 단축 + agg 보관 연장 전략이 필수

### 데몬 중심 분석(완전 자체 엔진) 의견
1. 가능: DDoS/Port Scan/SYN Flood 같은 실시간 규칙 탐지
2. 가능: 스트림 기반 통계 탐지(EWMA, z-score, threshold)
3. 부담 큼: 자유 검색, 다차원 drill-down, 장기 고성능 조회
4. 결론: 탐지 엔진은 데몬이 동등 이상 가능하나, 분석 플랫폼 완성도는 DB/검색엔진 활용이 유리

### 권고안
1. Analyzer는 실시간 탐지 엔진으로 유지/고도화
2. OpenSearch는 검색/집계/장기조회와 운영 대시보드에 집중
3. 완전 데몬화는 PoC로 성능/정확도 검증 후 제한적으로 적용