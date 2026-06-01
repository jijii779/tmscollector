# OpenSearch 운영 가이드 (TMS Collector)

## 1. 주요 운영 시나리오

### 1.1 인덱스/템플릿/정책 관리
- 인덱스 템플릿/ISM 정책은 `migrations/opensearch/` 내 json 파일로 관리
- 신규 인덱스 생성 시 템플릿/정책 자동 적용 확인
- 정책 변경 시 롤링 적용 필요 (기존 인덱스에 수동 적용)

### 1.2 샤드/레플리카/디스크 관리
- 샤드 개수: 일간 인덱스 기준 1~3개 권장 (데이터량에 따라 조정)
- 레플리카: 운영 환경 1개 이상, dev는 0개 가능
- 디스크 사용량 80% 이상 시 경고/확장 필요

### 1.3 백업/복구 (Snapshot)
- S3/NFS 등 외부 저장소 연동
- 정책 기반 자동 스냅샷 (일 1회 이상)
- 복구 테스트: 신규 클러스터/인덱스에 복원 검증

### 1.4 모니터링/알림
- 클러스터 상태: Dashboards, _cluster/health, _cat APIs
- 주요 지표: 인덱스 크기, 샤드 상태, 노드 상태, GC/Heap, API 응답시간
- 장애 알림: Slack/Webhook 연동 권장

### 1.5 보안/계정 관리
- 운영 환경: Security plugin 활성화, TLS 적용, 기본 계정 비활성화
- RBAC: 인덱스별/역할별 권한 분리
- API Key 발급 및 주기적 교체

---

## 2. 필수 테스트 항목

### 2.1 인덱스/정책
- [ ] 신규 인덱스 생성 시 템플릿/ISM 정책 자동 적용 여부
- [ ] 정책 변경 시 기존 인덱스에 수동 적용 테스트
- [ ] 샤드/레플리카 개수 변경 후 데이터 무결성 확인

### 2.2 데이터 적재/조회
- [ ] Bulk API 적재 정상 동작 (2k~5k 배치)
- [ ] 멱등성 키(flow_id) 기반 중복 제어
- [ ] 주요 쿼리(API) 응답 속도 < 1s (p95)
- [ ] Aggregation 쿼리(Top N, 기간별) 정확성

### 2.3 백업/복구
- [ ] Snapshot 자동화 및 수동 복구 테스트
- [ ] 복구 후 데이터/인덱스 무결성 검증

### 2.4 보안
- [ ] TLS 적용 후 API 정상 동작
- [ ] 계정/권한별 접근 제어 테스트
- [ ] API Key 인증 테스트

### 2.5 운영/모니터링
- [ ] 디스크/Heap/GC/샤드 상태 모니터링
- [ ] 장애/지연 발생 시 알림 연동

---

## 3. 분석/대시보드용 필수 API 및 설정

### 3.1 주요 API 목록 (분석/대시보드)
- `GET /api/v1/dashboard/traffic` : 1분 단위 트래픽 집계 (Line Chart)
- `GET /api/v1/dashboard/protocols` : 프로토콜별 점유율 (Pie Chart)
- `GET /api/v1/dashboard/top-talkers` : 상위 송신 IP (Bar/Line)
- `GET /api/v1/dashboard/top-listeners` : 상위 수신 IP (Bar/Line)
- `GET /api/v1/dashboard/ip-detail` : IP/Port 상세 테이블 (Table)
- `GET /api/v1/dashboard/locations` : Location별 트래픽 (Bar)
- `GET /api/v1/dashboard/conversations` : Top 5 IP 쌍 (Sankey)
- `GET /api/v1/config/segments` : 구간(Collector) 목록/설정
- `GET /api/v1/config/locations` : Location(CIDR/Range) 목록/설정

### 3.2 OpenSearch 쿼리 예시 (집계)
- 1분 단위 트래픽:
```json
{
  "size": 0,
  "query": {"range": {"timestamp": {"gte": "now-1h", "lte": "now"}}},
  "aggs": {
    "by_minute": {
      "date_histogram": {
        "field": "timestamp",
        "fixed_interval": "1m"
      },
      "aggs": {
        "bytes_sum": {"sum": {"field": "bytes"}},
        "packets_sum": {"sum": {"field": "packets"}}
      }
    }
  }
}
```
- Top N 송신 IP:
```json
{
  "size": 0,
  "aggs": {
    "top_src": {
      "terms": {"field": "src_ip", "size": 10},
      "aggs": {"bytes_sum": {"sum": {"field": "bytes"}}}
    }
  }
}
```

### 3.3 필수 설정 방법
- 인덱스 템플릿: `migrations/opensearch/001_index_template_raw.json` 참고
- ISM 정책: `migrations/opensearch/004_ism_policy.json` 참고
- API 서버: OpenSearch endpoint, 인덱스 prefix, 인증 정보 환경변수로 관리
- 대시보드: API 엔드포인트 및 WebSocket 주소 환경설정 (config.js)

---

## 4. 참고
- OpenSearch 공식: https://opensearch.org/docs/latest/
- ISM 정책: https://opensearch.org/docs/latest/im-plugin/ism/
- 운영 FAQ: https://opensearch.org/docs/latest/faq/
- Windows 11 설치/설정 가이드: ./opensearch-windows11-install-setup-guide.md
