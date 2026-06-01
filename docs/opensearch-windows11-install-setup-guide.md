# OpenSearch Windows 11 설치 및 설정 가이드 (TMS Collector)

## 1. 목적

본 문서는 Windows 11 환경에서 OpenSearch를 설치하고 초기 운영 설정을 완료하기 위한 절차를 제공한다.

- 대상: 개발/검증/PoC 환경
- 운영 권장: Docker Desktop + WSL2
- 대안: Windows ZIP(비-Docker) 설치

## 2. 설치 방식 선택

### 2.1 권장 방식 (A)

- Docker Desktop + WSL2 기반 설치
- 장점: 버전 관리/재기동/초기화가 용이하고 환경 재현성이 높음

### 2.2 대안 방식 (B)

- Windows ZIP 직접 설치 (Docker 미사용)
- 장점: Docker 없이 단일 호스트에서 빠르게 검증 가능

## 3. 사전 점검 (공통)

1. Windows 11 최신 업데이트 적용
2. 포트 사용 가능 여부 확인
   - 9200 (OpenSearch API)
   - 5601 (Dashboards)
   - 9300 (node transport)
3. 설치 경로에 공백 없는 경로 사용 권장
   - 예: C:\opensearch\opensearch-3.6.0
4. 관리자 권한 PowerShell 준비

## 4. 방식 A: Docker Desktop + WSL2 설치 절차

### 4.1 WSL2 및 Docker 준비

1. PowerShell(관리자)에서 WSL 설치
   - wsl --install
2. 재부팅 후 Docker Desktop 설치
3. Docker Desktop 실행 후 WSL2 통합 활성화
4. Docker Desktop 메모리 4GB 이상 설정

### 4.2 vm.max_map_count 설정 (WSL)

PowerShell에서 다음 실행:

1. wsl -d docker-desktop
2. sysctl -w vm.max_map_count=262144

참고: 재시작 후 재적용이 필요한지 환경별 확인 필요

### 4.3 docker-compose 파일 준비

작업 폴더 예시:

- C:\tms\opensearch\docker-compose.yml
- C:\tms\opensearch\.env

.env 예시:

- OPENSEARCH_INITIAL_ADMIN_PASSWORD=강한비밀번호

docker-compose.yml 핵심 설정:

1. OpenSearch와 Dashboards 버전 동일 계열 사용
2. OPENSEARCH_JAVA_OPTS는 -Xms/-Xmx 동일 값으로 설정
3. 개발 환경이 아닌 경우 Security plugin 비활성화 지양

### 4.4 실행/검증

1. docker compose up -d
2. docker compose ps
3. API 확인
   - curl -k -u admin:<비밀번호> https://localhost:9200
4. Dashboards 접속
   - http://localhost:5601

## 5. 방식 B: Windows ZIP 설치 절차 (비-Docker)

### 5.1 다운로드/압축 해제

1. OpenSearch Windows ZIP 다운로드
2. 공백 없는 경로에 압축 해제
   - 예: C:\opensearch\opensearch-3.6.0

### 5.2 초기 비밀번호 설정 (2.12+ 필수)

PowerShell 또는 cmd에서 OpenSearch 루트로 이동 후 실행:

1. set OPENSEARCH_INITIAL_ADMIN_PASSWORD=<강한비밀번호>
2. .\opensearch-windows-install.bat

### 5.3 기본 설정 파일 수정

파일: config\opensearch.yml

1. 단일 노드 테스트
   - discovery.type: single-node
2. 외부 접속 필요 시
   - network.host: 0.0.0.0
3. Security plugin 비활성화 테스트가 필요하면 개발 환경에서만 제한적으로 사용
   - plugins.security.disabled: true

파일: config\jvm.options

1. 호스트 메모리의 약 50%로 설정
   - -Xms4g
   - -Xmx4g

### 5.4 JDK 경로 설정

환경 변수 설정:

1. OPENSEARCH_JAVA_HOME=C:\opensearch\opensearch-3.6.0\jdk
2. 적용 후 새 터미널에서 실행
   - .\bin\opensearch.bat

### 5.5 실행/검증

1. HTTPS API 확인 (Security 활성 시)
   - curl.exe -X GET https://localhost:9200 -u "admin:<비밀번호>" --insecure
2. HTTP API 확인 (Security 비활성 시)
   - curl.exe -X GET http://localhost:9200
3. 플러그인 확인
   - curl.exe -X GET https://localhost:9200/_cat/plugins?v -u "admin:<비밀번호>" --insecure

## 6. 초기 운영 설정 권장

### 6.1 보안

1. 데모 인증서/기본 계정 상태로 운영 금지
2. 자체 TLS 인증서 적용
3. 계정/역할(RBAC) 분리

### 6.2 인덱스/수명주기

1. 인덱스 템플릿 사전 등록
2. ISM 정책 적용
3. 스냅샷 저장소(S3/NFS/Azure) 연동

### 6.3 문자셋/한글

1. 데이터 파이프라인 전 구간 UTF-8 통일
2. CP949/ANSI 혼용 금지
3. 한글 분석 필요 시 analysis-nori 적용 검토

### 6.4 성능

1. 인덱스 목적에 맞게 샤드/레플리카 최소 설계
2. 디스크 워터마크 모니터링
3. 운영 지표 모니터링
   - heap, gc, latency, shard state

## 7. 테스트 체크리스트

- [ ] OpenSearch API 응답 정상 (9200)
- [ ] Dashboards 접속 정상 (5601)
- [ ] 인증/권한 동작 확인
- [ ] 인덱스 생성/문서 적재/조회/삭제 확인
- [ ] 템플릿/ISM 정책 적용 확인
- [ ] 백업/복구 시나리오 1회 이상 점검

## 8. 트러블슈팅

### 8.1 OpenSearch가 시작되지 않음

1. 설치 경로 공백 여부 확인
2. 비밀번호 강도 부족 여부 확인 (2.12+)
3. JVM 메모리 과다 설정 여부 확인
4. 로그 확인
   - logs 디렉터리 또는 docker compose logs

### 8.2 접속 실패

1. 방화벽/백신 예외 확인
2. HTTP/HTTPS 혼용 여부 확인
3. Security plugin 활성/비활성 상태와 요청 URL 일치 확인

### 8.3 Windows 플러그인 이슈

- Performance Analyzer는 Windows에서 미지원

## 9. 참고

- OpenSearch Install: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/index/
- Windows Install: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/windows/
- Docker Install: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/docker/
- OS Compatibility: https://docs.opensearch.org/latest/install-and-configure/os-comp/
