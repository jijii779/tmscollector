# OpenSearch Windows 설치/운영 가이드

## 1. 목적

본 문서는 Windows 환경에 OpenSearch를 설치할 때 필요한 기본 권장사항, 호환/지원 범위, 문자셋(인코딩) 기준을 정의한다.

- 대상: TMS Collector 운영/개발 담당자
- 기준: OpenSearch 공식 문서(2026-05-26 확인)

## 2. 설치 방식 권장

### 2.1 권장 배포 방식

1. 운영/스테이징: Docker Desktop + WSL2 기반 배포 권장
2. 단일 서버 PoC/개발: Windows ZIP 배포 가능

### 2.2 Windows ZIP 배포 시 주의사항

1. 압축 해제 경로에 공백 사용 금지
2. OpenSearch 2.12+는 초기 관리자 비밀번호 필수 지정
3. 기본 데모 보안 설정(기본 인증서/기본 계정)은 운영 환경에서 사용 금지

## 3. 지원 및 호환성

### 3.1 OS 지원

- OpenSearch 공식 테스트 OS 목록에 Windows Server 2019 포함
- Linux 계열(Rocky/Alma/Amazon Linux/Ubuntu LTS) 중심 운영이 일반적이며, Windows는 Docker/WSL2 방식 권장

### 3.2 플러그인 호환

- Windows에서 Performance Analyzer 플러그인 미지원
- 그 외 주요 플러그인은 일반적으로 사용 가능하나, 실제 운영 전 사전 검증 필수

### 3.3 버전 호환 정책

1. OpenSearch와 OpenSearch Dashboards 버전은 동일 계열(메이저/마이너)로 맞춘다.
2. Docker 이미지는 latest 대신 명시 버전 태그 사용(예: 3.6.0)
3. 클러스터 노드 간 버전 혼합 운영은 업그레이드 절차 외 금지

### 3.4 Java 호환 정책

- OpenSearch 2.12+: Java 11, 17, 21 지원
- OpenSearch 3.2+: Java 21 중심
- OpenSearch 번들 JDK 또는 OPENSEARCH_JAVA_HOME 명시 사용

## 4. Windows 필수 설정

### 4.1 Docker Desktop 리소스

- 메모리 최소 4GB 이상
- 운영 환경은 데이터량 기준으로 추가 증설

### 4.2 WSL 커널 파라미터

OpenSearch 구동 전 아래 값을 설정한다.

```bash
wsl -d docker-desktop
sysctl -w vm.max_map_count=262144
```

### 4.3 네트워크 포트 기준

- 9200: OpenSearch REST API
- 5601: OpenSearch Dashboards
- 9300: 노드 간 통신
- 9600: Performance Analyzer(Windows 미지원 플러그인 고려)

## 5. 메모리/성능 권장

1. JVM 힙은 시스템 메모리의 약 50%로 시작
2. -Xms와 -Xmx를 동일 값으로 설정
3. 운영 시 스왑 최소화 및 디스크 워터마크 모니터링 필수
4. 네트워크 스토리지보다 로컬 SSD 기반 데이터 디렉터리 권장

## 6. 보안 권장

1. OpenSearch 2.12+ 비밀번호 강도 정책 준수(길이/복잡도/엔트로피)
2. 운영 환경에서 TLS 인증서는 자체 발급본으로 교체
3. 기본 admin 계정 고정 사용 금지, 역할 기반 권한(RBAC) 분리
4. 외부 노출 시 9200/5601 접근제어(방화벽, VPN, LB) 적용

## 7. 문자셋(인코딩) 표준

### 7.1 기본 원칙

- 전 구간 UTF-8 통일
  - 수집기 입력 데이터
  - API 요청/응답(JSON)
  - OpenSearch 색인 문서
  - 대시보드 렌더링

### 7.2 Windows 환경 주의사항

1. CP949/ANSI와 UTF-8 혼용 금지
2. 로그/CSV/JSON 파일 저장 시 UTF-8(가능하면 BOM 없음) 권장
3. PowerShell/배치 스크립트로 생성하는 데이터 파일 인코딩 사전 확인

### 7.3 한글 검색 품질 권장

1. 한글 형태소 분석이 필요하면 analysis-nori 적용
2. 다국어 정규화/정렬 품질이 필요하면 analysis-icu 추가 검토
3. 인덱스 템플릿에 analyzer를 명시하고 운영 중 임의 변경 금지

## 8. 매뉴얼 반영용 정책 문구

아래 항목은 운영 표준 문구로 그대로 사용 가능하다.

### 8.1 버전/호환/문자셋 표준

- 기본 권장 검색엔진: OpenSearch 3.6.0 이상 (권장)
- 기본 권장 구성: OpenSearch 3.6.0+ / OpenSearch Dashboards 3.6.0+ (동일 버전 계열)
- 호환 지원: OpenSearch 3.x 계열 내 동일 메이저/마이너 조합 우선 적용
- 문자셋: UTF-8 (JSON 기반), CP949/ANSI 혼용 금지
- 한글 분석기: analysis-nori 권장, 다국어 정규화 필요 시 analysis-icu 추가 적용

1. 문자 인코딩은 시스템 전 구간에서 UTF-8로 표준화한다.
2. Windows 환경에서는 Docker Desktop과 WSL2를 사용하고, WSL에서 vm.max_map_count를 262144로 설정한다.
3. OpenSearch와 OpenSearch Dashboards는 동일 버전 계열로 운영한다.
4. OpenSearch 2.12 이상은 초기 관리자 비밀번호를 강한 정책으로 필수 설정한다.
5. Windows 환경에서는 Performance Analyzer 플러그인이 지원되지 않으므로 대체 모니터링 지표를 사용한다.
6. 한글 전문 검색이 필요한 경우 analysis-nori를 적용하고, 다국어 정규화가 필요한 경우 analysis-icu를 추가 적용한다.

## 9. 설치 점검 체크리스트

- [ ] Docker Desktop/WSL2 설치 및 구동 확인
- [ ] WSL vm.max_map_count=262144 적용 확인
- [ ] OpenSearch/Dashboards 버전 고정 태그 적용
- [ ] 초기 admin 비밀번호 강도 정책 통과
- [ ] 9200/5601/9300 포트 정책 확인
- [ ] UTF-8 인코딩 통일(수집/API/저장)
- [ ] 한글 분석기(nori) 적용 필요성 검토
- [ ] 운영 보안(TLS, 계정, 권한) 적용

## 10. 참고 문서

- Install OpenSearch: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/index/
- Windows install: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/windows/
- Docker install: https://docs.opensearch.org/latest/install-and-configure/install-opensearch/docker/
- OS compatibility: https://docs.opensearch.org/latest/install-and-configure/os-comp/
- Additional plugins: https://docs.opensearch.org/latest/install-and-configure/additional-plugins/index/
