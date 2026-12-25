#!/usr/bin/env bash
# For an existing site stack and a separate Docker host for media.
set -euo pipefail
umask 077
cd "$(dirname "$0")/../.."
fail() { echo "$*" >&2; exit 1; }
site() { docker compose --env-file .env -f deploy/compose.yaml "$@"; }
storage() { docker compose --env-file .env.media -f deploy/compose.media.yaml "$@"; }
# Do not let inherited values override the files checked below.
unset MEDIA_DIR MEDIA_ENABLED MEDIA_SECRET MEDIA_TUNNEL_TOKEN FRONTEND_URL APP_BASE_URL TWITCH_REDIRECT_URL NOMINATIONS_OPEN
one_value() {
  local file=$1 key=$2 pattern=$3
  [[ $(grep -Ec "^[[:space:]]*(export[[:space:]]+)?$key[[:space:]]*=" "$file") == 1 ]] &&
    grep -Eq "^$key=$pattern$" "$file" || fail "Check $key in $file (one line, no quotes or spaces)"
}
ready() {
  local addr
  addr=$(site port frontend 80)
  [[ $addr =~ ^127\.0\.0\.1:[0-9]+$ ]] || fail "Unexpected frontend binding"
  for ((i=0;i<60;i++)); do
    if curl --noproxy '*' -fs --max-time 4 "http://$addr/health/ready" >/dev/null &&
       curl --noproxy '*' -fs --max-time 4 "http://$addr/api/uploads" | grep -Eq "\"enabled\":[[:space:]]*$1"; then
      echo "Site ready, uploads=$1"
      return
    fi
    sleep 3
  done
  fail "Site readiness failed. Check api and frontend logs locally."
}
save_env() {
  snapshot=$(mktemp -d "$HOME/ravshan-release-XXXXXXXX")
  cp .env "$snapshot/site.env"
  git rev-parse HEAD > "$snapshot/checkout"
  echo "Private backup directory: $snapshot"
}
set_uploads() {
  local value=$1
  one_value .env MEDIA_ENABLED '(true|false)'
  save_env
  sed -i "s/^MEDIA_ENABLED=.*/MEDIA_ENABLED=$value/" .env
  site up -d --no-deps --no-build api
  ready "$value"
}
prepare_bundle() {
  local archive=$1 expected=$2 arch digest
  [[ -f $archive && $expected =~ ^[0-9a-f]{64}$ ]] || fail "Supply the local archive and its expected SHA-256"
  digest=$(sha256sum -- "$archive")
  [[ ${digest%% *} == "$expected" ]] || fail "Wrong archive checksum"
  case "$(uname -m)" in
    x86_64) arch=amd64 ;;
    aarch64|arm64) arch=arm64 ;;
    *) fail "Unsupported CPU architecture" ;;
  esac
  export SITE_PACKAGE="$snapshot/prebuilt"
  mkdir "$SITE_PACKAGE"
  tar --no-same-owner -xzf "$archive" -C "$SITE_PACKAGE" revision "api-$arch" dist
  [[ $(cat "$SITE_PACKAGE/revision") == "$(git rev-parse HEAD)" ]] || fail "Checkout does not match package revision"
  [[ -s "$SITE_PACKAGE/api-$arch" && -s "$SITE_PACKAGE/dist/index.html" ]] || fail "Incomplete package"
  mv "$SITE_PACKAGE/api-$arch" "$SITE_PACKAGE/api"
  chmod -R u=rwX,go=rX "$SITE_PACKAGE/dist"
  cp deploy/prebuilt/*.Dockerfile deploy/Caddyfile "$SITE_PACKAGE/"
  site -f deploy/compose.prebuilt.yaml config --quiet
  echo "Package verified for linux/$arch"
}
backup_for_prebuilt() {
  local free limit partial="$snapshot/site.dump.partial"
  free=$(df -Pk "$snapshot" | awk 'END { print $4 }')
  [[ $free =~ ^[0-9]+$ && $free -gt 2097152 ]] || fail "Insufficient space to back up the database while retaining 2 GiB"
  # Bound this write even when the compressed size is unknown. A truncated
  # dump must never be treated as a successful backup.
  limit=$(( (free - 2097152) * 1024 ))
  if ! site exec -T postgres pg_dump -U ravshann -d ravshann -Fc -Z 6 --no-owner --no-privileges |
      head -c "$limit" > "$partial" || [[ $(wc -c < "$partial") -ge $limit ]]; then
    rm -f -- "$partial"
    fail "Dump failed or reached disk reserve. Running site was not replaced."
  fi
  mv "$partial" "$snapshot/site.dump"
}
case "${1:-}" in
  storage)
    [[ -f .env.media ]] || fail "Missing .env.media"
    chmod 600 .env.media
    one_value .env.media MEDIA_SECRET '[[:xdigit:]]{64}'
    one_value .env.media FRONTEND_URL 'https://ravshan\.tv'
    one_value .env.media MEDIA_DIR '/[a-zA-Z0-9_./-]+'
    one_value .env.media MEDIA_TUNNEL_TOKEN '[^[:space:]]+'
    dir=$(sed -n 's/^MEDIA_DIR=//p' .env.media)
    mount=${2:?Supply the expected mount point as the second argument}
    [[ -d $dir && $(realpath -e "$dir") == "$dir" && $dir == "${mount%/}/ravshann-uploads" ]] ||
      fail "Check MEDIA_DIR and mount path"
    mountpoint -q "$mount" || fail "Storage volume is not mounted"
    [[ $(findmnt -rn -o TARGET -T "$dir") == "$mount" ]] || fail "Unexpected filesystem"
    df -hT "$dir"
    storage config --quiet
    storage build media
    storage up -d --no-build --wait --wait-timeout 150
    for service in media cloudflared; do
      id=$(storage ps -q "$service")
      [[ -n $id && $(docker inspect -f '{{len .HostConfig.PortBindings}}' "$id") == 0 ]] ||
        fail "Check container state and port bindings"
    done
    storage exec -T media wget -qO- http://127.0.0.1:8090/health
    echo "MEDIA_PUBLIC_KEY for Wrangler"
    storage exec -T media media-server -public-key
    ;;
  site|prebuilt)
    build_config=()
    if [[ $1 == prebuilt ]]; then
      [[ $# == 3 ]] || fail "Usage: bash deploy/scripts/release.sh prebuilt ARCHIVE SHA256"
      build_config=(-f deploy/compose.prebuilt.yaml)
    fi
    [[ -f .env ]] || fail "Missing existing site .env"
    chmod 600 .env
    # The previous site release had no upload setting. Compose defaults to false.
    if grep -Eq '^[[:space:]]*(export[[:space:]]+)?MEDIA_ENABLED[[:space:]]*=' .env; then
      one_value .env MEDIA_ENABLED false
    fi
    one_value .env APP_BASE_URL 'https://ravshan\.tv'
    one_value .env FRONTEND_URL 'https://ravshan\.tv'
    one_value .env TWITCH_REDIRECT_URL 'https://ravshan\.tv/api/auth/twitch/callback'
    site config --quiet
    save_env
    if [[ $1 == prebuilt ]]; then
      prepare_bundle "$2" "$3"
      backup_for_prebuilt
    else
      site exec -T postgres pg_dump -U ravshann -d ravshann -Fc --no-owner --no-privileges > "$snapshot/site.dump"
    fi
    site exec -T postgres pg_restore --list < "$snapshot/site.dump" >/dev/null
    (cd "$snapshot" && sha256sum site.dump > site.dump.sha256 && sha256sum -c site.dump.sha256)
    site "${build_config[@]}" build api
    site "${build_config[@]}" build frontend
    if [[ $1 == prebuilt ]]; then
      available=$(df -Pk "$snapshot" | awk 'END { print $4 }')
      [[ $available =~ ^[0-9]+$ && $available -ge 1572864 ]] || fail "Less than 1.5 GiB remains. Site containers unchanged."
    fi
    site up -d --no-deps --no-build api frontend
    ready false
    ;;
  check|enable)
    one_value .env MEDIA_SECRET '[[:xdigit:]]{64}'
    site config --quiet
    # Test the image and settings that will actually be used, even after editing .env.
    result=$(site run --rm -T --no-deps api -check-media) || fail "${result:-Unable to run the API check}"
    [[ $result == *"media check passed"* ]] || fail "No signed response from storage"
    echo "media check passed"
    if [[ $1 == enable ]]; then
      set_uploads true
    fi
    ;;
  disable) set_uploads false ;;
  *) fail "Usage: bash deploy/scripts/release.sh storage MOUNT | site | prebuilt ARCHIVE SHA256 | check | enable | disable" ;;
esac
