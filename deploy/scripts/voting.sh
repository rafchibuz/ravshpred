#!/usr/bin/env bash
# Switch ballots only on an already deployed site. Never rebuild or start dependencies.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
unset NOMINATIONS_OPEN
site() { docker compose --env-file .env -f deploy/compose.yaml "$@"; }
case "${1:-}" in
  open) value=true ;;
  close) value=false ;;
  *) echo 'Usage: bash deploy/scripts/voting.sh open|close' >&2; exit 1 ;;
esac
test -f .env
site config --quiet
if [[ $value == true ]]; then
  available=$(site exec -T postgres psql -X -v ON_ERROR_STOP=1 -U ravshann -d ravshann -Atc "
    SELECT EXISTS (SELECT 1 FROM twitch_rating_snapshot_entries WHERE snapshot_key='all:2026')
    OR EXISTS (SELECT 1 FROM twitch_rating_snapshot_entries WHERE snapshot_key='all:all'
      AND (payload->>'last_activity')::timestamptz >= '2026-01-01 00:00:00+03'
      AND (payload->>'last_activity')::timestamptz < '2027-01-01 00:00:00+03');")
  [[ $available == t ]] || { echo "No eligible chatters yet"; exit 1; }
fi
snapshot=$(mktemp -d "$HOME/ravshan-vote-XXXXXXXX")
cp .env "$snapshot/site.env"
echo "Previous settings saved in $snapshot"
sed -i -E '/^[[:space:]]*(export[[:space:]]+)?NOMINATIONS_OPEN[[:space:]]*=/d' .env
printf '\nNOMINATIONS_OPEN=%s\n' "$value" >> .env
site up -d --no-deps --no-build api
addr=$(site port frontend 80)
[[ $addr =~ ^127\.0\.0\.1:[0-9]+$ ]]
for ((i=0;i<45;i++)); do
  if data=$(curl --noproxy '*' -fs --max-time 4 "http://$addr/api/year/nominations") &&
     grep -Eq "\"open\":[[:space:]]*$value" <<<"$data"; then
    echo "NOMINATIONS_OPEN=$value"
    exit 0
  fi
  sleep 2
done
echo "Could not verify ballot state. Check API logs." >&2
exit 1
