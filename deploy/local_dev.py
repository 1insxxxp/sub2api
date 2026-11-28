#!/usr/bin/env python3
"""Fast, ownership-safe launcher for the Sub2API local development stack."""
from __future__ import annotations

import hashlib
import json
import os
from pathlib import Path
import shlex
import signal
import socket
import subprocess
import sys
import time
from typing import Iterable

PROJECT = Path(__file__).resolve().parents[1]
DEV_DIR = PROJECT / ".local-dev"
DATA_VOLUME = Path("/Volumes/Sub2LocalData")
DATA_DIR = DATA_VOLUME / "runtime/data"
PG_DATA = DATA_VOLUME / "postgres/data"
PG_CTL = Path("/opt/homebrew/opt/postgresql@18/bin/pg_ctl")
PG_READY = Path("/opt/homebrew/opt/postgresql@18/bin/pg_isready")
REDIS_CLI = Path("/opt/homebrew/bin/redis-cli")
REDIS_SERVER = Path("/opt/homebrew/opt/redis/bin/redis-server")
PG_PORT = 55429
REDIS_PORT = 56331
BACKEND_PORT = 8081
FRONTEND_PORT = 3000
BACKEND_BINARY = DEV_DIR / "server-dev-fast"
BACKEND_STAMP = DEV_DIR / "server-dev-fast.json"
BACKEND_PID = DEV_DIR / "backend-fast.pid"
FRONTEND_PID = DEV_DIR / "frontend-fast.pid"
BACKEND_LOG = DEV_DIR / "logs/backend-fast.log"
FRONTEND_LOG = DEV_DIR / "logs/frontend-fast.log"
BACKEND_URL = f"http://127.0.0.1:{BACKEND_PORT}"
FRONTEND_URL = f"http://127.0.0.1:{FRONTEND_PORT}"


def run(command: list[str], *, cwd: Path | None = None, timeout: int = 30) -> subprocess.CompletedProcess[str]:
    return subprocess.run(command, cwd=cwd or PROJECT, capture_output=True, text=True, timeout=timeout, check=False)


def listener_pids(port: int) -> list[int]:
    result = run(["lsof", "-nP", f"-iTCP:{port}", "-sTCP:LISTEN"])
    if result.returncode not in (0, 1):
        raise RuntimeError(result.stderr.strip() or f"Could not inspect port {port}")
    found: set[int] = set()
    for line in result.stdout.splitlines()[1:]:
        fields = line.split()
        if len(fields) > 1 and fields[1].isdigit():
            found.add(int(fields[1]))
    return sorted(found)


def process_details(pid: int) -> tuple[Path | None, str]:
    cwd_result = run(["lsof", "-a", "-p", str(pid), "-d", "cwd", "-Fn"])
    cwd = None
    for line in cwd_result.stdout.splitlines():
        if line.startswith("n"):
            cwd = Path(line[1:]).resolve()
            break
    command_result = run(["ps", "-p", str(pid), "-o", "command="])
    return cwd, command_result.stdout.strip()


def require_owned_listener(pid: int, role: str) -> None:
    cwd, command = process_details(pid)
    if role == "frontend":
        owned = cwd == (PROJECT / "frontend").resolve() and "vite" in command.lower()
    else:
        owned = cwd == PROJECT.resolve() and str(DEV_DIR) in command and "server-" in command
    if not owned:
        raise RuntimeError(
            f"端口 {FRONTEND_PORT if role == 'frontend' else BACKEND_PORT} 已被其他进程占用，"
            f"未停止该进程。请先确认并处理。PID={pid}"
        )


def stop_owned_listener(port: int, role: str) -> None:
    for pid in listener_pids(port):
        require_owned_listener(pid, role)
        os.kill(pid, signal.SIGTERM)
    deadline = time.monotonic() + 8
    while listener_pids(port) and time.monotonic() < deadline:
        time.sleep(0.1)
    if listener_pids(port):
        raise RuntimeError(f"本地 {role} 服务退出超时，保留进程供检查")


def load_environment() -> dict[str, str]:
    env_file = DEV_DIR / "env-restored"
    if not env_file.is_file():
        raise RuntimeError(f"缺少本地环境文件：{env_file}")
    script = 'set -a; source "$1"; env -0'
    result = subprocess.run(
        ["/bin/zsh", "-c", script, "local-dev", str(env_file)],
        cwd=PROJECT,
        capture_output=True,
        check=False,
    )
    if result.returncode:
        raise RuntimeError("读取本地环境文件失败")
    values = os.environ.copy()
    for item in result.stdout.split(b"\0"):
        if item and b"=" in item:
            key, value = item.split(b"=", 1)
            values[key.decode()] = value.decode()
    return values


def backend_fingerprint(env: dict[str, str]) -> str:
    """Hash the committed backend tree plus dirty/untracked build inputs."""
    digest = hashlib.sha256()
    tree = run(["git", "rev-parse", "HEAD:backend"])
    if tree.returncode:
        raise RuntimeError("无法读取 Git 中的后端源码树")
    digest.update(tree.stdout.strip().encode())
    changed = run(["git", "diff", "--binary", "HEAD", "--", "backend"])
    if changed.returncode:
        raise RuntimeError("无法读取后端源码改动")
    digest.update(changed.stdout.encode())
    untracked = run(["git", "ls-files", "--others", "--exclude-standard", "-z", "--", "backend"])
    if untracked.returncode:
        raise RuntimeError("无法读取新增的后端构建文件")
    for raw_path in sorted(filter(None, untracked.stdout.split("\0"))):
        path = PROJECT / raw_path
        if not path.is_file() or path.name.endswith("_test.go"):
            continue
        relative = path.relative_to(PROJECT).as_posix().encode()
        payload = path.read_bytes()
        digest.update(len(relative).to_bytes(4, "big"))
        digest.update(relative)
        digest.update(len(payload).to_bytes(8, "big"))
        digest.update(payload)
    version = env.get("GOVERSION")
    if not version:
        result = run(["go", "env", "GOVERSION"], cwd=PROJECT / "backend", timeout=10)
        if result.returncode:
            raise RuntimeError("无法读取 Go 工具链版本")
        version = result.stdout.strip()
    digest.update(version.encode())
    digest.update(env.get("CGO_ENABLED", "").encode())
    return digest.hexdigest()


def runtime_fingerprint(env: dict[str, str], config: bytes) -> str:
    digest = hashlib.sha256(config)
    for key, value in sorted(env.items()):
        if key.startswith(("DATABASE_", "POSTGRES_", "REDIS_", "JWT_", "TOTP_", "SERVER_", "DATA_", "RUN_MODE", "GATEWAY_")):
            digest.update(key.encode())
            digest.update(b"\0")
            digest.update(value.encode())
            digest.update(b"\0")
    return digest.hexdigest()


def load_runtime_config(env: dict[str, str]) -> bytes:
    config_path = Path(env.get("DATA_DIR", str(DATA_DIR))) / "config.yaml"
    if not config_path.is_file():
        raise RuntimeError(f"本地配置文件不存在：{config_path}")
    return config_path.read_bytes()


def local_version() -> str:
    result = run(["git", "rev-parse", "--short=10", "HEAD"])
    if result.returncode:
        raise RuntimeError("无法识别当前 Git 提交")
    return result.stdout.strip()


def binary_matches(binary: Path, source_hash: str, runtime_hash: str, commit: str) -> bool:
    if not binary.is_file() or not BACKEND_STAMP.is_file():
        return False
    try:
        stamp = json.loads(BACKEND_STAMP.read_text())
    except (OSError, json.JSONDecodeError):
        return False
    if stamp.get("source") != source_hash or not stamp.get("commit"):
        return False
    result = run([str(binary), "-version"], timeout=5)
    return result.returncode == 0 and f"commit: {stamp['commit']}" in result.stdout


def ensure_backend_binary(env: dict[str, str], config: bytes) -> tuple[bool, str, str, str]:
    source_hash = backend_fingerprint(env)
    runtime_hash = runtime_fingerprint(env, config)
    commit = local_version()
    if binary_matches(BACKEND_BINARY, source_hash, runtime_hash, commit):
        stamp = json.loads(BACKEND_STAMP.read_text())
        return False, source_hash, runtime_hash, stamp["commit"]

    clean = run(["git", "status", "--porcelain", "--untracked-files=all", "--", "backend"])
    if clean.returncode == 0 and not clean.stdout.strip():
        for candidate in [DEV_DIR / "server-integrated-new", DEV_DIR / "server-current", DEV_DIR / "server-precharge"]:
            if candidate == BACKEND_BINARY or not candidate.is_file():
                continue
            version_output = run([str(candidate), "-version"], timeout=5)
            import re
            match = re.search(r"commit: ([0-9a-f]{7,40})", version_output.stdout)
            if version_output.returncode == 0 and match:
                binary_commit = match.group(1)
                source_tree = run(["git", "rev-parse", "HEAD:backend"])
                binary_tree = run(["git", "rev-parse", f"{binary_commit}:backend"])
                if source_tree.returncode or binary_tree.returncode or source_tree.stdout.strip() != binary_tree.stdout.strip():
                    continue
                link_tmp = BACKEND_BINARY.with_name(f"{BACKEND_BINARY.name}.{os.getpid()}.tmp")
                link_tmp.unlink(missing_ok=True)
                os.symlink(candidate, link_tmp)
                os.replace(link_tmp, BACKEND_BINARY)
                stamp_tmp = BACKEND_STAMP.with_suffix(".tmp")
                stamp_tmp.write_text(json.dumps({"source": source_hash, "runtime": runtime_hash, "commit": binary_commit}))
                os.chmod(stamp_tmp, 0o600)
                os.replace(stamp_tmp, BACKEND_STAMP)
                return False, source_hash, runtime_hash, binary_commit

    temporary = BACKEND_BINARY.with_name(f"{BACKEND_BINARY.name}.{os.getpid()}.tmp")
    command = [
        "go", "build", "-p", "2", "-ldflags",
        f"-X main.Version=0.2.25 -X main.Commit={commit}",
        "-o", str(temporary), "./cmd/server",
    ]
    print("后端源码或运行配置已变化，正在编译...", flush=True)
    result = subprocess.run(command, cwd=PROJECT / "backend", check=False)
    if result.returncode:
        temporary.unlink(missing_ok=True)
        raise RuntimeError("后端编译失败")
    os.chmod(temporary, 0o700)
    os.replace(temporary, BACKEND_BINARY)
    stamp_tmp = BACKEND_STAMP.with_suffix(".tmp")
    stamp_tmp.write_text(json.dumps({"source": source_hash, "runtime": runtime_hash, "commit": commit}))
    os.chmod(stamp_tmp, 0o600)
    os.replace(stamp_tmp, BACKEND_STAMP)
    return True, source_hash, runtime_hash, commit


def wait_http(url: str, expected: int = 200, timeout: float = 30) -> None:
    deadline = time.monotonic() + timeout
    last_error = "not responding"
    while time.monotonic() < deadline:
        result = run(["curl", "--noproxy", "*", "-sS", "-o", "/dev/null", "-w", "%{http_code}", "--max-time", "3", url], timeout=4)
        if result.returncode == 0 and result.stdout.strip() == str(expected):
            return
        last_error = result.stderr.strip() or result.stdout.strip()
        time.sleep(0.2)
    raise RuntimeError(f"{url} 未正常响应（{last_error}）")


def ensure_database_and_redis() -> None:
    if not DATA_VOLUME.is_mount() or not PG_DATA.is_dir() or not DATA_DIR.is_dir():
        raise RuntimeError("Sub2LocalData 外接磁盘未挂载或本地数据库/数据目录不存在")
    PG_READY_CMD = str(PG_READY)
    if run([PG_READY_CMD, "-h", "127.0.0.1", "-p", str(PG_PORT)], timeout=5).returncode:
        result = run([
            str(PG_CTL), "-D", str(PG_DATA), "-l", str(DATA_VOLUME / "runtime/postgres.log"),
            "-o", f"-h 127.0.0.1 -p {PG_PORT} -k {DATA_VOLUME / 'runtime/pgsocket'}", "start",
        ], timeout=45)
        if result.returncode:
            raise RuntimeError("本地 PostgreSQL 启动失败")
    if run([str(REDIS_CLI), "-h", "127.0.0.1", "-p", str(REDIS_PORT), "ping"], timeout=5).returncode:
        result = run([
            str(REDIS_SERVER), "--bind", "127.0.0.1", "--port", str(REDIS_PORT), "--daemonize", "yes",
            "--dir", str(DATA_VOLUME / "runtime/redis"),
            "--pidfile", str(DATA_VOLUME / "runtime/redis/redis.pid"),
            "--logfile", str(DATA_VOLUME / "runtime/logs/redis.log"),
        ], timeout=10)
        if result.returncode:
            raise RuntimeError("本地 Redis 启动失败")
    wait_command([str(PG_READY), "-h", "127.0.0.1", "-p", str(PG_PORT)], timeout=15)
    wait_command([str(REDIS_CLI), "-h", "127.0.0.1", "-p", str(REDIS_PORT), "ping"], expected="PONG", timeout=10)


def wait_command(command: list[str], expected: str | None = None, timeout: float = 10) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        result = run(command, timeout=4)
        if result.returncode == 0 and (expected is None or result.stdout.strip() == expected):
            return
        time.sleep(0.2)
    raise RuntimeError(f"本地依赖未能就绪：{Path(command[0]).name}")


def spawn_backend() -> int:
    DEV_DIR.joinpath("logs").mkdir(parents=True, exist_ok=True)
    env = load_environment()
    with BACKEND_LOG.open("ab") as log:
        process = subprocess.Popen(
            [str(BACKEND_BINARY)], cwd=PROJECT, env=env,
            stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT, start_new_session=True,
        )
    BACKEND_PID.write_text(str(process.pid))
    wait_http(BACKEND_URL + "/health")
    return process.pid


def spawn_frontend() -> int:
    DEV_DIR.joinpath("logs").mkdir(parents=True, exist_ok=True)
    env = os.environ.copy()
    env["VITE_DEV_PROXY_TARGET"] = BACKEND_URL
    env["VITE_DEV_PORT"] = str(FRONTEND_PORT)
    with FRONTEND_LOG.open("ab") as log:
        process = subprocess.Popen(
            ["pnpm", "exec", "vite", "--host", "127.0.0.1", "--port", str(FRONTEND_PORT), "--strictPort"],
            cwd=PROJECT / "frontend", env=env,
            stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT, start_new_session=True,
        )
    FRONTEND_PID.write_text(str(process.pid))
    wait_http(FRONTEND_URL + "/")
    return process.pid


def start() -> None:
    started = time.monotonic()
    ensure_database_and_redis()
    env = load_environment()
    config = load_runtime_config(env)
    rebuilt, source_hash, runtime_hash, commit = ensure_backend_binary(env, config)
    print(f"后端二进制：{'已重编译' if rebuilt else '复用'}，dev {commit}")

    backend_pids = listener_pids(BACKEND_PORT)
    if backend_pids:
        if len(backend_pids) != 1:
            raise RuntimeError(f"后端端口存在多个监听进程：{backend_pids}")
        pid = backend_pids[0]
        require_owned_listener(pid, "backend")
        if binary_matches(BACKEND_BINARY, source_hash, runtime_hash, commit):
            active_binary = Path(process_details(pid)[1].split()[0]).resolve()
            stamp = json.loads(BACKEND_STAMP.read_text()) if BACKEND_STAMP.exists() else {}
            runtime_changed = stamp.get("runtime") != runtime_hash
            if active_binary == BACKEND_BINARY.resolve() and not runtime_changed:
                wait_http(BACKEND_URL + "/health")
                print(f"复用后端 PID {pid}")
            else:
                stop_owned_listener(BACKEND_PORT, "backend")
                print(f"后端已按需重启 PID {spawn_backend()}")
        else:
            stop_owned_listener(BACKEND_PORT, "backend")
            print(f"后端已按需重启 PID {spawn_backend()}")
    else:
        print(f"后端已启动 PID {spawn_backend()}")

    stamp_tmp = BACKEND_STAMP.with_suffix(".tmp")
    stamp_tmp.write_text(json.dumps({"source": source_hash, "runtime": runtime_hash, "commit": commit}))
    os.chmod(stamp_tmp, 0o600)
    os.replace(stamp_tmp, BACKEND_STAMP)

    frontend_pids = listener_pids(FRONTEND_PORT)
    if frontend_pids:
        if len(frontend_pids) != 1:
            raise RuntimeError(f"前端端口存在多个监听进程：{frontend_pids}")
        pid = frontend_pids[0]
        require_owned_listener(pid, "frontend")
        wait_http(FRONTEND_URL + "/")
        proxy = run(["curl", "--noproxy", "*", "-fsS", "--max-time", "5", FRONTEND_URL + "/api/v1/settings/public"], timeout=6)
        if proxy.returncode:
            stop_owned_listener(FRONTEND_PORT, "frontend")
            print(f"前端代理已按需重启 PID {spawn_frontend()}")
        else:
            print(f"复用前端 PID {pid}")
    else:
        print(f"前端已启动 PID {spawn_frontend()}")
    print(f"本地开发环境已就绪：{FRONTEND_URL}（{time.monotonic()-started:.2f}s）")


def status() -> None:
    for label, port, url in [
        ("PostgreSQL", PG_PORT, str(PG_READY)),
        ("Redis", REDIS_PORT, str(REDIS_CLI)),
        ("后端", BACKEND_PORT, BACKEND_URL + "/health"),
        ("前端", FRONTEND_PORT, FRONTEND_URL + "/"),
    ]:
        pids = listener_pids(port)
        print(f"{label}: {'运行中 PID '+','.join(map(str,pids)) if pids else '未运行'}")
    for url in [BACKEND_URL + "/health", FRONTEND_URL + "/"]:
        if listener_pids(int(url.split(":")[-1].split("/")[0])):
            try:
                wait_http(url, timeout=3)
                print(f"  {url}: HTTP 200")
            except RuntimeError as error:
                print(f"  {url}: {error}")


def main() -> int:
    if len(sys.argv) != 2 or sys.argv[1] not in {"start", "status"}:
        print(f"Usage: {Path(sys.argv[0]).name} start|status", file=sys.stderr)
        return 2
    try:
        start() if sys.argv[1] == "start" else status()
    except (OSError, RuntimeError, subprocess.TimeoutExpired) as error:
        print(f"本地启动失败：{error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
