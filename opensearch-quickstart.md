# OpenSearch 퀵 스타트 가이드

## 1. 개요
- 본 문서는 TMS Collector 프로젝트에서 OpenSearch를 빠르게 설치, 초기화, 운영하는 방법을 안내합니다.
- 운영 환경: Docker Compose, 단일 노드/클러스터, 기본 보안 설정 포함

---

## 2. 설치 및 기동

### 2.1 Docker Compose 예시
```yaml
version: '3.8'
services:
  opensearch:
    image: opensearchproject/opensearch:2.13.0
    container_name: opensearch
    environment:
      - discovery.type=single-node
      - plugins.security.disabled=true
      - bootstrap.memory_lock=true
      - OPENSEARCH_JAVA_OPTS=-Xms2g -Xmx2g
    ulimits:
      memlock:
        soft: -1
        hard: -1
    ports:
      - 9200:9200
      - 9600:9600
    volumes:
      - opensearch-data:/usr/share/opensearch/data
  dashboards:
    image: opensearchproject/opensearch-dashboards:2.13.0
    container_name: dashboards
    ports:
      - 5601:5601
    environment:
      - OPENSEARCH_HOSTS=["http://opensearch:9200"]
    depends_on:
      - opensearch
volumes:
  opensearch-data:
```

### 2.2 기동 명령
```bash
docker compose up -d
```
- OpenSearch: http://localhost:9200
- Dashboards: http://localhost:5601

---

## 3. 인덱스/템플릿/ISM 정책 초기화

### 3.1 인덱스 템플릿 등록
```bash
curl -X PUT http://localhost:9200/_index_template/netflow-raw-template \
  -H 'Content-Type: application/json' \
  -d @migrations/opensearch/001_index_template_raw.json
```

### 3.2 ISM 정책 등록
```bash
curl -X PUT http://localhost:9200/_plugins/_ism/policies/netflow-raw-policy \
  -H 'Content-Type: application/json' \
  -d @migrations/opensearch/004_ism_policy.json
```

### 3.3 인덱스 생성 예시
```bash
curl -X PUT http://localhost:9200/netflow-raw-2026.05.22
```

---

## 4. 필수 설정
- JVM Heap: 데이터량에 따라 -Xms/-Xmx 조정 (기본 2g)
- ulimits: memlock 무제한 권장
- 보안: 운영 환경에서는 security plugin 활성화, 기본 계정/비밀번호 변경
- Snapshot: S3/NFS 등 외부 저장소 연동 권장

---

## 5. 운영 주요 명령어
- 상태 확인: `curl http://localhost:9200/_cluster/health?pretty`
- 인덱스 목록: `curl http://localhost:9200/_cat/indices?v`
- 템플릿 목록: `curl http://localhost:9200/_cat/templates?v`
- ISM 정책 목록: `curl http://localhost:9200/_plugins/_ism/policies`
- 샤드 상태: `curl http://localhost:9200/_cat/shards?v`
- 노드 정보: `curl http://localhost:9200/_cat/nodes?v`

---

## 6. 참고
- 공식 문서: https://opensearch.org/docs/latest/
- Dashboards: https://opensearch.org/docs/latest/dashboards/
- ISM: https://opensearch.org/docs/latest/im-plugin/ism/

---

# OpenSearch 운영 체크리스트

- [ ] 인덱스 템플릿/ISM 정책 적용 여부 확인
- [ ] 샤드/레플리카 개수 적정성 점검
- [ ] 디스크 사용량/Watermark 모니터링
- [ ] Heap/GC 모니터링 (Dashboards/Prometheus)
- [ ] Snapshot 주기적 백업 및 복구 테스트
- [ ] API 응답 지연/에러율 모니터링
- [ ] 보안 설정(계정, TLS, RBAC) 적용
- [ ] 운영 로그/Slowlog 주기 점검
