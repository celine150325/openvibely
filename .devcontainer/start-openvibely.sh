#!/usr/bin/env bash
export PORT=3001 OPENVIBELY_NO_BROWSER=true OPENVIBELY_ENABLE_LOCAL_REPO_PATH=true ENVIRONMENT=development OAUTH_REDIRECT_MODE=localhost_manual OPENVIBELY_APP_DATA_DIR=/workspaces/.openvibely
BIN=/workspaces/openvibely/bin/openvibely
CS="${CODESPACE_NAME:-}"

if ! curl -fsS -m 3 http://127.0.0.1:3001/api/system/health >/dev/null 2>&1; then
  nohup "$BIN" >/tmp/ov-server.log 2>&1 &
fi

for i in 1 2 3 4 5 6 7 8; do
  curl -fsS -m 3 http://127.0.0.1:3001/api/system/health >/dev/null 2>&1 && break
  sleep 2
done

if [ -n "$CS" ]; then
  if ! gh codespace ports -c "$CS" --json sourcePort 2>/dev/null | grep -q 3001; then
    (timeout 6 gh codespace ports forward 3001:13001 -c "$CS" >/dev/null 2>&1 &)
    sleep 3
  fi
  gh codespace ports visibility 3001:public -c "$CS" >/dev/null 2>&1 || true
fi