# User Flow Diagrams
# TMS (Traffic Monitoring System) Collector

**문서 버전**: 1.0  
**작성일**: 2026-05-21

---

## 1. 전체 시스템 데이터 흐름

```mermaid
graph TB
    subgraph "Network Devices"
        R1[Router 1<br/>NetFlow v5]
        R2[Router 2<br/>NetFlow v9]
        SW[Switch<br/>sFlow]
    end
    
    subgraph "TMS Collector"
        RCV[Receiver Daemon<br/>UDP Listeners]
        MQ1[(RabbitMQ<br/>raw queue)]
        PROC[Processor Daemon<br/>3-10 instances]
        MQ2[(RabbitMQ<br/>processed queue)]
        
        subgraph "Consumers"
            EXP[DB Exporter<br/>Daemon]
            ANL[Analyzer<br/>Daemon]
        end
        
        DB[(ClickHouse<br/>Database)]
        MQ3[(RabbitMQ<br/>alerts queue)]
        API[API Server]
    end
    
    subgraph "End Users"
        WEB[Web Dashboard<br/>Grafana]
        CLI[CLI Tool]
        EXT[External System<br/>via API]
    end
    
    subgraph "Notification"
        SLACK[Slack]
        WEBHOOK[Webhook]
    end
    
    R1 -->|UDP 2055| RCV
    R2 -->|UDP 2056| RCV
    SW -->|UDP 6343| RCV
    
    RCV -->|Publish| MQ1
    MQ1 -->|Consume| PROC
    PROC -->|Publish| MQ2
    
    MQ2 -->|Consume| EXP
    MQ2 -->|Consume| ANL
    
    EXP -->|Bulk Insert| DB
    ANL -->|Publish| MQ3
    
    MQ3 -->|Consume| API
    DB -->|Query| API
    
    API -->|REST API| WEB
    API -->|REST API| CLI
    API -->|REST API| EXT
    API -->|WebSocket| WEB
    
    API -->|Alert| SLACK
    API -->|Alert| WEBHOOK
    
    style RCV fill:#e1f5ff
    style PROC fill:#e1f5ff
    style EXP fill:#e1f5ff
    style ANL fill:#e1f5ff
    style API fill:#e1f5ff
```

---

## 2. 네트워크 관리자 - 실시간 트래픽 모니터링

```mermaid
sequenceDiagram
    actor Admin as Network Admin
    participant Dashboard as Grafana Dashboard
    participant API as API Server
    participant DB as ClickHouse
    
    Admin->>Dashboard: 대시보드 접속
    activate Dashboard
    
    loop Every 10 seconds
        Dashboard->>API: GET /api/v1/stats/realtime
        activate API
        API->>DB: Query 1분 집계 데이터
        activate DB
        DB-->>API: Return aggregated data
        deactivate DB
        API-->>Dashboard: JSON response
        deactivate API
        Dashboard->>Dashboard: 그래프 업데이트
    end
    
    Admin->>Dashboard: Top Talkers 클릭
    Dashboard->>API: GET /api/v1/top/talkers?limit=10
    activate API
    API->>DB: Query Top 10 src_ip by bytes
    activate DB
    DB-->>API: Return top talkers
    deactivate DB
    API-->>Dashboard: JSON response
    deactivate API
    Dashboard->>Admin: Top 10 테이블 표시
    
    Admin->>Dashboard: 특정 IP 검색 (192.168.1.100)
    Dashboard->>API: POST /api/v1/query<br/>{filter: "src_ip = 192.168.1.100"}
    activate API
    API->>DB: Custom query
    activate DB
    DB-->>API: Return filtered flows
    deactivate DB
    API-->>Dashboard: JSON response
    deactivate API
    Dashboard->>Admin: 필터링된 결과 표시
    
    deactivate Dashboard
```

---

## 3. 보안 관리자 - DDoS 공격 탐지 및 대응

```mermaid
sequenceDiagram
    participant Device as Network Device
    participant Receiver as Receiver Daemon
    participant MQ as RabbitMQ
    participant Processor as Processor Daemon
    participant Analyzer as Analyzer Daemon
    participant API as API Server
    participant Slack as Slack
    actor Security as Security Admin
    participant Dashboard as Dashboard
    
    Note over Device: DDoS 공격 발생<br/>대량 트래픽 전송
    
    Device->>Receiver: UDP packets<br/>(high rate)
    activate Receiver
    Receiver->>MQ: Publish to raw queue
    deactivate Receiver
    
    MQ->>Processor: Consume messages
    activate Processor
    Processor->>Processor: Decode & Normalize
    Processor->>MQ: Publish to processed queue
    deactivate Processor
    
    MQ->>Analyzer: Consume processed flows
    activate Analyzer
    Analyzer->>Analyzer: Sliding Window (10s)
    Analyzer->>Analyzer: Calculate PPS/BPS
    
    alt PPS > 100,000 or BPS > 1Gbps
        Analyzer->>Analyzer: Generate Alert<br/>Type: DDoS<br/>Severity: Critical
        Analyzer->>MQ: Publish to alerts queue
        
        MQ->>API: Consume alert
        activate API
        API->>Slack: POST webhook<br/>Alert notification
        activate Slack
        Slack-->>Security: 📢 DDoS Alert!<br/>Target: 10.0.0.50<br/>PPS: 150,000
        deactivate Slack
        deactivate API
    end
    deactivate Analyzer
    
    Security->>Dashboard: 대시보드 확인
    activate Dashboard
    Dashboard->>API: GET /api/v1/alerts?limit=10
    activate API
    API-->>Dashboard: Recent alerts JSON
    deactivate API
    Dashboard->>Security: Alert 목록 표시
    
    Security->>Dashboard: Alert 상세 조회
    Dashboard->>API: GET /api/v1/alerts/{alert_id}
    activate API
    API-->>Dashboard: Alert details JSON
    deactivate API
    Dashboard->>Security: 공격 상세 정보 표시<br/>(Target IP, Metrics)
    deactivate Dashboard
    
    Security->>Security: 방화벽 규칙 적용
```

---

## 4. DevOps 엔지니어 - API 연동

```mermaid
sequenceDiagram
    actor DevOps as DevOps Engineer
    participant Script as Python Script
    participant API as API Server
    participant DB as ClickHouse
    participant Monitor as Monitoring System
    
    DevOps->>DevOps: API Key 발급 (환경변수)
    
    Note over Script: 자동화 스크립트 실행<br/>(매 5분마다)
    
    loop Every 5 minutes
        Script->>API: GET /api/v1/stats/realtime<br/>Header: X-API-Key: xxx
        activate API
        
        alt Valid API Key
            API->>DB: Query recent stats
            activate DB
            DB-->>API: Stats data
            deactivate DB
            API-->>Script: 200 OK<br/>JSON response
        else Invalid API Key
            API-->>Script: 401 Unauthorized
        end
        deactivate API
        
        Script->>Script: Parse JSON response
        Script->>Script: Extract metrics<br/>(total_bytes, total_packets)
        
        Script->>Monitor: Push metrics<br/>to Monitoring System
        activate Monitor
        Monitor->>Monitor: Store custom metrics
        deactivate Monitor
        
        alt Bandwidth > Threshold
            Script->>Script: Trigger scale-out
            Script->>Script: Send notification
        end
    end
    
    DevOps->>Script: 스크립트 로그 확인
    Script-->>DevOps: 처리 결과 출력<br/>(success/error)
```

---

## 5. 시스템 관리자 - 운영 모니터링

```mermaid
graph TB
    subgraph "System Admin Workflow"
        START([관리자 출근])
        
        START --> CHECK1{Grafana 대시보드<br/>확인}
        
        CHECK1 -->|정상| CHECK2{Prometheus<br/>메트릭 확인}
        CHECK1 -->|이상| ALERT1[Slack 알림 확인]
        
        CHECK2 -->|정상| CHECK3{RabbitMQ<br/>Management UI}
        CHECK2 -->|이상| ALERT2[메트릭 이상 조사]
        
        CHECK3 -->|정상| CHECK4{ClickHouse<br/>쿼리 성능}
        CHECK3 -->|큐 적체| ALERT3[Processor 스케일 아웃]
        
        CHECK4 -->|정상| NORMAL[정상 운영]
        CHECK4 -->|느림| ALERT4[쿼리 최적화]
        
        ALERT1 --> INVESTIGATE1[로그 분석]
        ALERT2 --> INVESTIGATE2[성능 프로파일링]
        ALERT3 --> ACTION1[kubectl scale<br/>deployment processor<br/>--replicas=10]
        ALERT4 --> ACTION2[인덱스 추가<br/>파티션 정리]
        
        INVESTIGATE1 --> RESOLVE1{문제 해결}
        INVESTIGATE2 --> RESOLVE2{문제 해결}
        ACTION1 --> VERIFY1{정상화 확인}
        ACTION2 --> VERIFY2{성능 개선 확인}
        
        RESOLVE1 -->|해결| NORMAL
        RESOLVE1 -->|미해결| ESCALATE1[상위 보고]
        
        RESOLVE2 -->|해결| NORMAL
        RESOLVE2 -->|미해결| ESCALATE2[Tech Lead 문의]
        
        VERIFY1 -->|Yes| NORMAL
        VERIFY1 -->|No| ALERT3
        
        VERIFY2 -->|Yes| NORMAL
        VERIFY2 -->|No| ALERT4
        
        NORMAL --> END([업무 종료])
    end
    
    style START fill:#90EE90
    style NORMAL fill:#90EE90
    style END fill:#90EE90
    style ALERT1 fill:#FFB6C1
    style ALERT2 fill:#FFB6C1
    style ALERT3 fill:#FFB6C1
    style ALERT4 fill:#FFB6C1
    style ESCALATE1 fill:#FF6347
    style ESCALATE2 fill:#FF6347
```

---

## 6. Flow 처리 상세 시퀀스

```mermaid
sequenceDiagram
    participant Device as Network Device
    participant Receiver as Receiver Daemon
    participant MQ1 as RabbitMQ<br/>(raw queue)
    participant Processor as Processor Daemon
    participant MQ2 as RabbitMQ<br/>(processed queue)
    participant Exporter as DB Exporter
    participant DB as ClickHouse
    
    Note over Device: NetFlow v5 패킷 전송
    
    Device->>Receiver: UDP packet<br/>(port 2055)
    activate Receiver
    
    Receiver->>Receiver: Basic validation<br/>(packet size, magic number)
    
    alt Valid packet
        Receiver->>Receiver: Create RawMessage<br/>{received_at, exporter_ip, protocol, raw_data}
        Receiver->>MQ1: Publish (persistent)<br/>Routing key: raw.netflow-v5
        activate MQ1
        MQ1-->>Receiver: Publisher Confirm
        deactivate Receiver
        
        Note over MQ1: Queue: netflow.raw<br/>TTL: 1 hour<br/>Max: 1M messages
        
        MQ1->>Processor: Consume (prefetch: 1000)
        activate Processor
        
        Processor->>Processor: Decode NetFlow v5
        Processor->>Processor: Normalize to ProcessedMessage
        Processor->>Processor: Deduplication check (LRU)
        
        alt Duplicate
            Processor->>MQ1: ACK (discard)
            Note over Processor: Skip duplicate flow
        else Not duplicate
            Processor->>Processor: Validation<br/>(IP, timestamp, logic)
            
            alt Valid
                Processor->>Processor: Generate Flow ID (SHA256)
                Processor->>MQ2: Publish ProcessedMessage<br/>Routing key: processed
                activate MQ2
                MQ2-->>Processor: Publisher Confirm
                Processor->>MQ1: ACK
                deactivate MQ1
                deactivate Processor
                
                Note over MQ2: Queue: netflow.processed<br/>TTL: 30 min<br/>Fanout to multiple consumers
                
                MQ2->>Exporter: Consume (prefetch: 5000)
                activate Exporter
                
                Exporter->>Exporter: Add to bulk buffer<br/>(max 5000 flows or 5s)
                
                alt Buffer full or timeout
                    Exporter->>Exporter: GeoIP enrichment (LRU cache)
                    Exporter->>DB: Bulk INSERT<br/>(5000 flows)
                    activate DB
                    DB-->>Exporter: Insert OK
                    deactivate DB
                    Exporter->>MQ2: ACK batch
                    deactivate MQ2
                end
                deactivate Exporter
            else Invalid
                Processor->>MQ1: NACK (requeue or DLQ)
                deactivate MQ1
                deactivate Processor
            end
        end
    else Invalid packet
        Receiver->>Receiver: Drop packet<br/>Increment drop counter
        deactivate Receiver
    end
```

---

## 7. 실시간 알림 WebSocket 흐름

```mermaid
sequenceDiagram
    actor User as User (Browser)
    participant WS as WebSocket Client
    participant API as API Server
    participant MQ as RabbitMQ<br/>(alerts queue)
    participant Analyzer as Analyzer Daemon
    
    User->>WS: 대시보드 접속
    activate WS
    WS->>API: WebSocket connection<br/>ws://api:8080/api/v1/ws
    activate API
    API->>API: Upgrade to WebSocket
    API-->>WS: Connection established
    
    Note over API: Subscribe to alerts queue
    
    loop Real-time monitoring
        Note over Analyzer: DDoS 탐지
        Analyzer->>MQ: Publish alert
        activate MQ
        
        MQ->>API: Deliver alert message
        deactivate MQ
        
        API->>API: Parse alert JSON
        API->>WS: Send alert via WebSocket
        WS->>User: 🔔 Alert notification<br/>on dashboard
    end
    
    alt Ping timeout or user disconnect
        WS->>API: Close connection
        API->>API: Unsubscribe from queue
        API->>API: Cleanup resources
        deactivate API
    end
    
    deactivate WS
```

---

## 8. 데이터 집계 흐름

```mermaid
graph LR
    subgraph "Processor Output"
        FLOW[ProcessedMessage<br/>Timestamp: 10:05:37<br/>Bytes: 1500]
    end
    
    subgraph "DB Exporter - Time Windows"
        WIN1[1-minute Window<br/>10:05:00 - 10:06:00]
        WIN2[5-minute Window<br/>10:05:00 - 10:10:00]
        WIN3[1-hour Window<br/>10:00:00 - 11:00:00]
    end
    
    subgraph "ClickHouse Tables"
        RAW[(flows_raw<br/>TTL: 7 days)]
        AGG1[(flows_aggregated_1m<br/>TTL: 30 days)]
        AGG5[(flows_aggregated_5m<br/>TTL: 60 days)]
        AGG60[(flows_aggregated_1h<br/>TTL: 90 days)]
    end
    
    FLOW --> WIN1
    FLOW --> WIN2
    FLOW --> WIN3
    FLOW --> RAW
    
    WIN1 -->|Flush every 1 min| AGG1
    WIN2 -->|Flush every 5 min| AGG5
    WIN3 -->|Flush every 1 hour| AGG60
    
    style FLOW fill:#e1f5ff
    style WIN1 fill:#fff4e1
    style WIN2 fill:#fff4e1
    style WIN3 fill:#fff4e1
    style RAW fill:#e1ffe1
    style AGG1 fill:#e1ffe1
    style AGG5 fill:#e1ffe1
    style AGG60 fill:#e1ffe1
```

---

## 9. 장애 복구 흐름

```mermaid
stateDiagram-v2
    [*] --> Normal: System Running
    
    Normal --> ProcessorFailed: Processor Crash
    Normal --> RabbitMQFailed: RabbitMQ Down
    Normal --> ClickHouseFailed: ClickHouse Down
    
    ProcessorFailed --> AutoRestart: Kubernetes<br/>LivenessProbe
    AutoRestart --> DataReprocess: Restart Complete
    DataReprocess --> Normal: Messages reprocessed<br/>from queue
    
    RabbitMQFailed --> ClusterFailover: Cluster Mode
    ClusterFailover --> Normal: Failover Complete<br/>(< 2 min)
    
    ClickHouseFailed --> ReplicaFailover: Replication
    ReplicaFailover --> Normal: Replica Active<br/>(< 2 min)
    
    RabbitMQFailed --> ManualIntervention: Standalone Mode
    ClickHouseFailed --> ManualIntervention: No Replica
    
    ManualIntervention --> Manual: Admin Restart
    Manual --> DataCheck: Service Up
    DataCheck --> Normal: Data Integrity OK
    
    DataCheck --> DataLoss: Data Loss Detected
    DataLoss --> BackupRestore: Restore from Backup
    BackupRestore --> Normal: Recovery Complete
    
    note right of Normal
        Metrics:
        - flows/sec: 500k
        - latency p99: < 1s
        - packet drop: < 0.1%
    end note
    
    note right of ManualIntervention
        RTO: < 5 min
        RPO: 0 (no data loss)
    end note
```

---

## 10. 사용자 인터랙션 맵

```mermaid
mindmap
  root((TMS Collector<br/>Users))
    Network Admin
      실시간 대시보드
        트래픽 그래프
        Top Talkers
        국가별 분포
      트래픽 검색
        IP 필터링
        시간 범위
        프로토콜별
      리포트 생성
        일별 리포트
        주별 트렌드
    Security Admin
      알림 수신
        Slack
        Email
        Webhook
      이상 탐지 조사
        DDoS 상세
        Port Scan 이력
        SYN Flood 패턴
      대응 조치
        차단 규칙
        로그 분석
    DevOps Engineer
      API 연동
        REST API
        WebSocket
        Metrics
      자동화
        모니터링
        알림 라우팅
        용량 계획
      배포 관리
        Kubernetes
        Docker Compose
        CI/CD
    System Admin
      시스템 모니터링
        Prometheus
        Grafana
        RabbitMQ UI
      성능 튜닝
        스케일링
        쿼리 최적화
        리소스 조정
      장애 대응
        로그 분석
        재시작
        백업 복구
```

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성 (10개 다이어그램)
