#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

E2E_SERVER_URL="${E2E_SERVER_URL:-https://127.0.0.1:8443}"
E2E_API_KEY="${E2E_API_KEY:-test-api-key-12345}"
E2E_GROUP="${E2E_GROUP:-default}"
E2E_TIMEOUT_SECONDS="${E2E_TIMEOUT_SECONDS:-8}"

HTTP_STATUS=""
HTTP_BODY=""
PUBKEY1=""
PUBKEY2=""
PUBKEY3=""

fail() {
	echo "[FAIL] $*" >&2
	exit 1
}

pass() {
	echo "[PASS] $*"
}

need_cmd() {
	if ! command -v "$1" >/dev/null 2>&1; then
		fail "missing required command: $1"
	fi
}

json_get() {
	local key="$1"
	local body="$2"
	python3 - "$key" "$body" <<'PY'
import json
import sys

key = sys.argv[1]
raw = sys.argv[2]
if not raw.strip():
		print("")
		sys.exit(0)

obj = json.loads(raw)
val = obj.get(key, "")
if isinstance(val, bool):
		print("true" if val else "false")
elif val is None:
		print("")
else:
		print(str(val))
PY
}

request_post() {
	local path="$1"
	local payload="$2"
	local raw
	raw="$(curl -sk --max-time "$E2E_TIMEOUT_SECONDS" \
		-H "Content-Type: application/json" \
		-X POST "${E2E_SERVER_URL}${path}" \
		-d "$payload" \
		-w $'\n%{http_code}')" || fail "request failed: POST ${path}"
	HTTP_STATUS="${raw##*$'\n'}"
	HTTP_BODY="${raw%$'\n'*}"
}

request_get() {
	local path="$1"
	local raw
	raw="$(curl -sk --max-time "$E2E_TIMEOUT_SECONDS" \
		-X GET "${E2E_SERVER_URL}${path}" \
		-w $'\n%{http_code}')" || fail "request failed: GET ${path}"
	HTTP_STATUS="${raw##*$'\n'}"
	HTTP_BODY="${raw%$'\n'*}"
}

assert_status() {
	local expected="$1"
	if [[ "$HTTP_STATUS" != "$expected" ]]; then
		fail "expected HTTP ${expected}, got ${HTTP_STATUS}; body=${HTTP_BODY}"
	fi
}

cleanup() {
	if [[ -n "$PUBKEY2" ]]; then
		request_post "/unregister" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY2}\",\"api_key\":\"${E2E_API_KEY}\"}" || true
	fi
	if [[ -n "$PUBKEY3" ]]; then
		request_post "/unregister" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY3}\",\"api_key\":\"${E2E_API_KEY}\"}" || true
	fi
	if [[ -n "$PUBKEY1" ]]; then
		request_post "/unregister" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"api_key\":\"${E2E_API_KEY}\"}" || true
	fi
}

generate_pubkeys() {
	local tmp_go
	tmp_go="$(mktemp /tmp/isoguard-e2e-keys-XXXXXX.go)"
	cat >"$tmp_go" <<'GO'
package main

import (
	"fmt"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func main() {
	for i := 0; i < 3; i++ {
		k, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			panic(err)
		}
		fmt.Println(k.PublicKey().String())
	}
}
GO

	local out
	out="$(cd "$REPO_ROOT" && go run "$tmp_go")" || {
		rm -f "$tmp_go"
		fail "failed to generate test public keys"
	}
	rm -f "$tmp_go"

	PUBKEY1="$(printf '%s\n' "$out" | sed -n '1p')"
	PUBKEY2="$(printf '%s\n' "$out" | sed -n '2p')"
	PUBKEY3="$(printf '%s\n' "$out" | sed -n '3p')"

	[[ -n "$PUBKEY1" && -n "$PUBKEY2" && -n "$PUBKEY3" ]] || fail "empty generated public keys"
}

main() {
	need_cmd curl
	need_cmd go
	need_cmd python3

	trap cleanup EXIT

	echo "IsoGuard E2E usability check"
	echo "  server: ${E2E_SERVER_URL}"
	echo "  group : ${E2E_GROUP}"

	generate_pubkeys

	request_get "/healthz"
	assert_status "200"
	[[ "$HTTP_BODY" == "ok" ]] || fail "healthz body expected 'ok', got '${HTTP_BODY}'"
	pass "health check"

	request_post "/register" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"name\":\"e2e-node1\",\"api_key\":\"wrong-key\",\"version\":\"1.0.0\"}"
	assert_status "401"
	[[ "$(json_get code "$HTTP_BODY")" == "UNAUTHORIZED" ]] || fail "expected UNAUTHORIZED body, got ${HTTP_BODY}"
	pass "auth rejection"

	request_post "/register" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"name\":\"e2e-node1\",\"api_key\":\"${E2E_API_KEY}\",\"version\":\"1.0.0\"}"
	assert_status "200"
	local ip1_cidr
	local ip1
	ip1_cidr="$(json_get virtual_ip "$HTTP_BODY")"
	ip1="${ip1_cidr%/*}"
	[[ -n "$ip1" && "$ip1" != "$ip1_cidr" ]] || fail "invalid virtual_ip in response: ${HTTP_BODY}"
	pass "register node1 -> ${ip1_cidr}"

	request_post "/register" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"name\":\"e2e-node1\",\"api_key\":\"${E2E_API_KEY}\",\"version\":\"1.0.0\"}"
	assert_status "200"
	local ip1_repeat
	ip1_repeat="$(json_get virtual_ip "$HTTP_BODY")"
	[[ "$ip1_repeat" == "$ip1_cidr" ]] || fail "idempotent register mismatch: ${ip1_repeat} != ${ip1_cidr}"
	pass "register idempotency"

	request_post "/register" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY2}\",\"name\":\"e2e-node2\",\"api_key\":\"${E2E_API_KEY}\",\"version\":\"1.0.0\"}"
	assert_status "200"
	local ip2_cidr
	local ip2
	ip2_cidr="$(json_get virtual_ip "$HTTP_BODY")"
	ip2="${ip2_cidr%/*}"
	[[ -n "$ip2" && "$ip2" != "$ip1" ]] || fail "node2 virtual_ip invalid or duplicated: ${ip2_cidr}"
	pass "register node2 -> ${ip2_cidr}"

	request_post "/unregister" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"api_key\":\"${E2E_API_KEY}\"}"
	assert_status "200"
	[[ "$(json_get removed "$HTTP_BODY")" == "true" ]] || fail "expected removed=true, got ${HTTP_BODY}"
	[[ "$(json_get released_ip "$HTTP_BODY")" == "$ip1" ]] || fail "expected released_ip=${ip1}, got ${HTTP_BODY}"
	pass "unregister node1 releases ${ip1}"

	request_post "/unregister" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY1}\",\"api_key\":\"${E2E_API_KEY}\"}"
	assert_status "200"
	[[ "$(json_get removed "$HTTP_BODY")" == "false" ]] || fail "expected idempotent removed=false, got ${HTTP_BODY}"
	pass "unregister idempotency"

	request_post "/register" "{\"group_id\":\"${E2E_GROUP}\",\"public_key\":\"${PUBKEY3}\",\"name\":\"e2e-node3\",\"api_key\":\"${E2E_API_KEY}\",\"version\":\"1.0.0\"}"
	assert_status "200"
	local ip3_cidr
	local ip3
	ip3_cidr="$(json_get virtual_ip "$HTTP_BODY")"
	ip3="${ip3_cidr%/*}"
	[[ "$ip3" == "$ip1" ]] || fail "expected recycled ip ${ip1}, got ${ip3_cidr}"
	pass "IP recycle after unregister"

	echo
	echo "All checks passed."
	echo "  node1: ${ip1_cidr} (removed)"
	echo "  node2: ${ip2_cidr}"
	echo "  node3: ${ip3_cidr} (recycled)"
}

main "$@"
