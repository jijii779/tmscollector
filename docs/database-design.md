# Database Design Document
# TMS (Traffic Monitoring System) Collector

**문서 버전**: 1.0  
**작성일**: 2026-05-21  
**데이터베이스**: ClickHouse 23.x+

---

## 1. 데이터베이스 개요

### 1.1 설계 원칙

- **시계열 최적화**: 시간 기반 파티셔닝, TTL 자동 삭제
- **집계 최적화**: SummingMergeTree 엔진 활용
- **압축 효율**: 컬럼 스토어 (30:1 압축률)
- **쿼리 성능**: ORDER BY 최적화, 인덱스 전략
- **데이터 보관**: Raw 7일, 집계 30-90일

### 1.2 테이블 구조

```mermaid
erDiagram
    FLOWS_RAW ||--o{ FLOWS_AGGREGATED_1M : aggregates_to
    FLOWS_RAW ||--o{ FLOWS_AGGREGATED_5M : aggregates_to
    FLOWS_RAW ||--o{ FLOWS_AGGREGATED_1H : aggregates_to
    FLOWS_RAW ||--o| IP_METADATA : enriched_with
    FLOWS_RAW ||--o| ALERTS : triggers
    
    FLOWS_RAW {
        DateTime64 timestamp PK
        IPv4 exporter_ip
        IPv6 src_ip PK
        IPv6 dst_ip PK
        UInt16 src_port
        UInt16 dst_port
        UInt8 protocol
        UInt64 bytes
        UInt64 packets
        UInt8 tcp_flags
        UInt32 sampling_rate
        UInt32 interface_in
        UInt32 interface_out
        String flow_id
    }
    
    FLOWS_AGGREGATED_1M {
        DateTime timestamp PK
        IPv6 src_ip PK
        IPv6 dst_ip PK
        UInt8 protocol PK
        UInt64 total_bytes
        UInt64 total_packets
        UInt32 flow_count
        DateTime first_seen
        DateTime last_seen
    }
    
    FLOWS_AGGREGATED_5M {
        DateTime timestamp PK
        IPv6 src_ip PK
        IPv6 dst_ip PK
        UInt8 protocol PK
        UInt64 total_bytes
        UInt64 total_packets
        UInt32 flow_count
        DateTime first_seen
        DateTime last_seen
    }
    
    FLOWS_AGGREGATED_1H {
        DateTime timestamp PK
        IPv6 src_ip PK
        IPv6 dst_ip PK
        UInt8 protocol PK
        UInt64 total_bytes
        UInt64 total_packets
        UInt32 flow_count
        DateTime first_seen
        DateTime last_seen
    }
    
    IP_METADATA {
        IPv6 ip PK
        FixedString country
        String city
        UInt32 asn
        String as_org
        Float32 latitude
        Float32 longitude
        DateTime updated_at
    }
    
    ALERTS {
        String id PK
        String type
        String severity
        DateTime timestamp
        IPv6 source_ip
        IPv6 target_ip
        String details
        String metrics_json
    }
```

---

## 2. 테이블 상세 정의

### 2.1 flows_raw (원시 Flow 데이터)

**용도**: 모든 수집된 flow 데이터 원본 저장

**Engine**: MergeTree  
**Partition**: 일별 (toYYYYMMDD)  
**Order**: (timestamp, src_ip, dst_ip)  
**TTL**: 7일 자동 삭제

```sql
CREATE TABLE flows_raw (
    timestamp DateTime64(3) COMMENT 'Flow 타임스탬프 (밀리초)',
    exporter_ip IPv4 COMMENT 'Exporter 장비 IP',
    src_ip IPv6 COMMENT '출발지 IP (IPv4는 IPv6로 변환)',
    dst_ip IPv6 COMMENT '목적지 IP',
    src_port UInt16 COMMENT '출발지 포트',
    dst_port UInt16 COMMENT '목적지 포트',
    protocol UInt8 COMMENT '프로토콜 (6=TCP, 17=UDP)',
    bytes UInt64 COMMENT '바이트 수 (원본)',
    packets UInt64 COMMENT '패킷 수 (원본)',
    tcp_flags UInt8 COMMENT 'TCP 플래그 (비트마스크)',
    sampling_rate UInt32 COMMENT '샘플링 비율 (1=no sampling)',
    interface_in UInt32 COMMENT '입력 인터페이스 SNMP index',
    interface_out UInt32 COMMENT '출력 인터페이스 SNMP index',
    flow_id String COMMENT 'Flow 고유 ID (SHA256)',
    
    INDEX idx_src_ip src_ip TYPE bloom_filter GRANULARITY 4,
    INDEX idx_dst_ip dst_ip TYPE bloom_filter GRANULARITY 4,
    INDEX idx_exporter exporter_ip TYPE bloom_filter GRANULARITY 4
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (timestamp, src_ip, dst_ip)
TTL timestamp + INTERVAL 7 DAY
SETTINGS index_granularity = 8192;
```

**컬럼 상세**:

| 컬럼 | 타입 | NULL | 설명 |
|------|------|------|------|
| timestamp | DateTime64(3) | NOT NULL | Flow 발생 시각 (밀리초 정밀도) |
| exporter_ip | IPv4 | NOT NULL | Flow를 전송한 장비 IP |
| src_ip | IPv6 | NOT NULL | 출발지 IP (IPv4는 ::ffff:0:0/96으로 변환) |
| dst_ip | IPv6 | NOT NULL | 목적지 IP |
| src_port | UInt16 | NOT NULL | 출발지 포트 (0-65535) |
| dst_port | UInt16 | NOT NULL | 목적지 포트 |
| protocol | UInt8 | NOT NULL | IP 프로토콜 번호 (6=TCP, 17=UDP, 1=ICMP) |
| bytes | UInt64 | NOT NULL | 전송 바이트 수 (샘플링 전) |
| packets | UInt64 | NOT NULL | 전송 패킷 수 (샘플링 전) |
| tcp_flags | UInt8 | NOT NULL | TCP 플래그 비트 (SYN=0x02, ACK=0x10 등) |
| sampling_rate | UInt32 | NOT NULL | 샘플링 비율 (예: 1000 = 1/1000 샘플링) |
| interface_in | UInt32 | NOT NULL | 입력 인터페이스 (SNMP ifIndex) |
| interface_out | UInt32 | NOT NULL | 출력 인터페이스 |
| flow_id | String | NOT NULL | 중복 제거용 고유 ID |

**인덱스 전략**:
- **Bloom Filter**: src_ip, dst_ip, exporter_ip (존재 여부 빠른 체크)
- **ORDER BY**: (timestamp, src_ip, dst_ip) - 시간순 정렬, IP 범위 스캔 최적화

**쿼리 예시**:

```sql
-- 최근 1시간 특정 IP 트래픽
SELECT 
    timestamp,
    dst_ip,
    dst_port,
    protocol,
    bytes
FROM flows_raw
WHERE timestamp >= now() - INTERVAL 1 HOUR
  AND src_ip = toIPv6('192.168.1.100')
ORDER BY timestamp DESC
LIMIT 100;

-- 프로토콜별 트래픽 집계
SELECT 
    protocol,
    count() as flow_count,
    sum(bytes * sampling_rate) as total_bytes
FROM flows_raw
WHERE timestamp >= today()
GROUP BY protocol
ORDER BY total_bytes DESC;
```

**스토리지 예상**:
- 1 flow ≈ 100 bytes (압축 전)
- 압축률 ≈ 30:1
- 일일 100M flows = 10GB → 333MB (압축 후)
- 7일 보관 = 2.3GB

---

### 2.2 flows_aggregated_1m (1분 집계)

**용도**: 1분 단위 집계 데이터 (실시간 대시보드용)

**Engine**: SummingMergeTree  
**Partition**: 월별 (toYYYYMM)  
**Order**: (timestamp, src_ip, dst_ip, protocol)  
**TTL**: 30일 자동 삭제

```sql
CREATE TABLE flows_aggregated_1m (
    timestamp DateTime COMMENT '집계 시작 시각 (1분 단위)',
    src_ip IPv6 COMMENT '출발지 IP',
    dst_ip IPv6 COMMENT '목적지 IP',
    protocol UInt8 COMMENT '프로토콜',
    total_bytes UInt64 COMMENT '총 바이트 (샘플링 보정 포함)',
    total_packets UInt64 COMMENT '총 패킷',
    flow_count UInt32 COMMENT 'Flow 개수',
    first_seen DateTime COMMENT '첫 Flow 시각',
    last_seen DateTime COMMENT '마지막 Flow 시각'
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, src_ip, dst_ip, protocol)
TTL timestamp + INTERVAL 30 DAY
SETTINGS index_granularity = 8192;
```

**SummingMergeTree 동작**:
- 같은 (timestamp, src_ip, dst_ip, protocol) 키의 행들을 자동 합산
- total_bytes, total_packets, flow_count는 SUM
- first_seen은 MIN, last_seen은 MAX (별도 지정 필요)

**쿼리 예시**:

```sql
-- 최근 1시간 Top 10 Talkers (1분 단위)
SELECT 
    src_ip,
    sum(total_bytes) as bytes,
    sum(total_packets) as packets
FROM flows_aggregated_1m
WHERE timestamp >= now() - INTERVAL 1 HOUR
GROUP BY src_ip
ORDER BY bytes DESC
LIMIT 10;

-- 실시간 트래픽 그래프 (1분 데이터)
SELECT 
    toStartOfMinute(timestamp) as time,
    sum(total_bytes) * 8 / 60 as bps  -- bits per second
FROM flows_aggregated_1m
WHERE timestamp >= now() - INTERVAL 10 MINUTE
GROUP BY time
ORDER BY time;
```

**스토리지 예상**:
- 1분 집계 ≈ 1000개 unique 5-tuple
- 1 row ≈ 50 bytes (압축 후)
- 하루 = 1440분 × 1000 rows = 1.44M rows = 72MB
- 30일 = 2.1GB

---

### 2.3 flows_aggregated_5m (5분 집계)

**용도**: 5분 단위 집계 (중기 분석용)

```sql
CREATE TABLE flows_aggregated_5m (
    timestamp DateTime COMMENT '집계 시작 시각 (5분 단위)',
    src_ip IPv6,
    dst_ip IPv6,
    protocol UInt8,
    total_bytes UInt64,
    total_packets UInt64,
    flow_count UInt32,
    first_seen DateTime,
    last_seen DateTime
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, src_ip, dst_ip, protocol)
TTL timestamp + INTERVAL 60 DAY
SETTINGS index_granularity = 8192;
```

**쿼리 예시**:

```sql
-- 주간 트래픽 트렌드 (5분 데이터)
SELECT 
    toStartOfDay(timestamp) as day,
    sum(total_bytes) as daily_bytes
FROM flows_aggregated_5m
WHERE timestamp >= today() - INTERVAL 7 DAY
GROUP BY day
ORDER BY day;
```

---

### 2.4 flows_aggregated_1h (1시간 집계)

**용도**: 1시간 단위 집계 (장기 트렌드 분석용)

```sql
CREATE TABLE flows_aggregated_1h (
    timestamp DateTime COMMENT '집계 시작 시각 (1시간 단위)',
    src_ip IPv6,
    dst_ip IPv6,
    protocol UInt8,
    total_bytes UInt64,
    total_packets UInt64,
    flow_count UInt32,
    first_seen DateTime,
    last_seen DateTime
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (timestamp, src_ip, dst_ip, protocol)
TTL timestamp + INTERVAL 90 DAY
SETTINGS index_granularity = 8192;
```

**쿼리 예시**:

```sql
-- 월간 트래픽 분석 (1시간 데이터)
SELECT 
    toStartOfWeek(timestamp) as week,
    sum(total_bytes) / 1024 / 1024 / 1024 as gb
FROM flows_aggregated_1h
WHERE timestamp >= toStartOfMonth(now())
GROUP BY week
ORDER BY week;
```

---

### 2.5 ip_metadata (IP 메타데이터)

**용도**: GeoIP, ASN 정보 캐싱

**Engine**: ReplacingMergeTree (updated_at 기준 최신 버전 유지)  
**Order**: (ip)

```sql
CREATE TABLE ip_metadata (
    ip IPv6 COMMENT 'IP 주소',
    country FixedString(2) COMMENT '국가 코드 (ISO 3166-1 alpha-2)',
    city String COMMENT '도시명',
    asn UInt32 COMMENT 'AS 번호',
    as_org String COMMENT 'AS 조직명',
    latitude Float32 COMMENT '위도',
    longitude Float32 COMMENT '경도',
    updated_at DateTime DEFAULT now() COMMENT '업데이트 시각'
) ENGINE = ReplacingMergeTree(updated_at)
ORDER BY ip
SETTINGS index_granularity = 8192;
```

**특징**:
- ReplacingMergeTree: 같은 IP의 중복 행 중 updated_at이 최신인 것만 유지
- OPTIMIZE TABLE 실행 시 중복 제거 (백그라운드 자동 실행)

**쿼리 예시**:

```sql
-- IP 메타데이터 조회
SELECT 
    ip,
    country,
    city,
    asn,
    as_org
FROM ip_metadata
WHERE ip = toIPv6('8.8.8.8');

-- 국가별 트래픽 (JOIN)
SELECT 
    m.country,
    sum(f.total_bytes) as bytes
FROM flows_aggregated_1h f
INNER JOIN ip_metadata m ON f.src_ip = m.ip
WHERE f.timestamp >= today()
GROUP BY m.country
ORDER BY bytes DESC
LIMIT 10;
```

---

### 2.6 alerts (알림 이력)

**용도**: 실시간 탐지 알림 저장

**Engine**: MergeTree  
**Order**: (timestamp, type)

```sql
CREATE TABLE alerts (
    id String COMMENT '알림 고유 ID (UUID)',
    type LowCardinality(String) COMMENT '알림 타입 (ddos, port_scan, syn_flood)',
    severity LowCardinality(String) COMMENT '심각도 (low, medium, high, critical)',
    timestamp DateTime COMMENT '발생 시각',
    source_ip IPv6 COMMENT '출발지 IP (공격자)',
    target_ip IPv6 COMMENT '목적지 IP (피해자)',
    details String COMMENT '상세 설명',
    metrics_json String COMMENT '메트릭 JSON (PPS, BPS 등)',
    
    INDEX idx_type type TYPE bloom_filter GRANULARITY 4,
    INDEX idx_severity severity TYPE bloom_filter GRANULARITY 4
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (timestamp, type)
TTL timestamp + INTERVAL 90 DAY
SETTINGS index_granularity = 8192;
```

**LowCardinality 최적화**:
- type, severity는 값이 제한적 (5-10개 이하)
- LowCardinality로 메모리 절약 및 쿼리 성능 향상

**쿼리 예시**:

```sql
-- 최근 24시간 Critical 알림
SELECT 
    timestamp,
    type,
    target_ip,
    details
FROM alerts
WHERE timestamp >= now() - INTERVAL 24 HOUR
  AND severity = 'critical'
ORDER BY timestamp DESC;

-- 알림 타입별 통계
SELECT 
    type,
    count() as alert_count
FROM alerts
WHERE timestamp >= today()
GROUP BY type
ORDER BY alert_count DESC;
```

---

## 3. 보기 (Views)

### 3.1 v_realtime_stats (실시간 통계 View)

```sql
CREATE VIEW v_realtime_stats AS
SELECT 
    toStartOfMinute(timestamp) as time,
    count() as flow_count,
    sum(total_bytes) as total_bytes,
    sum(total_packets) as total_packets,
    uniqExact(src_ip) as unique_sources,
    uniqExact(dst_ip) as unique_destinations
FROM flows_aggregated_1m
WHERE timestamp >= now() - INTERVAL 10 MINUTE
GROUP BY time
ORDER BY time DESC;
```

### 3.2 v_top_talkers (Top Talkers View)

```sql
CREATE VIEW v_top_talkers AS
SELECT 
    src_ip,
    sum(total_bytes) as bytes,
    sum(total_packets) as packets,
    sum(flow_count) as flows
FROM flows_aggregated_1m
WHERE timestamp >= now() - INTERVAL 1 HOUR
GROUP BY src_ip
ORDER BY bytes DESC
LIMIT 100;
```

---

## 4. 데이터 흐름

```mermaid
graph TB
    subgraph "Data Ingestion"
        RAW[flows_raw<br/>TTL: 7 days]
    end
    
    subgraph "Aggregation Pipeline"
        AGG1[flows_aggregated_1m<br/>TTL: 30 days]
        AGG5[flows_aggregated_5m<br/>TTL: 60 days]
        AGG60[flows_aggregated_1h<br/>TTL: 90 days]
    end
    
    subgraph "Enrichment"
        META[ip_metadata<br/>ReplacingMergeTree]
    end
    
    subgraph "Detection"
        ALERT[alerts<br/>TTL: 90 days]
    end
    
    subgraph "Views"
        V1[v_realtime_stats]
        V2[v_top_talkers]
    end
    
    RAW -->|1분마다 집계| AGG1
    RAW -->|5분마다 집계| AGG5
    RAW -->|1시간마다 집계| AGG60
    
    RAW -->|JOIN| META
    AGG1 -->|JOIN| META
    
    RAW -->|실시간 탐지| ALERT
    
    AGG1 --> V1
    AGG1 --> V2
    
    style RAW fill:#e1f5ff
    style AGG1 fill:#fff4e1
    style AGG5 fill:#fff4e1
    style AGG60 fill:#fff4e1
    style META fill:#e1ffe1
    style ALERT fill:#ffe1e1
```

---

## 5. 파티셔닝 전략

### 5.1 일별 파티셔닝 (flows_raw, alerts)

```
flows_raw_20260521  # 2026-05-21 데이터
flows_raw_20260522  # 2026-05-22 데이터
flows_raw_20260523  # 2026-05-23 데이터
```

**장점**:
- 오래된 파티션 전체 삭제 (DROP PARTITION) - 빠름
- 일별 백업 용이
- 쿼리 시 날짜 필터로 파티션 프루닝 (불필요한 파티션 스캔 제외)

### 5.2 월별 파티셔닝 (집계 테이블)

```
flows_aggregated_1m_202605  # 2026년 5월 데이터
flows_aggregated_1m_202606  # 2026년 6월 데이터
```

**장점**:
- 파티션 수 감소 (관리 용이)
- 월별 분석 쿼리 최적화

---

## 6. TTL 자동 삭제

### 6.1 TTL 정책

| 테이블 | TTL | 이유 |
|--------|-----|------|
| flows_raw | 7일 | Raw 데이터는 단기 보관, 스토리지 절약 |
| flows_aggregated_1m | 30일 | 실시간 대시보드용 |
| flows_aggregated_5m | 60일 | 중기 분석용 |
| flows_aggregated_1h | 90일 | 장기 트렌드 분석용 |
| alerts | 90일 | 알림 이력 보관 |

### 6.2 TTL 동작 방식

```sql
-- 예시: flows_raw 테이블
TTL timestamp + INTERVAL 7 DAY
```

- 매일 자동으로 7일 이전 데이터 삭제
- 파티션 단위 삭제 (효율적)
- SYSTEM STOP/START TTL MERGES로 제어 가능

---

## 7. 인덱스 전략

### 7.1 Primary Key (ORDER BY)

```sql
ORDER BY (timestamp, src_ip, dst_ip)
```

- **timestamp**: 시간 범위 쿼리 최적화
- **src_ip, dst_ip**: IP 필터링 쿼리 최적화
- **Granularity**: 8192 rows per index block

### 7.2 Secondary Index (Bloom Filter)

```sql
INDEX idx_src_ip src_ip TYPE bloom_filter GRANULARITY 4
```

- **Bloom Filter**: 존재 여부 빠른 체크 (false positive 가능)
- IP 주소 필터링에 최적
- Cardinality가 높은 컬럼에 유용

---

## 8. 쿼리 최적화 팁

### 8.1 파티션 프루닝

```sql
-- Good: 파티션 프루닝 활용
WHERE timestamp >= today() AND timestamp < today() + INTERVAL 1 DAY

-- Bad: 파티션 프루닝 불가
WHERE toDate(timestamp) = today()
```

### 8.2 Prewhere 절 활용

```sql
-- ClickHouse가 자동으로 PREWHERE 적용
SELECT * FROM flows_raw
WHERE src_ip = toIPv6('192.168.1.100')  -- 이 조건이 PREWHERE로
  AND bytes > 1000000;
```

### 8.3 집계 최적화

```sql
-- Good: 집계 테이블 활용
SELECT sum(total_bytes) FROM flows_aggregated_1h WHERE ...

-- Bad: Raw 테이블 직접 집계
SELECT sum(bytes) FROM flows_raw WHERE ...
```

---

## 9. 백업 및 복구

### 9.1 백업 전략

```sql
-- 파티션 백업
ALTER TABLE flows_raw FREEZE PARTITION '20260521';

-- S3로 복사
clickhouse-backup create
clickhouse-backup upload latest
```

### 9.2 복구

```sql
-- S3에서 복구
clickhouse-backup download backup_name
clickhouse-backup restore backup_name
```

---

## 10. 모니터링 쿼리

### 10.1 테이블 크기

```sql
SELECT 
    table,
    formatReadableSize(sum(bytes)) as size,
    sum(rows) as rows
FROM system.parts
WHERE database = 'netflow'
  AND active
GROUP BY table
ORDER BY sum(bytes) DESC;
```

### 10.2 파티션 상태

```sql
SELECT 
    partition,
    sum(rows) as rows,
    formatReadableSize(sum(bytes)) as size
FROM system.parts
WHERE table = 'flows_raw' AND active
GROUP BY partition
ORDER BY partition DESC
LIMIT 10;
```

### 10.3 쿼리 성능

```sql
SELECT 
    query_id,
    type,
    query_duration_ms,
    read_rows,
    formatReadableSize(read_bytes) as read_size
FROM system.query_log
WHERE type = 'QueryFinish'
  AND query_duration_ms > 1000  -- 1초 이상
ORDER BY query_duration_ms DESC
LIMIT 10;
```

---

## 11. 스토리지 예상치

| 항목 | 일일 용량 | 보관 기간 | 총 용량 |
|------|----------|----------|---------|
| flows_raw (100M flows) | 333MB | 7일 | 2.3GB |
| flows_aggregated_1m | 72MB | 30일 | 2.1GB |
| flows_aggregated_5m | 14MB | 60일 | 840MB |
| flows_aggregated_1h | 3MB | 90일 | 270MB |
| ip_metadata (1M IPs) | - | - | 50MB |
| alerts (1000/day) | 100KB | 90일 | 9MB |
| **Total** | | | **~5.5GB** |

**실제 환경**: 10배 여유 → **55GB 디스크 권장**

---

## 12. 마이그레이션 스크립트

```sql
-- migrations/clickhouse/001_create_flows_raw.sql
CREATE DATABASE IF NOT EXISTS netflow;

CREATE TABLE IF NOT EXISTS netflow.flows_raw (
    -- (위 정의 참조)
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (timestamp, src_ip, dst_ip)
TTL timestamp + INTERVAL 7 DAY;

-- migrations/clickhouse/002_create_flows_aggregated.sql
CREATE TABLE IF NOT EXISTS netflow.flows_aggregated_1m (
    -- (위 정의 참조)
) ENGINE = SummingMergeTree()
-- ...
```

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성 (ERD, 스키마, 쿼리 예시)
