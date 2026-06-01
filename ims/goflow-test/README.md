# goflow 테스트 프로그램

이 폴더는 기존 통합 버전이며, 현재는 아래 두 개의 분리 프로젝트 사용을 권장합니다.

1. 수신/디코드: `/home/xpert/work/tmscollector/ims/goflow-receiver`
2. 생성/송신: `/home/xpert/work/tmscollector/ims/goflow-generator`

Cloudflare goflow(v3) 디코더를 사용해 NetFlow v5를 파싱하는 테스트 프로그램입니다.

## 지원 기능

1. 샘플 패킷 디코드 테스트 (`-mode sample`)
2. UDP 실시간 수신 디코드 (`-mode udp`)
3. 패킷 제너레이팅 + UDP 전송 (`-mode send`)
4. 확장 구조 출력: `ASN`, `Geo`, `Application`

## 실행

```bash
cd /home/xpert/work/tmscollector/ims/goflow-test
go mod tidy
```

### 1) 샘플 패킷 테스트

```bash
go run . -mode sample
```

### 2) UDP 실시간 테스트

```bash
# NetFlow 수신 대기 (기본 포트 2055)
go run . -mode udp -listen :2055
```

장비/에이전트가 해당 호스트로 NetFlow v5 UDP를 전송하면 JSON 형태로 디코드 결과를 출력합니다.

### 3) 패킷 제너레이팅 테스트

로컬에서 패킷을 생성해 바로 테스트할 수 있습니다.

터미널 A (수신기):

```bash
go run . -mode udp -listen :2055
```

터미널 B (생성/전송기):

```bash
go run . -mode send -target 127.0.0.1:2055 -count 3 -interval 200ms
```

`send` 모드는 NetFlow v5 패킷(1 record)을 생성하여 지정한 UDP 대상으로 전송합니다.

## 단위 테스트

```bash
go test ./...
```

## 출력 구조

각 flow는 아래 구조(`FlowEvent`)로 출력됩니다.

1. 공통: 관측 시각, NetFlow 버전, 수신 source
2. src/dst endpoint: IP, port, ASN, Geo
3. 트래픽: protocol, tcp_flags, packets, bytes, input/output interface
4. 애플리케이션: name, category

참고: 현재 `ASN/Geo/Application`은 테스트용 기본 매핑(내장 map) 기반입니다. 이후 MaxMind/내부 DB/룰 엔진으로 교체할 수 있도록 구조를 분리해 두었습니다.
