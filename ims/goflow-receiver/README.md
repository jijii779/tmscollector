# goflow receiver project

NetFlow v5 수신/디코드 전용 프로젝트입니다.

## 실행

```bash
cd /home/xpert/work/tmscollector/ims/goflow-receiver
go mod tidy
```

### 샘플 패킷 테스트

```bash
go run . -mode sample
```

### UDP 수신 모드

```bash
go run . -mode udp -listen :2055
```

## 테스트

```bash
go test ./...
```
