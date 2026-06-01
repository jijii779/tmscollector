# OpenSearch 헬스체크/운영 모니터링 문구

운영에서는 헬스체크를 3단계로 나눠서 보면 가장 안정적입니다.

생존 확인 (Liveness)
노드가 살아있는지
API 응답이 되는지
예시

GET https://localhost:9200
GET https://localhost:9200/_cluster/health?pretty
GET https://localhost:9200/_cat/nodes?v
서비스 품질 확인 (Readiness)
샤드가 정상 할당되는지
인덱싱/조회가 지연 없이 되는지
큐 적체가 없는지
예시

GET https://localhost:9200/_cat/indices?v
GET https://localhost:9200/_cat/shards?v
GET https://localhost:9200/_nodes/stats/jvm,fs,thread_pool,indices?pretty
운영 관제 (Monitoring)
리소스: CPU, Heap, GC, Disk watermark
처리량: flows/sec, inserts/sec, queue lag
지연: ingest latency, query latency p95/p99
오류: bulk error rate, decode error, packet drop
권장 운영 모니터링 구조

애플리케이션/데몬 메트릭은 system-metrics 인덱스에 JSON 이벤트로 적재
OpenSearch는 클러스터/노드/인덱스 상태를 API로 수집
임계치 알람을 분리 운영
알람 기준(시작점)

cluster status yellow 5분 이상 또는 red 즉시
disk 사용률 80% 경고, 90% 긴급
JVM heap 사용률 75% 경고, 85% 긴급
query latency p95 500ms 초과
bulk indexing error rate 1% 초과
queue lag 임계치(예: 100k) 초과
일일 운영 루틴

클러스터 헬스/샤드 불균형 점검
전일 인덱스 증가량과 디스크 추세 확인
GC/heap 이상 징후 확인
스냅샷 성공 여부 확인
경고 알람 원인 분석 후 튜닝 반영