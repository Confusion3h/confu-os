"""E2E test: real Hub/PC CLI, temporary data and a fake Codex executable.
Usage: python3 tests/smoke.py /absolute/path/to/confu
"""
import json
import os
import pathlib
import pty
import select
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.request

binary = str(pathlib.Path(sys.argv[1]).resolve())
with tempfile.TemporaryDirectory() as tmp:
    root = pathlib.Path(tmp)
    repo = root / "repo"
    repo.mkdir()
    (repo / ".git").mkdir()
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    origin = f"http://127.0.0.1:{port}"
    env = {
        **os.environ,
        "CONFU_HUB": origin,
        "CONFU_BIND": f"127.0.0.1:{port}",
        "CONFU_DATA": str(root / "state"),
        "CONFU_PC_TOKEN": "7" * 64,
        "CONFU_PHONE_TOKEN": "8" * 64,
        "PATH": f"{root}:{os.environ['PATH']}",
    }
    fake = root / "codex"
    fake.write_text(
        "#!/usr/bin/env python3\n"
        "import os, pathlib, sys\n"
        "assert 'CONFU_PC_TOKEN' not in os.environ and 'CONFU_PHONE_TOKEN' not in os.environ\n"
        "assert sys.argv[sys.argv.index('--sandbox')+1]=='read-only'\n"
        "assert sys.argv[-1]=='-' and 'Prompt dal telefono' in sys.stdin.read()\n"
        "pathlib.Path(sys.argv[sys.argv.index('-o')+1]).write_text('Risposta di prova')\n"
    )
    fake.chmod(0o700)

    def call(path, body=None):
        data = json.dumps(body).encode() if body is not None else None
        req = urllib.request.Request(origin + path, data=data, headers={
            "Authorization": "Bearer " + env["CONFU_PHONE_TOKEN"],
            "Content-Type": "application/json",
        })
        with urllib.request.urlopen(req, timeout=1) as response:
            return json.load(response)

    def approve(job_id, approval, share=False):
        pid, fd = pty.fork()
        if pid == 0:
            os.chdir(repo)
            os.execve(binary, [binary, "review", "-id", job_id], env)

        def until(fragment):
            read = b""
            deadline = time.monotonic() + 6
            while fragment not in read:
                remaining = deadline - time.monotonic()
                if remaining <= 0 or not select.select([fd], [], [], remaining)[0]:
                    raise AssertionError(read)
                read += os.read(fd, 8192)

        try:
            until(b"Scrivi ESEGUI oppure RIFIUTA")
            os.write(fd, (approval + "\n").encode())
            if share:
                until(b"Digita CONDIVIDI")
                os.write(fd, b"CONDIVIDI\n")
            _, status = os.waitpid(pid, 0)
            assert os.waitstatus_to_exitcode(status) == 0, status
        finally:
            os.close(fd)

    hub = subprocess.Popen([binary, "hub"], env=env)
    worker = None
    try:
        for i in range(50):
            try:
                assert call("/api/state")["wakeAvailable"] is False
                break
            except OSError:
                time.sleep(0.1)
        else:
            raise RuntimeError("hub did not start")
        worker = subprocess.Popen([binary, "worker"], env=env)
        for i in range(50):
            if call("/api/state")["online"]:
                break
            time.sleep(0.1)
        else:
            raise RuntimeError("worker did not report online")
        def enqueue(text):
            return call("/api/jobs", {"prompt": text, "agent": "codex"})
        a = enqueue("Rifiutami")
        approve(a["id"], "RIFIUTA")
        assert call("/api/state")["jobs"][0]["state"] == "rejected"
        b = enqueue("Prompt dal telefono")
        approve(b["id"], "ESEGUI", share=True)
        j = call("/api/state")["jobs"][0]
        assert j["state"] == "done" and j["output"] == "Risposta di prova", j
        print("PASS: live hub, worker, queue, local rejection/approval, isolated CLI arguments, confirmed share")
    finally:
        if worker:
            worker.terminate()
            worker.wait(timeout=5)
        hub.terminate()
        hub.wait(timeout=5)
