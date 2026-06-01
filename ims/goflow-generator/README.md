# goflow generator project

NetFlow v5 패킷 생성/송신 전용 프로젝트입니다.

## 실행

```bash
cd /home/xpert/work/tmscollector/ims/goflow-generator
go mod tidy
```

### 생성 패킷 전송

```bash
go run . -target 127.0.0.1:2055 -count 3 -interval 200ms -dst-ip 10.20.1.100 -dst-port 443
```

## 테스트

```bash
go test ./...
```
