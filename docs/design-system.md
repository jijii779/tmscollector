# Design System
# TMS (Traffic Monitoring System) Collector

**문서 버전**: 1.0  
**작성일**: 2026-05-21  
**상태**: Draft

---

## 1. 개요

TMS Collector는 **백엔드 시스템**으로, 별도 UI 컴포넌트를 제공하지 않습니다. 대신 **Grafana**를 통한 시각화를 지원하며, 이 문서에서는 Grafana 대시보드 디자인 가이드라인과 API 응답 포맷 표준을 정의합니다.

---

## 2. 색상 체계

### 2.1 상태 색상

| 상태 | 색상 | Hex Code | 용도 |
|------|------|----------|------|
| Success | Green | `#73BF69` | 정상 상태, 성공 메시지 |
| Warning | Orange | `#FF9830` | 경고, 임계값 근접 |
| Error | Red | `#F2495C` | 오류, Critical 알림 |
| Info | Blue | `#5794F2` | 정보, 일반 메트릭 |
| Neutral | Gray | `#6E6E6E` | 비활성, 기본 텍스트 |

### 2.2 심각도 색상 (Alerts)

| 심각도 | 색상 | Hex Code |
|--------|------|----------|
| Critical | Red | `#E02F44` |
| High | Orange | `#FF780A` |
| Medium | Yellow | `#FADE2A` |
| Low | Blue | `#73BF69` |

### 2.3 프로토콜 색상

| 프로토콜 | 색상 | Hex Code |
|---------|------|----------|
| TCP | Blue | `#5794F2` |
| UDP | Green | `#73BF69` |
| ICMP | Orange | `#FF9830` |
| Other | Gray | `#B7B7B7` |

---

## 3. 타이포그래피

### 3.1 폰트

**Primary Font**: `Roboto` (Grafana 기본)
- **Regular**: 일반 텍스트
- **Medium**: 강조 텍스트
- **Bold**: 헤더, 중요 메트릭

**Monospace Font**: `Roboto Mono` (IP 주소, 숫자 데이터)

### 3.2 폰트 크기

| 용도 | 크기 | 예시 |
|------|------|------|
| 대시보드 제목 | 24px | "TMS - Real-time Traffic" |
| 패널 제목 | 18px | "Top Talkers" |
| 메트릭 값 (큰) | 32px | "1.5 Gbps" |
| 메트릭 값 (작은) | 16px | "250,000 flows/s" |
| 레이블 | 12px | "Source IP" |
| 본문 | 14px | 일반 텍스트 |

---

## 4. Grafana 대시보드 레이아웃

### 4.1 대시보드 구조

```
┌────────────────────────────────────────────────────────────┐
│  Header: TMS Collector - Real-time Traffic Monitoring     │
│  Time Range: [Last 1 hour ▼]  Refresh: [10s ▼]           │
├────────────────────────────────────────────────────────────┤
│  Row 1: Overview Metrics (Single Stat Panels)              │
│  ┌──────────┬──────────┬──────────┬──────────┬──────────┐ │
│  │ Total    │ Total    │ Unique   │ Unique   │ Packet   │ │
│  │ Flows    │ Bytes    │ Sources  │ Dests    │ Drop %   │ │
│  │ 1.2M     │ 500GB    │ 10K      │ 5K       │ 0.05%    │ │
│  └──────────┴──────────┴──────────┴──────────┴──────────┘ │
├────────────────────────────────────────────────────────────┤
│  Row 2: Traffic Over Time (Time Series Graphs)             │
│  ┌─────────────────────────────────────────────────────┐  │
│  │ Traffic Rate (bps)                                   │  │
│  │ [Line Graph: TCP (blue), UDP (green), ICMP (orange)]│  │
│  └─────────────────────────────────────────────────────┘  │
├────────────────────────────────────────────────────────────┤
│  Row 3: Top Lists (Tables)                                 │
│  ┌──────────────────────┬─────────────────────────────┐  │
│  │ Top 10 Talkers       │ Top 10 Listeners            │  │
│  │ IP       │ Bytes     │ IP       │ Bytes            │  │
│  │──────────┼──────────│ │──────────┼─────────────┐  │  │
│  │192.168.1.│ 50GB     │ │10.0.0.1  │ 100GB       │  │  │
│  └──────────────────────┴─────────────────────────────┘  │
├────────────────────────────────────────────────────────────┤
│  Row 4: Geo Map & Alerts                                   │
│  ┌──────────────────────┬─────────────────────────────┐  │
│  │ GeoIP Map            │ Recent Alerts               │  │
│  │ [World Map]          │ [Alert Table]               │  │
│  └──────────────────────┴─────────────────────────────┘  │
└────────────────────────────────────────────────────────────┘
```

### 4.2 Row 가이드라인

- **Row Height**: 250-300px (그래프), 150px (테이블)
- **Spacing**: Row 간 20px
- **Columns**: 12-column grid 시스템 (Grafana 기본)

---

## 5. 패널 타입 및 사용법

### 5.1 Stat (Single Stat) 패널

**용도**: 단일 메트릭 값 표시 (총계, 평균, 비율 등)

**설정**:
```json
{
  "type": "stat",
  "options": {
    "graphMode": "none",
    "textMode": "value_and_name",
    "colorMode": "value",
    "reduceOptions": {
      "values": false,
      "calcs": ["lastNotNull"]
    }
  },
  "fieldConfig": {
    "defaults": {
      "unit": "short",
      "thresholds": {
        "mode": "absolute",
        "steps": [
          {"value": 0, "color": "green"},
          {"value": 80, "color": "orange"},
          {"value": 90, "color": "red"}
        ]
      }
    }
  }
}
```

**예시**:
- Total Flows: `SELECT count() FROM flows_raw WHERE ...`
- Packet Drop %: `SELECT (dropped / total) * 100 WHERE ...`

---

### 5.2 Time Series 패널

**용도**: 시간에 따른 트래픽 변화 그래프

**설정**:
```json
{
  "type": "timeseries",
  "options": {
    "legend": {
      "displayMode": "table",
      "placement": "right",
      "calcs": ["mean", "max"]
    },
    "tooltip": {
      "mode": "multi",
      "sort": "desc"
    }
  },
  "fieldConfig": {
    "defaults": {
      "custom": {
        "drawStyle": "line",
        "lineWidth": 2,
        "fillOpacity": 10,
        "gradientMode": "opacity",
        "spanNulls": true
      },
      "unit": "bps"
    }
  }
}
```

**쿼리 예시**:
```sql
SELECT 
  toStartOfMinute(timestamp) as time,
  protocol,
  sum(total_bytes) * 8 / 60 as bps
FROM flows_aggregated_1m
WHERE $__timeFilter(timestamp)
GROUP BY time, protocol
ORDER BY time
```

---

### 5.3 Table 패널

**용도**: Top N 리스트, 상세 데이터 표시

**설정**:
```json
{
  "type": "table",
  "options": {
    "showHeader": true,
    "sortBy": [
      {"displayName": "Bytes", "desc": true}
    ]
  },
  "fieldConfig": {
    "overrides": [
      {
        "matcher": {"id": "byName", "options": "Bytes"},
        "properties": [
          {"id": "custom.width", "value": 120},
          {"id": "unit", "value": "bytes"}
        ]
      }
    ]
  }
}
```

**쿼리 예시**:
```sql
SELECT 
  src_ip as "Source IP",
  sum(total_bytes) as "Bytes",
  sum(total_packets) as "Packets"
FROM flows_aggregated_1m
WHERE $__timeFilter(timestamp)
GROUP BY src_ip
ORDER BY Bytes DESC
LIMIT 10
```

---

### 5.4 GeoMap 패널

**용도**: 지리적 트래픽 분포

**설정**:
```json
{
  "type": "geomap",
  "options": {
    "view": {
      "id": "zero",
      "lat": 0,
      "lon": 0,
      "zoom": 2
    },
    "basemap": {
      "type": "osm-standard"
    },
    "layers": [
      {
        "type": "markers",
        "config": {
          "size": {
            "field": "bytes",
            "min": 5,
            "max": 30
          },
          "color": {
            "field": "bytes",
            "mode": "shades"
          }
        }
      }
    ]
  }
}
```

**쿼리 예시**:
```sql
SELECT 
  m.latitude as latitude,
  m.longitude as longitude,
  m.country as country,
  sum(f.total_bytes) as bytes
FROM flows_aggregated_1m f
INNER JOIN ip_metadata m ON f.src_ip = m.ip
WHERE $__timeFilter(f.timestamp)
GROUP BY latitude, longitude, country
```

---

### 5.5 Alert List 패널

**용도**: 최근 알림 목록

**쿼리 예시**:
```sql
SELECT 
  timestamp,
  type as "Type",
  severity as "Severity",
  target_ip as "Target",
  details as "Details"
FROM alerts
WHERE $__timeFilter(timestamp)
  AND severity IN ('critical', 'high')
ORDER BY timestamp DESC
LIMIT 20
```

---

## 6. 대시보드 템플릿

### 6.1 System Overview Dashboard

**목적**: 전체 시스템 상태 모니터링

**Panels**:
1. **Row 1: Key Metrics** (5 Stat panels)
   - Total Flows
   - Total Bytes (Formatted: 500 GB)
   - Unique Sources
   - Unique Destinations
   - Packet Drop Rate (%)

2. **Row 2: Traffic Rate** (Time Series)
   - Query: Traffic rate by protocol (TCP/UDP/ICMP)
   - Y-axis: bps (bits per second)
   - Legend: Table with Mean, Max

3. **Row 3: Top Lists** (2 Tables)
   - Left: Top 10 Talkers (src_ip, bytes, packets)
   - Right: Top 10 Listeners (dst_ip, bytes, packets)

4. **Row 4: Protocol Distribution** (Pie Chart)
   - Query: Bytes by protocol

### 6.2 Security Dashboard

**목적**: 보안 위협 모니터링

**Panels**:
1. **Row 1: Alert Summary** (4 Stat panels)
   - Critical Alerts (red threshold)
   - High Alerts (orange threshold)
   - Port Scans Detected
   - DDoS Attempts

2. **Row 2: Alert Timeline** (Time Series)
   - Query: Alert count by type over time
   - Stacked area chart

3. **Row 3: Recent Alerts** (Table)
   - Columns: Time, Type, Severity, Source, Target, Details
   - Color coding by severity

4. **Row 4: Attack Sources** (GeoMap)
   - Query: Source IPs with critical/high alerts
   - Marker size by alert count

---

## 7. API 응답 포맷 표준

### 7.1 성공 응답

```json
{
  "status": "success",
  "data": {
    "timestamp": "2026-05-21T10:00:00Z",
    "flows": [
      {
        "src_ip": "192.168.1.100",
        "dst_ip": "10.0.0.50",
        "bytes": 1500000,
        "packets": 1000
      }
    ],
    "total": 100,
    "page": 1,
    "limit": 10
  }
}
```

### 7.2 에러 응답

```json
{
  "status": "error",
  "error": {
    "code": "INVALID_QUERY",
    "message": "Invalid time range",
    "details": "Start time cannot be after end time"
  }
}
```

### 7.3 메트릭 포맷

| 단위 | 포맷 | 예시 |
|------|------|------|
| Bytes | Human-readable | "1.5 GB", "500 MB" |
| Bits per second | bps | "100 Mbps", "1.5 Gbps" |
| Packets per second | pps | "50,000 pps" |
| Count | Comma separated | "1,234,567" |
| Percentage | 소수점 2자리 | "0.05%", "99.99%" |
| Timestamp | ISO 8601 | "2026-05-21T10:00:00Z" |

---

## 8. 아이콘 및 심볼

### 8.1 알림 아이콘

| 타입 | 아이콘 | Unicode |
|------|--------|---------|
| DDoS | ⚠️ | U+26A0 |
| Port Scan | 🔍 | U+1F50D |
| SYN Flood | 🌊 | U+1F30A |
| Success | ✅ | U+2705 |
| Error | ❌ | U+274C |
| Info | ℹ️ | U+2139 |

### 8.2 프로토콜 아이콘

| 프로토콜 | 심볼 |
|---------|------|
| TCP | `[TCP]` |
| UDP | `[UDP]` |
| ICMP | `[ICMP]` |

---

## 9. 데이터 시각화 가이드라인

### 9.1 그래프 선택 기준

| 데이터 타입 | 추천 그래프 | 예시 |
|------------|-----------|------|
| 시간 변화 | Line Chart | 트래픽 추세 |
| 비율 | Pie Chart | 프로토콜 분포 |
| 순위 | Bar Chart | Top 10 Talkers |
| 분포 | Heatmap | 시간대별 트래픽 |
| 지리 | GeoMap | 국가별 트래픽 |
| 단일 값 | Stat Panel | 총 Flow 수 |

### 9.2 색상 사용 원칙

1. **의미 전달**: 빨강 = 나쁨, 초록 = 좋음
2. **일관성**: 같은 데이터는 같은 색상
3. **접근성**: Color-blind friendly (Blue/Orange 조합 권장)
4. **대비**: 배경과 충분한 대비

### 9.3 레이블링

- **축 레이블**: 명확한 단위 표시 (bps, pps, GB)
- **범례**: 간결하고 명확한 이름
- **툴팁**: 상세 정보 제공 (값, 단위, 시간)

---

## 10. 반응형 디자인

### 10.1 브레이크포인트

| 화면 크기 | 레이아웃 |
|----------|---------|
| Desktop (> 1920px) | 4-column grid |
| Laptop (1280-1920px) | 3-column grid |
| Tablet (768-1280px) | 2-column grid |
| Mobile (< 768px) | 1-column stack |

### 10.2 모바일 최적화

- **패널 높이**: 최소 300px
- **폰트 크기**: 최소 14px
- **터치 영역**: 최소 44x44px
- **스크롤**: 세로 스크롤 허용

---

## 11. 접근성 (Accessibility)

### 11.1 WCAG 2.1 준수

- **대비율**: 최소 4.5:1 (AA 등급)
- **폰트 크기**: 최소 12px
- **키보드 탐색**: Tab, Enter 지원

### 11.2 스크린 리더

- **Alt Text**: 모든 그래프에 설명 추가
- **ARIA Labels**: 테이블 헤더 명확히

---

## 12. 브랜딩

### 12.1 로고

- **Primary Logo**: "TMS Collector"
- **Font**: Roboto Bold
- **Color**: `#5794F2` (Blue)

### 12.2 대시보드 제목 포맷

```
TMS Collector - [Dashboard Name]
TMS Collector - Real-time Traffic
TMS Collector - Security Alerts
TMS Collector - Performance Metrics
```

---

## 13. 예시 대시보드 JSON

### 13.1 Real-time Stats Panel

```json
{
  "id": 1,
  "title": "Total Flows",
  "type": "stat",
  "targets": [
    {
      "rawSql": "SELECT count() FROM flows_aggregated_1m WHERE $__timeFilter(timestamp)",
      "format": "time_series"
    }
  ],
  "options": {
    "graphMode": "none",
    "colorMode": "value",
    "textMode": "value_and_name"
  },
  "fieldConfig": {
    "defaults": {
      "unit": "short",
      "decimals": 0,
      "thresholds": {
        "mode": "absolute",
        "steps": [
          {"value": 0, "color": "green"}
        ]
      }
    }
  }
}
```

---

## 14. 유지보수 가이드

### 14.1 대시보드 버전 관리

- **Git 저장**: JSON 파일로 export → Git 커밋
- **변경 로그**: 대시보드 수정 시 변경 사항 기록
- **백업**: 주기적 export

### 14.2 성능 최적화

- **쿼리 최적화**: 집계 테이블 활용
- **캐싱**: Grafana query cache 활성화
- **Refresh Rate**: 최소 10초 (실시간), 1분 (일반)

---

**문서 이력**:
- 2026-05-21: v1.0 초안 작성 (Grafana 중심)
