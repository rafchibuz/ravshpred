"""Site-only queue and storage-only consumer. The SSH link carries no SQL."""
import hmac
import http.client
import json
import os
import re
import shutil
import socket
from pathlib import Path
import threading
import time
from http.server import BaseHTTPRequestHandler, HTTPServer
from uuid import UUID, uuid4

import worker as w

PREFIX = "ravshtok/v2/"
KEY = re.compile("[a-f0-9]{32}")
TOKEN = os.environ.pop("RAVSHTOK_QUEUE_KEY", "")


def complete(db, data, failed):
    uid = UUID(data["submission_id"])
    attempt = int(data["attempts"])
    lease = data["lease"]
    with db.transaction(), db.cursor() as cur:
        cur.execute("SELECT status,deleted_at FROM submissions WHERE id=%s FOR UPDATE", (uid,))
        row = cur.fetchone()
        if not row:
            return False
        # Late reports must not replace a newer attempt or undo moderation.
        cur.execute("""SELECT 1 FROM ravshtok_media WHERE submission_id=%s AND attempts=%s
            AND status='processing' AND platform IN ('instagram','tiktok')
            AND lease_until=%s AND lease_until>now() FOR UPDATE""", (uid, attempt, lease))
        if not cur.fetchone():
            return False
        if row != ("approved", None):
            cur.execute("""UPDATE ravshtok_media SET status=%s,lease_until=NULL,updated_at=now()
                WHERE submission_id=%s""", ("expired" if row[1] else "pending", uid))
            return False
        if failed:
            w.fail_job(db, data, RuntimeError())
            return True
        key = data["key"]
        if not isinstance(key, str) or not KEY.fullmatch(key):
            raise ValueError()
        for field, cap in (("duration", w.MAX_DURATION), ("width", 1080), ("height", 1920), ("size", 2**31)):
            if type(data[field]) is not int or not 0 < data[field] <= cap:
                raise ValueError()
        cur.execute("""UPDATE ravshtok_media SET status='ready',media_path=%s,poster_path=%s,
            duration_seconds=%s,width=%s,height=%s,size_bytes=%s,ready_at=now(),
            expires_at=now()+(%s * interval '1 day'),lease_until=NULL,last_error='',updated_at=now()
            WHERE submission_id=%s""", (PREFIX+key+".mp4", PREFIX+key+".webp", data["duration"],
            data["width"], data["height"], data["size"], w.INITIAL_RETENTION_DAYS, uid))
        return True


def dispatch(db, path, data):
    if path == "/claim":
        return w.claim_job(db)
    if path in ("/ready", "/failed"):
        return complete(db, data, path == "/failed")
    if path == "/cleanup":
        # Explicit tombstones are retried until the remote unlink is acknowledged.
        with db.transaction(), db.cursor() as cur:
            cur.execute("""SELECT media_path FROM ravshtok_media m JOIN submissions s ON s.id=m.submission_id
                WHERE media_path LIKE 'ravshtok/v2/%' AND
                (s.deleted_at IS NOT NULL OR m.expires_at<=now() OR m.status='expired') LIMIT 100""")
            return [row[0][len(PREFIX):-4] for row in cur.fetchall()]
    if path == "/removed":
        keys = data["keys"]
        if not isinstance(keys, list) or len(keys)>100 or not all(KEY.fullmatch(k) for k in keys):
            raise ValueError()
        with db.transaction(), db.cursor() as cur:
            cur.execute("""UPDATE ravshtok_media m SET media_path='',poster_path='',status='expired',
                size_bytes=0,lease_until=NULL,updated_at=now() FROM submissions s WHERE s.id=m.submission_id
                AND (s.deleted_at IS NOT NULL OR m.expires_at<=now() OR m.status='expired')
                AND media_path=ANY(%s)""", ([PREFIX+k+".mp4" for k in keys],))
        return True
    if path == "/known":
        with db.transaction(), db.cursor() as cur:
            cur.execute("SELECT media_path FROM ravshtok_media WHERE media_path LIKE 'ravshtok/v2/%'")
            return [row[0][len(PREFIX):-4] for row in cur.fetchall()]
    raise ValueError()


class Queue(BaseHTTPRequestHandler):
    def setup(self):
        super().setup()
        self.connection.settimeout(10)

    def log_message(self, *_):
        pass

    def do_POST(self):
        if not TOKEN or not hmac.compare_digest(self.headers.get("Authorization", "").encode(), ("Bearer "+TOKEN).encode()):
            self.send_error(403)
            return
        try:
            length = int(self.headers["Content-Length"])
            if not 0 < length <= 8192:
                raise ValueError()
            data = json.loads(self.rfile.read(length))
            with w.psycopg.connect(w.DATABASE_URL, connect_timeout=5, options="-c statement_timeout=8000") as db:
                result = dispatch(db, self.path, data)
            body = json.dumps(result).encode()
        except (ValueError, KeyError, TypeError):
            self.send_error(400)
            return
        except Exception as exc:
            w.logger.error("queue failed: %s", type(exc).__name__)
            self.send_error(503)
            return
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


class Link(http.client.HTTPConnection):
    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.settimeout(self.timeout)
        self.sock.connect("/socket/queue.sock")


def request(path, data=None):
    # No redirects or user-provided destinations. Only the private SSH sidecar.
    conn = Link("queue", timeout=20)
    try:
        conn.request("POST", path, json.dumps(data or {}), {"Authorization": "Bearer "+TOKEN})
        response = conn.getresponse()
        if response.status != 200:
            raise OSError("queue unavailable")
        return json.loads(response.read(8 << 20))
    finally:
        conn.close()


def remove(key):
    if not KEY.fullmatch(key):
        raise ValueError()
    for ext in (".mp4", ".webp"):
        (w.OUTPUT_DIR / (key+ext)).unlink(missing_ok=True)


def process(job):
    report = {name: job[name] for name in ("submission_id", "attempts", "lease")}
    key = uuid4().hex
    try:
        video, poster, metadata = w.prepare_media(job)
        try:
            w.place_media(video, w.OUTPUT_DIR / (key+".mp4"))
            w.place_media(poster, w.OUTPUT_DIR / (key+".webp"))
            for name in ("duration", "width", "height", "size"):
                report[name] = metadata[name]
        finally:
            shutil.rmtree(video.parent, ignore_errors=True)
    except Exception as exc:
        w.logger.warning("processing failed id=%s class=%s", job["submission_id"], type(exc).__name__)
        request("/failed", report)
        return
    # A missing acknowledgement can mean COMMIT succeeded. Leave the file for reconciliation.
    if request("/ready", dict(report, key=key)) is False:
        remove(key)


def sweep():
    keys = request("/cleanup")
    for key in keys:
        remove(key)
    if keys:
        request("/removed", {"keys": keys})


def reconcile():
    # /work is a dedicated mount, never the upload or published clip directory.
    if os.getenv("TMPDIR") == "/work":
        for path in Path("/work").glob("ravshtok-*"):
            if path.is_dir() and not path.is_symlink() and path.stat().st_mtime < time.time()-7200:
                shutil.rmtree(path)
    older = time.time() - 3600
    known = set(request("/known"))
    for f in w.OUTPUT_DIR.iterdir():
        name = f.name.split(".")[0]
        if KEY.fullmatch(name) and name not in known and f.stat().st_mtime < older:
            if f.name[len(name):] in (".mp4", ".webp", ".mp4.part", ".webp.part"):
                f.unlink(missing_ok=True)


def cleaner():
    last = 0
    while w.running:
        try:
            sweep()
            if time.monotonic() >= last:
                reconcile()
                last = time.monotonic()+3600
        except Exception as exc:
            w.logger.warning("cleanup deferred: %s", type(exc).__name__)
        w.stop_event.wait(30)


def start(mode):
    if mode == "local" and w.DATABASE_URL:
        return w.main()
    if not re.fullmatch("[a-fA-F0-9]{64}", TOKEN):
        raise SystemExit("Set RAVSHTOK_QUEUE_KEY to a dedicated 32-byte hex secret")
    if mode == "queue" and w.DATABASE_URL:
        w.OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
        threading.Thread(target=w.cleanup_loop, daemon=True).start()
        with HTTPServer(("0.0.0.0", 8091), Queue) as server:
            server.timeout = 1
            while w.running:
                server.handle_request()
    elif mode == "consumer" and not w.DATABASE_URL and w.PROXY_URL == "http://proxy:3128":
        w.OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
        threading.Thread(target=cleaner, daemon=True).start()
        while w.running:
            try:
                job = request("/claim")
                if job:
                    process(job)
                    continue
            except Exception as exc:
                w.logger.warning("consumer retry: %s", type(exc).__name__)
            w.stop_event.wait(w.POLL_SECONDS)
    else:
        raise SystemExit("Invalid mode or database configuration")


if __name__ == "__main__":
    start(os.getenv("RAVSHTOK_MODE", "local"))
