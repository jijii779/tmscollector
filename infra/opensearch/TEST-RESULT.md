# OpenSearch Docker 설치 테스트 결과 보고서

**작성일**: 2026-05-22  
**작성자**: 자동 생성 (GitHub Copilot)  
**환경**: WSL2 / Ubuntu on Linux 6.6.114 (amd64)

---

## 1. 설치 환경

| 항목 | 값 |
|---|---|
| OS | Linux 6.6.114.1-microsoft-standard-WSL2 amd64 |
| Docker | 29.5.2 |
| Docker Compose | v5.1.4 |
| OpenSearch | 2.19.2 |
| OpenSearch Dashboards | 2.19.2 |
| 설치 방식 | Docker Compose (single-node) |
| 설치 디렉터리 | `infra/opensearch/` |

### 시스템 리소스

| 항목 | 값 |
|---|---|
| 총 메모리 | 15 GiB |
| 사용 가능 메모리 (설치 전) | 12 GiB |
| 디스크 여유 공간 | 952 GB |
| vm.max_map_count | 1,048,576 ✅ (OpenSearch 최소 요구: 262,144) |

---

## 2. 설치 과정 및 이슈

### 2-1. 첫 번째 시도 (실패)

**원인**: 비밀번호 강도 검증 실패

OpenSearch 2.12.0부터 초기 admin 비밀번호에 대해 [zxcvbn](https://lowe.github.io/tryzxcvbn) 라이브러리 기반의 강도 검사가 적용됩니다.

```
Password Admin1234! failed validation: "Weak password".
Please re-try with a minimum 8 character password and must contain at least one
uppercase letter, one lowercase letter, one digit, and one special character that is strong.
```

**해결**: 예측 불가능한 문자 조합으로 비밀번호 변경 → `Xp3rt@0p3nS3arch#`

> ⚠️ **주의**: `Admin1234!`, `Password1!` 같이 사전에 등록된 패턴은 거부됩니다.

### 2-2. 두 번째 시도 (성공)

```
[+] up 4/4
 ✔ Network opensearch_opensearch-net    Created
 ✔ Volume  opensearch_opensearch-data1  Created
 ✔ Container opensearch-node1          Healthy   (16.3s)
 ✔ Container opensearch-dashboards     Started   (16.4s)
```

---

## 3. 컨테이너 실행 상태

테스트 시각: **2026-05-22 16:26 KST**

| 컨테이너 | 이미지 | 상태 | 포트 |
|---|---|---|---|
| `opensearch-node1` | opensearch:2.19.2 | **Up (healthy)** | 9200, 9300, 9600, 9650 |
| `opensearch-dashboards` | opensearch-dashboards:2.19.2 | **Up** | 5601 |

### 리소스 사용량

| 컨테이너 | CPU | 메모리 | 메모리 % |
|---|---|---|---|
| opensearch-node1 | 0.90% | 1.073 GiB / 15.38 GiB | 6.98% |
| opensearch-dashboards | 0.05% | 194.9 MiB / 15.38 GiB | 1.24% |

---

## 4. 클러스터 정보

```json
{
    "name": "opensearch-node1",
    "cluster_name": "opensearch-cluster",
    "cluster_uuid": "obf_cPtiQAyf0pd76VSB0A",
    "version": {
        "distribution": "opensearch",
        "number": "2.19.2",
        "build_type": "tar",
        "build_hash": "e0ba5eebfa3f060fc76e4e2b5b61193a19470d4f",
        "build_date": "2025-04-29T20:06:33.471315233Z",
        "lucene_version": "9.12.1",
        "minimum_wire_compatibility_version": "7.10.0",
        "minimum_index_compatibility_version": "7.0.0"
    },
    "tagline": "The OpenSearch Project: https://opensearch.org/"
}
```

### 클러스터 헬스

```json
{
    "cluster_name": "opensearch-cluster",
    "status": "yellow",
    "timed_out": false,
    "number_of_nodes": 1,
    "number_of_data_nodes": 1,
    "discovered_cluster_manager": true,
    "active_primary_shards": 10,
    "active_shards": 10,
    "relocating_shards": 0,
    "initializing_shards": 0,
    "unassigned_shards": 1,
    "active_shards_percent_as_number": 90.9090909090909
}
```

> ℹ️ **상태가 YELLOW인 이유**: Single-node 구성에서는 replica 샤드를 배치할 다른 노드가 없어 항상 YELLOW입니다. 데이터 손실·기능 이상은 없으며 정상입니다.

### 노드 상태

```
ip         heap.percent ram.percent cpu load_1m load_5m load_15m node.role  cluster_manager name
172.18.0.2           55          57   2    0.14    0.24     0.18 dimr       *               opensearch-node1
```

---

## 5. 자동화 테스트 결과

**테스트 파일**: `infra/opensearch/test/main.py`  
**실행 명령**: `python3 main.py`  
**실행 시각**: 2026-05-22 16:26 KST

### 테스트 상세

| # | 테스트 항목 | 결과 | 비고 |
|---|---|---|---|
| 1 | 클러스터 기본 정보 | ✅ PASS | 버전 2.19.2, 클러스터명 확인 |
| 2 | 클러스터 헬스 | ✅ PASS | YELLOW (single-node 정상) |
| 3 | 인덱스 생성 | ✅ PASS | 매핑(keyword/float/date) 포함 |
| 4 | 문서 삽입 및 검색 | ✅ PASS | 5문서 삽입, 조건검색, 집계 |
| 5 | 인덱스 목록 조회 | ✅ PASS | 사용자 인덱스 3개 확인 |
| 6 | 테스트 인덱스 정리 | ✅ PASS | 삭제 완료 |

**최종 결과: 6/6 통과 (100%)**

### 테스트 4 상세 — 문서 검색 결과

삽입한 샘플 문서:

| device_id | metric | value | status | protocol |
|---|---|---|---|---|
| router-01 | cpu_usage | 85.2 | warning | snmp |
| router-01 | mem_usage | 42.0 | normal | snmp |
| switch-02 | cpu_usage | 95.1 | fault | snmp |
| switch-02 | if_in_bps | 1024.0 | normal | gnmi |
| ap-03 | signal_dbm | -72.0 | warning | icmp |

**조건 검색** (`status=warning`): 2건
- `router-01 / cpu_usage = 85.2`
- `ap-03 / signal_dbm = -72.0`

**장비별 집계** (평균값):
- `router-01`: 63.60
- `switch-02`: 559.55
- `ap-03`: -72.00

---

## 6. 접속 정보 요약

| 항목 | 값 |
|---|---|
| REST API | `https://localhost:9200` |
| Dashboards UI | `http://localhost:5601` |
| 계정 | `admin` |
| 비밀번호 | `.env` 파일 참조 (`Xp3rt@0p3nS3arch#`) |
| 인증서 | 자체 서명 (curl 사용 시 `-k` 옵션 필요) |

---

## 7. 결론

Docker를 이용한 OpenSearch 2.19.2 설치가 정상적으로 완료되었습니다.

- REST API 응답 정상
- 인덱스 CRUD 및 집계 쿼리 정상 동작
- OpenSearch Dashboards UI 접속 가능
- 데이터 볼륨(`opensearch_opensearch-data1`) 영구 보존 설정 완료
