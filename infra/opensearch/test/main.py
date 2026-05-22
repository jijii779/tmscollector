#!/usr/bin/env python3
"""
OpenSearch 접속 및 기능 테스트 프로그램
표준 라이브러리만 사용 (외부 패키지 불필요)

사용법:
    python3 main.py
    python3 main.py --host localhost --port 9200 --user admin --password "Xp3rt@0p3nS3arch#"
"""

import urllib.request
import urllib.error
import urllib.parse
import ssl
import json
import base64
import time
import argparse
import sys
from datetime import datetime


# ─────────────────────────────────────────────
# 설정
# ─────────────────────────────────────────────
DEFAULT_HOST = "localhost"
DEFAULT_PORT = 9200
DEFAULT_USER = "admin"
DEFAULT_PASSWORD = "Xp3rt@0p3nS3arch#"
TEST_INDEX = "opensearch-test"


# ─────────────────────────────────────────────
# 컬러 출력 유틸리티
# ─────────────────────────────────────────────
class Color:
    GREEN  = "\033[92m"
    RED    = "\033[91m"
    YELLOW = "\033[93m"
    CYAN   = "\033[96m"
    BOLD   = "\033[1m"
    RESET  = "\033[0m"

def ok(msg):    print(f"  {Color.GREEN}✔{Color.RESET} {msg}")
def fail(msg):  print(f"  {Color.RED}✘{Color.RESET} {msg}")
def info(msg):  print(f"  {Color.CYAN}→{Color.RESET} {msg}")
def header(msg):print(f"\n{Color.BOLD}{Color.CYAN}{'─'*50}{Color.RESET}\n{Color.BOLD}  {msg}{Color.RESET}")


# ─────────────────────────────────────────────
# HTTP 클라이언트 (표준 라이브러리)
# ─────────────────────────────────────────────
class OpenSearchClient:
    def __init__(self, host, port, user, password):
        self.base_url = f"https://{host}:{port}"
        creds = base64.b64encode(f"{user}:{password}".encode()).decode()
        self.headers = {
            "Authorization": f"Basic {creds}",
            "Content-Type": "application/json",
        }
        # 자체 서명 인증서 허용
        self.ctx = ssl.create_default_context()
        self.ctx.check_hostname = False
        self.ctx.verify_mode = ssl.CERT_NONE

    def request(self, method, path, body=None):
        url = self.base_url + path
        data = json.dumps(body).encode() if body else None
        req = urllib.request.Request(url, data=data, headers=self.headers, method=method)
        try:
            with urllib.request.urlopen(req, context=self.ctx, timeout=10) as resp:
                return resp.status, json.loads(resp.read())
        except urllib.error.HTTPError as e:
            return e.code, json.loads(e.read())
        except Exception as e:
            return 0, {"error": str(e)}

    def get(self, path):           return self.request("GET", path)
    def post(self, path, body):    return self.request("POST", path, body)
    def put(self, path, body=None):return self.request("PUT", path, body)
    def delete(self, path):        return self.request("DELETE", path)


# ─────────────────────────────────────────────
# 테스트 케이스
# ─────────────────────────────────────────────
def test_cluster_info(client):
    header("TEST 1: 클러스터 기본 정보")
    status, body = client.get("/")
    if status == 200:
        ok(f"연결 성공 (HTTP {status})")
        ok(f"클러스터명: {body.get('cluster_name')}")
        ok(f"노드명:     {body.get('name')}")
        ok(f"버전:       {body.get('version', {}).get('number')}")
        return True
    else:
        fail(f"연결 실패 (HTTP {status}): {body}")
        return False


def test_cluster_health(client):
    header("TEST 2: 클러스터 헬스")
    status, body = client.get("/_cluster/health")
    if status == 200:
        color = {"green": Color.GREEN, "yellow": Color.YELLOW, "red": Color.RED}.get(body.get("status", ""), Color.RESET)
        ok(f"상태: {color}{body.get('status', 'unknown').upper()}{Color.RESET}")
        ok(f"노드 수: {body.get('number_of_nodes')}")
        ok(f"활성 샤드: {body.get('active_shards')}")
        return True
    else:
        fail(f"헬스 조회 실패 (HTTP {status})")
        return False


def test_index_create(client):
    header("TEST 3: 인덱스 생성")
    # 기존 인덱스 삭제 (있으면)
    client.delete(f"/{TEST_INDEX}")

    status, body = client.put(f"/{TEST_INDEX}", {
        "settings": {"number_of_shards": 1, "number_of_replicas": 0},
        "mappings": {
            "properties": {
                "device_id":   {"type": "keyword"},
                "metric":      {"type": "keyword"},
                "value":       {"type": "float"},
                "status":      {"type": "keyword"},
                "protocol":    {"type": "keyword"},
                "timestamp":   {"type": "date"},
            }
        }
    })
    if status == 200:
        ok(f"인덱스 '{TEST_INDEX}' 생성 완료")
        return True
    else:
        fail(f"인덱스 생성 실패 (HTTP {status}): {body.get('error', {}).get('reason', body)}")
        return False


def test_index_document(client):
    header("TEST 4: 문서 삽입 및 검색")

    # 샘플 문서 5개 삽입
    docs = [
        {"device_id": "router-01", "metric": "cpu_usage",  "value": 85.2, "status": "warning",  "protocol": "snmp", "timestamp": datetime.utcnow().isoformat()},
        {"device_id": "router-01", "metric": "mem_usage",  "value": 42.0, "status": "normal",   "protocol": "snmp", "timestamp": datetime.utcnow().isoformat()},
        {"device_id": "switch-02", "metric": "cpu_usage",  "value": 95.1, "status": "fault",    "protocol": "snmp", "timestamp": datetime.utcnow().isoformat()},
        {"device_id": "switch-02", "metric": "if_in_bps",  "value": 1024.0, "status": "normal", "protocol": "gnmi", "timestamp": datetime.utcnow().isoformat()},
        {"device_id": "ap-03",     "metric": "signal_dbm", "value": -72.0, "status": "warning", "protocol": "icmp", "timestamp": datetime.utcnow().isoformat()},
    ]

    inserted = 0
    for doc in docs:
        status, body = client.post(f"/{TEST_INDEX}/_doc", doc)
        if status in (200, 201):
            inserted += 1
    ok(f"{inserted}/{len(docs)} 문서 삽입 완료")

    # 인덱스 갱신 대기
    time.sleep(1)
    client.post(f"/{TEST_INDEX}/_refresh", {})

    # 전체 검색
    status, body = client.post(f"/{TEST_INDEX}/_search", {"query": {"match_all": {}}, "size": 10})
    if status == 200:
        total = body.get("hits", {}).get("total", {}).get("value", 0)
        ok(f"전체 검색: {total}개 문서 조회")
    else:
        fail(f"전체 검색 실패 (HTTP {status})")
        return False

    # 조건부 검색: status=warning
    status, body = client.post(f"/{TEST_INDEX}/_search", {
        "query": {"term": {"status": "warning"}},
        "size": 10
    })
    if status == 200:
        hits = body.get("hits", {}).get("hits", [])
        ok(f"status=warning 필터: {len(hits)}개 문서 조회")
        for h in hits:
            src = h["_source"]
            info(f"  {src['device_id']} / {src['metric']} = {src['value']} ({src['status']})")
    else:
        fail(f"조건부 검색 실패 (HTTP {status})")

    # 집계: 장비별 평균 CPU
    status, body = client.post(f"/{TEST_INDEX}/_search", {
        "size": 0,
        "aggs": {
            "by_device": {
                "terms": {"field": "device_id"},
                "aggs": {"avg_value": {"avg": {"field": "value"}}}
            }
        }
    })
    if status == 200:
        buckets = body.get("aggregations", {}).get("by_device", {}).get("buckets", [])
        ok(f"장비별 집계: {len(buckets)}개 그룹")
        for b in buckets:
            info(f"  {b['key']}: 평균값 = {b['avg_value']['value']:.2f}")
    else:
        fail(f"집계 실패 (HTTP {status})")

    return True


def test_index_list(client):
    header("TEST 5: 인덱스 목록 확인")
    status, body = client.get("/_cat/indices?format=json&v=true")
    if status == 200:
        indices = [i for i in body if not i.get("index", "").startswith(".")]
        ok(f"사용자 인덱스 {len(indices)}개:")
        for idx in indices:
            info(f"  {idx.get('index', '-'):30s}  상태={idx.get('health','-')}  문서수={idx.get('docs.count','-')}")
        return True
    else:
        fail(f"인덱스 목록 조회 실패 (HTTP {status})")
        return False


def test_cleanup(client):
    header("TEST 6: 테스트 인덱스 정리")
    status, body = client.delete(f"/{TEST_INDEX}")
    if status == 200 and body.get("acknowledged"):
        ok(f"인덱스 '{TEST_INDEX}' 삭제 완료")
        return True
    else:
        fail(f"인덱스 삭제 실패 (HTTP {status}): {body}")
        return False


# ─────────────────────────────────────────────
# 메인
# ─────────────────────────────────────────────
def main():
    parser = argparse.ArgumentParser(description="OpenSearch 접속 테스트")
    parser.add_argument("--host",     default=DEFAULT_HOST)
    parser.add_argument("--port",     type=int, default=DEFAULT_PORT)
    parser.add_argument("--user",     default=DEFAULT_USER)
    parser.add_argument("--password", default=DEFAULT_PASSWORD)
    parser.add_argument("--no-cleanup", action="store_true", help="테스트 후 인덱스 유지")
    args = parser.parse_args()

    print(f"\n{Color.BOLD}OpenSearch 접속 테스트{Color.RESET}")
    print(f"  대상: https://{args.host}:{args.port}  (user: {args.user})")

    client = OpenSearchClient(args.host, args.port, args.user, args.password)

    tests = [
        test_cluster_info,
        test_cluster_health,
        test_index_create,
        test_index_document,
        test_index_list,
    ]
    if not args.no_cleanup:
        tests.append(test_cleanup)

    passed = 0
    for t in tests:
        try:
            if t(client):
                passed += 1
        except Exception as e:
            fail(f"예외 발생: {e}")

    total = len(tests)
    print(f"\n{Color.BOLD}{'─'*50}{Color.RESET}")
    color = Color.GREEN if passed == total else Color.YELLOW
    print(f"{Color.BOLD}  결과: {color}{passed}/{total}{Color.RESET}{Color.BOLD} 테스트 통과{Color.RESET}\n")

    sys.exit(0 if passed == total else 1)


if __name__ == "__main__":
    main()
