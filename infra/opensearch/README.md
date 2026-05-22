# OpenSearch Docker 설치 및 운영 가이드

## 개요

이 가이드는 Docker를 사용하여 OpenSearch 2.x를 로컬 환경에 설치하고, 접속 테스트까지 수행하는 전체 과정을 단계별로 설명합니다.

- **OpenSearch 버전**: 2.19.2
- **구성**: Single-node + Dashboards
- **인증**: TLS 활성화 (기본 내장 인증서)

---

## 사전 요구사항

### 1. Docker 및 Docker Compose 설치

```bash
# Docker 설치 스크립트 실행
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# 현재 사용자를 docker 그룹에 추가 (sudo 없이 사용)
sudo usermod -aG docker $USER

# 변경 사항 적용 (로그아웃 후 재로그인 또는 아래 명령 실행)
newgrp docker

# 설치 확인
docker --version
docker compose version
```

### 2. vm.max_map_count 확인 및 설정

OpenSearch는 최소 262144 이상 요구합니다.

```bash
# 현재 값 확인
cat /proc/sys/vm/max_map_count

# 임시 설정 (재부팅 시 초기화)
sudo sysctl -w vm.max_map_count=262144

# 영구 설정 (재부팅 후에도 유지)
echo 'vm.max_map_count=262144' | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### 3. 포트 사용 여부 확인

```bash
# 9200, 9600, 5601 포트가 사용 중인지 확인
ss -tlnp | grep -E '9200|9600|5601'
```

---

## 설치 절차

### 1. 프로젝트 디렉터리 이동

```bash
cd /home/xpert/work/tmscollector/infra/opensearch
```

### 2. 환경 변수 파일 확인 (.env)

```bash
cat .env
# OPENSEARCH_INITIAL_ADMIN_PASSWORD=Xp3rt@0p3nS3arch#
```

> ⚠️ 비밀번호 규칙: 영문 대문자, 소문자, 숫자, 특수문자 각 1자 이상 포함.  
> OpenSearch는 내부적으로 zxcvbn 강도 검사를 사용하므로 단순 패턴(Admin1234! 등)은 거부됩니다.

### 3. 컨테이너 실행

```bash
# 백그라운드로 실행
docker compose up -d

# 로그 확인 (실시간)
docker compose logs -f

# 특정 서비스 로그만 확인
docker compose logs -f opensearch-node1
```

### 4. 컨테이너 상태 확인

```bash
docker compose ps
docker ps -a
```

---

## 접속 테스트

### 1. OpenSearch REST API 테스트

```bash
# 클러스터 상태 확인 (HTTPS, 자체 서명 인증서이므로 -k 옵션 사용)
curl -sk https://localhost:9200 \
  -u admin:Xp3rt@0p3nS3arch# | python3 -m json.tool

# 클러스터 헬스 확인
curl -sk https://localhost:9200/_cluster/health \
  -u admin:Xp3rt@0p3nS3arch# | python3 -m json.tool

# 노드 정보 확인
curl -sk https://localhost:9200/_cat/nodes?v \
  -u admin:Xp3rt@0p3nS3arch#
```

기대 응답 예시:
```json
{
  "name": "opensearch-node1",
  "cluster_name": "opensearch-cluster",
  "version": {
    "number": "2.19.2",
    ...
  },
  "tagline": "The OpenSearch Project: https://opensearch.org/"
}
```

### 2. 인덱스 CRUD 테스트

```bash
# 인덱스 생성
curl -sk -X PUT https://localhost:9200/test-index \
  -u admin:Xp3rt@0p3nS3arch# \
  -H "Content-Type: application/json" \
  -d '{"settings": {"number_of_shards": 1, "number_of_replicas": 0}}'

# 문서 삽입
curl -sk -X POST https://localhost:9200/test-index/_doc \
  -u admin:Xp3rt@0p3nS3arch# \
  -H "Content-Type: application/json" \
  -d '{"device_id": "router-01", "metric": "cpu_usage", "value": 72.5, "status": "warning"}'

# 문서 검색
curl -sk -X GET https://localhost:9200/test-index/_search \
  -u admin:Xp3rt@0p3nS3arch# \
  -H "Content-Type: application/json" \
  -d '{"query": {"match_all": {}}}' | python3 -m json.tool

# 인덱스 삭제
curl -sk -X DELETE https://localhost:9200/test-index \
  -u admin:Xp3rt@0p3nS3arch#
```

### 3. OpenSearch Dashboards 접속

브라우저에서 접속:
```
http://localhost:5601
```

- **아이디**: `admin`
- **비밀번호**: `Admin1234!`

---

## Go 테스트 프로그램 실행

```bash
cd /home/xpert/work/tmscollector/infra/opensearch/test

# 의존성 설치
go mod tidy

# 테스트 실행
go run main.go
```

---

## 운영 명령어

### 서비스 관리

```bash
# 시작
docker compose up -d

# 중지 (데이터 유지)
docker compose stop

# 중지 + 컨테이너 삭제 (데이터 유지)
docker compose down

# 중지 + 컨테이너 + 볼륨 삭제 (데이터 초기화 ⚠️)
docker compose down -v

# 재시작
docker compose restart
```

### 모니터링

```bash
# 컨테이너 리소스 사용량
docker stats opensearch-node1 opensearch-dashboards

# OpenSearch 로그
docker logs -f opensearch-node1

# 클러스터 헬스 (green/yellow/red)
curl -sk https://localhost:9200/_cluster/health?pretty -u admin:Xp3rt@0p3nS3arch#

# 인덱스 목록
curl -sk https://localhost:9200/_cat/indices?v -u admin:Xp3rt@0p3nS3arch#

# 노드 상태
curl -sk https://localhost:9200/_cat/nodes?v -u admin:Xp3rt@0p3nS3arch#
```

### 데이터 백업

```bash
# Docker 볼륨 위치 확인
docker volume inspect opensearch_opensearch-data1

# 볼륨 백업 (tar 아카이브)
docker run --rm \
  -v opensearch_opensearch-data1:/data \
  -v $(pwd):/backup \
  alpine tar czf /backup/opensearch-backup-$(date +%Y%m%d).tar.gz -C /data .
```

---

## 트러블슈팅

### 컨테이너가 시작되지 않는 경우

```bash
# 로그 확인
docker logs opensearch-node1 2>&1 | tail -50

# vm.max_map_count 오류 시
sudo sysctl -w vm.max_map_count=262144
```

### 포트 충돌 오류

```bash
# 사용 중인 포트 확인
sudo ss -tlnp | grep -E '9200|5601'

# 충돌 프로세스 확인
sudo lsof -i :9200
```

### 비밀번호 변경

```bash
# .env 파일에서 비밀번호 수정 후 재생성
docker compose down
# .env 파일 수정
docker compose up -d
```

### 인증서 오류 (curl)

자체 서명 인증서이므로 `-k` 또는 `--insecure` 옵션을 사용합니다:
```bash
curl -sk https://localhost:9200 -u admin:Admin1234!
```

---

## 디렉터리 구조

```
infra/opensearch/
├── docker-compose.yml    # 컨테이너 구성
├── .env                  # 환경 변수 (비밀번호 등)
├── README.md             # 이 문서
└── test/
    ├── go.mod
    ├── go.sum
    └── main.go           # Go 접속 테스트 프로그램
```

---

## 참고

- [OpenSearch 공식 문서](https://opensearch.org/docs/latest/)
- [OpenSearch Docker 설치 가이드](https://opensearch.org/docs/latest/install-and-configure/install-opensearch/docker/)
- [OpenSearch REST API 레퍼런스](https://opensearch.org/docs/latest/api-reference/)
