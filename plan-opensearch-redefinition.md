# TMS Plan 재정의안 (Prometheus 제거 + OpenSearch 중심)

작성일: 2026-05-22  
상태: Draft (v3 재정의 검토안)

---

## 1. 변경 배경

기존 계획은 ClickHouse(주 저장소) + Prometheus(운영 메트릭) + Grafana(시각화) 조합이었다.  
이번 재정의안은 아래를 전제로 한다.

- Prometheus 제거
- 저장소를 OpenSearch로 통합
- 별도 웹 구축(커스텀 UI/대시보드) 전제

핵심 목표는 인프라 단순화(저장/검색/대시보드/알림 통합)와 운영 복잡도 감소다.

---

## 2. 아키텍처 재정의 (요약)

### 기존
- Receiver -> Processor -> Exporter -> ClickHouse
- Analyzer -> RabbitMQ alerts
- Prometheus/Grafana 별도 운영

### 변경
- Receiver -> Processor -> Exporter -> OpenSearch
- Analyzer -> RabbitMQ alerts + OpenSearch alerts index 저장
- 운영 지표는 Prometheus 대신 OpenSearch 인덱스로 수집/조회

### 권장 구성 컴포넌트
1. RabbitMQ (수집 파이프라인)
2. OpenSearch Cluster (Hot/Warm)
3. OpenSearch Dashboards 또는 커스텀 웹
4. Snapshot Repository (S3/NFS)

---

## 3. DB 재정의: ClickHouse -> OpenSearch

### 인덱스 모델 권장
1. `netflow-raw-YYYY.MM.DD`
2. `netflow-agg-1m-YYYY.MM`
3. `netflow-agg-5m-YYYY.MM`
4. `netflow-agg-1h-YYYY.MM`
5. `netflow-alerts-YYYY.MM`
6. `netflow-metadata-ip`
7. `netflow-system-metrics-YYYY.MM.DD` (Prometheus 대체 운영지표)

### 매핑 설계 원칙
- IP 필드: `ip`
- 포트/프로토콜/ASN: `integer` 또는 `long`
- bytes/packets: `long`
- timestamp: `date`
- message/details: `keyword + text` 듀얼 필드
- 고카디널리티 필드(src_ip, dst_ip, flow_id)는 `doc_values`/샤드 수를 고려해 설계

### 보관 정책(ISM)
- raw: 7~14일
- agg-1m: 30~90일
- agg-5m: 90~180일
- agg-1h: 365일+
- alerts: 365일+

---

## 4. 분석 기능에서 DB가 대체하는 역할

OpenSearch 전환 시 일부 분석 기능은 애플리케이션 로직이 아니라 DB 기능으로 이동 가능하다.

### 대체 가능한 영역
1. 집계/Top N
- Terms aggregation, Date histogram, Composite aggregation으로 대체

2. 시계열 롤업
- ingest 시점 다중 인덱스 적재 또는 Transform/배치 작업으로 1m/5m/1h 생성

3. 이상 탐지 보조
- 기본 임계치 탐지는 Analyzer 유지
- 통계 기반 이상 탐지(이동평균/편차)는 OpenSearch 쿼리 + 스케줄러로 일부 대체 가능

4. 알림 연계
- Alert index 기반 룰 트리거로 웹훅 연계 가능

### 애플리케이션에서 유지할 영역
1. 실시간 DDoS/SYN/PortScan 판단 로직
2. sFlow 샘플링 보정
3. 프로토콜 디코드/정규화
4. 큐 ACK/재시도/멱등 제어

---

## 5. 무료/유료 정리

### OpenSearch 자체
- OpenSearch: 오픈소스(무료)
- OpenSearch Dashboards: 오픈소스(무료)
- Alerting/Index Management/Transform 계열 플러그인: 기본 제공 범위 내 무료

### 비용이 발생하는 항목
1. 인프라 비용
- VM/스토리지/NVMe/백업 저장소

2. 관리형 서비스 비용
- AWS OpenSearch Service 등 사용 시 노드/스토리지/트래픽 과금

3. 상용 지원 비용(선택)
- 엔터프라이즈 서포트 계약 시 별도 비용

### 주의
- OpenSearch와 Elastic(상용 라이선스 포함 가능) 생태계는 라이선스/기능 정책이 다르므로, 도입 전 제품군을 명확히 분리해 검토한다.

---

## 6. 사전 설계 단계 필수 고려사항

### 6.1 데이터/쿼리 모델
1. 조회 시나리오 우선 정의
- 실시간 대시보드, Top N, 포렌식, 장기 트렌드

2. 인덱스 전략
- 일/월 단위 인덱스 분리
- alias(`netflow-raw-current`) 적용

3. 샤드/레플리카 설계
- 과샤딩 방지(작은 인덱스 다수 생성 금지)
- 초기 권장: 일 인덱스당 primary 1~3, replica 1

### 6.2 성능/용량
1. 디스크 산정
- 일일 입력량 x 인덱싱 오버헤드(1.5~3.0) x 보관일수 x (replica+1) x 여유(1.2)

2. JVM/OS 튜닝
- heap: RAM의 50%, 최대 31GB
- `vm.max_map_count`, 파일 디스크립터, 스왑 정책 사전 점검

3. 쓰기/조회 분리
- ingest 노드와 query 노드 역할 분리 검토(중대형 이상)

### 6.3 안정성/보안
1. ISM/ILM 정책 자동화
2. Snapshot 주기(일 1회 이상) + 복구 리허설
3. TLS, RBAC, Index-level 권한
4. 멀티테넌시 필요 시 인덱스 네이밍/권한 체계 선설계

### 6.4 운영 방식
1. 장애 시나리오
- 노드 손실, 디스크 watermark 초과, 큐 적체

2. 백프레셔 정책
- RabbitMQ prefetch/consumer autoscaling

3. 릴리즈 전략
- dual-write(기존 DB + OpenSearch) -> 검증 -> 단일화

---

## 7. 로드맵 재정의 (요약)

### Phase 1 (2주)
- OpenSearch 클러스터/템플릿/ISM 기본 구축
- Exporter의 OpenSearch bulk writer 구현
- raw/alerts 인덱스 적재 검증

### Phase 2 (2주)
- 1m/5m/1h 집계 인덱스 생성 파이프라인 구현
- Top N/시간범위 API를 OpenSearch DSL 기반으로 전환

### Phase 3 (2주)
- 시스템 메트릭 인덱스 설계(`netflow-system-metrics-*`)
- Prometheus 의존 제거 및 대체 대시보드 구성

### Phase 4 (2주)
- Alert rule/웹훅 체계 정리
- 용량/샤드 튜닝, 장애 복구 리허설

---

## 8. 리스크 및 대응

1. 고카디널리티 필드로 인한 메모리 압박
- 대응: 매핑 최적화, 불필요 필드 색인 제외, 샤드 축소

2. 대량 ingest 시 merge 부하
- 대응: bulk size 튜닝, refresh interval 조정, 노드 역할 분리

3. 분석 정확도 저하 우려
- 대응: 실시간 탐지 로직은 Analyzer 유지, DB는 보조 집계 중심으로 사용

4. 비용 급증
- 대응: ISM 강제, warm/cold 티어, 보존기간 분리(raw 짧게, agg 길게)

---

## 9. 최종 권고

1. Prometheus를 즉시 완전 제거하지 말고, 1단계로 OpenSearch 지표 인덱스와 병행 검증
2. 운영 안정성 확인 후 Prometheus를 단계적 종료
3. 분석 엔진은 유지하고, DB 집계 기능은 보조 역할로 점진 확대
4. 의사결정 게이트(성능/비용/운영 난이도)를 Phase 종료 조건에 명시

---

## 10. 의사결정 체크리스트

- [ ] OpenSearch 단일 저장소 전략 승인
- [ ] raw/agg/alerts 보관 정책 승인
- [ ] 샤드/레플리카 초기값 승인
- [ ] 메트릭 대체 방식(시스템 인덱스) 승인
- [ ] 무료/유료 경계(관리형 서비스 사용 여부) 승인
- [ ] dual-write 검증 기간(최소 2주) 확정
- [ ] Prometheus 종료 기준 확정

---

## 11. 비교 의견: ClickHouse vs OpenSearch (분석 기능 영향도)

본 섹션은 분석 기능 중심의 의사결정 의견을 기록한다.

### 11.1 분석 기능 영향도 비교

| 분석 항목 | ClickHouse | OpenSearch | 영향도 평가 |
|---|---|---|---|
| 실시간 규칙 탐지 (DDoS/Scan/SYN) | 애플리케이션 엔진 중심, DB는 보조 | 애플리케이션 엔진 + 인덱스 조회 결합 용이 | 낮음 |
| 1m/5m/1h 집계 성능 | 대용량 집계에 강함 | 가능하나 샤드/매핑 설계 민감 | 높음 |
| 장기 트렌드/리포트 | 성능/비용 효율 우수 | 장기 보관 시 비용 증가 가능 | 높음 |
| 포렌식/탐색형 검색 | 가능하지만 검색 UX 한계 | 검색/필터/탐색형 분석 강점 | 높음 |
| Top N/국가/ASN/앱 분석 | 매우 우수 | 우수 | 중간 |
| 운영 난이도 | 집계 중심 운영 단순 | 인덱스/샤드/ISM 운영 난이도 존재 | 중간 |

### 11.2 핵심 의견

1. 실시간 탐지 정확도는 DB보다 Analyzer 로직 품질의 영향이 더 크다.
2. 집계/장기 보관 분석은 ClickHouse가 일반적으로 유리하다.
3. 검색형 분석/탐색형 UX는 OpenSearch가 일반적으로 유리하다.
4. OpenSearch 단일화 시, raw 보관 단축 + agg 보관 연장 정책이 필수다.

### 11.3 데몬 중심 분석(DB 기능 최소화) 가능성 의견

결론: 가능하나 범위를 구분해야 한다.

1. 가능한 영역 (높은 실현 가능성)
- 실시간 규칙 탐지(DDoS/Port Scan/SYN Flood)
- 스트림 기반 통계 탐지(EWMA, z-score, threshold)
- 저지연 알림 생성

2. 비용이 큰 영역 (플랫폼 재구현 필요)
- 자유 검색/탐색형 쿼리
- 다차원 drill-down
- 장기 보관 데이터의 고성능 집계 조회

3. 성능/정확도 관점 의견
- 탐지 성능(지연시간)은 데몬 엔진이 동등 이상 가능
- 분석 정확도는 지연 도착 데이터, 중복 제거, 재처리 일관성 설계가 핵심
- 분석 플랫폼 완성도(운영 편의 포함)는 DB/검색엔진 활용이 유리

### 11.4 권고안

1. Analyzer는 실시간 탐지 엔진으로 유지/고도화
2. OpenSearch는 검색/집계/장기조회 및 운영 대시보드에 집중
3. 완전 데몬화는 PoC로 성능 검증 후 제한적으로 적용
