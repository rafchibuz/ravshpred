import os
import http.client
import threading
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from uuid import uuid4

import remote
import worker as w


class RemoteTests(unittest.TestCase):
    def test_queue_requires_own_secret(self):
        with patch.object(remote, "TOKEN", "a" * 64), patch.object(w.psycopg, "connect") as db, \
                remote.HTTPServer(("127.0.0.1", 0), remote.Queue) as server:
            thread = threading.Thread(target=server.handle_request)
            thread.start()
            conn = http.client.HTTPConnection(*server.server_address, timeout=5)
            conn.request("POST", "/claim", "{}", {"Authorization": "Bearer invalid"})
            self.assertEqual(conn.getresponse().status, 403)
            conn.close()
            thread.join(5)
            db.assert_not_called()

    def test_strict_sources(self):
        for url in ["https://instagram.com:8443/reel/A", "https://x@instagram.com/reel/B",
                    "https://vm.tiktok.com/abc/xyz", "https://www.tiktok.com/@x/video/123/abc"]:
            self.assertFalse(w.allowed_source(url))
        self.assertTrue(w.allowed_source("https://www.instagram.com/reel/X_aB-5/?igsh=abc"))
        self.assertTrue(w.allowed_source("https://vt.tiktok.com/123ABC/"))

    @unittest.skipUnless(os.getenv('TEST_DATABASE_URL'), 'isolated test database required')
    def test_queue_and_cleanup(self):
        with tempfile.TemporaryDirectory() as temp, patch.object(w, "OUTPUT_DIR", Path(temp)), \
                w.psycopg.connect(os.environ['TEST_DATABASE_URL'], autocommit=True) as db:
            db.execute("""CREATE TEMP TABLE submissions(id uuid PRIMARY KEY,status text,
                source_url text,deleted_at timestamptz);
                CREATE TEMP TABLE ravshtok_media(submission_id uuid PRIMARY KEY,platform text,
                status text DEFAULT 'pending', attempts int DEFAULT 0, next_attempt_at timestamptz DEFAULT now(),
                created_at timestamptz DEFAULT now(),updated_at timestamptz, lease_until timestamptz,
                last_error text, media_path text DEFAULT '',poster_path text DEFAULT '', duration_seconds int,
                width int,height int,size_bytes bigint,ready_at timestamptz,expires_at timestamptz)""")

            def call(path, data=None):
                return remote.dispatch(db, path, data or {})

            def add():
                uid = uuid4()
                db.execute("INSERT INTO submissions VALUES(%s,'approved','https://vm.tiktok.com/xxx/',NULL)", (uid,))
                db.execute("INSERT INTO ravshtok_media(submission_id,platform) VALUES(%s,'tiktok')", (uid,))
                return call("/claim")

            def prepare(job):
                work = Path(temp)/"work"
                work.mkdir()
                video, poster = work/"v", work/"p"
                video.write_bytes(b"mp4")
                poster.write_bytes(b"poster")
                return video, poster, dict(duration=30, width=720, height=1280, size=3, debug="not public")

            job = add()
            self.assertIsNone(call("/claim"))
            self.assertFalse(call("/ready", dict(job, attempts=4)))
            with patch.object(remote, "request", side_effect=call), patch.object(w, "prepare_media", side_effect=prepare):
                remote.process(job)
                self.assertEqual(len(call("/known")), 1)
                self.assertEqual(len(list(Path(temp).iterdir())), 2)
                self.assertFalse(call("/failed", job))
                remote.sweep()
                db.execute("UPDATE submissions SET deleted_at=now()")
                remote.sweep()
                self.assertEqual(call("/known"), [])
                self.assertEqual(list(Path(temp).iterdir()), [])
                job = add()
                db.execute("UPDATE submissions SET deleted_at=now()")
                remote.process(job)
                self.assertEqual(list(Path(temp).iterdir()), [])
                job = add()
                self.assertTrue(call("/failed", job))
                self.assertEqual(db.execute("SELECT status FROM ravshtok_media WHERE submission_id=%s",
                                            (job["submission_id"],)).fetchone()[0], "failed")
