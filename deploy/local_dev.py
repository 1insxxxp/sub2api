#!/usr/bin/env python3
"""Start the local Sub2API stack, reusing healthy services and unchanged builds."""
from __future__ import annotations

import argparse
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import signal
import subprocess
import sys
import time
import urllib.error
import urllib.request

PROJECT = Path(__file__).resolve().parents[1]
DEV_DIR = PROJECT / ".local-dev"
VOLUME = Path("/Volumes/Sub2LocalData")
PG_BIN = Path("/opt/homebrew/opt/postgresql@18/bin")
BINARY = DEV_DIR / "server-dev-fast"
BUILD_STATE = DEV_DIR / "fast-build.json"
RUN_STATE = DEV_DIR / "fast-runtime.json"
BACKEND_URL = "http://127.0.0.1:8081"
FRONTEND_URL = "http://127.0.0.1:3000"
BUILD_LINK_FLAGS = "-s -w"
HTTP = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def run(args, *, cwd=None, timeout=20, env=None):
    return subprocess.run(args, cwd=cwd or PROJECT, capture_output=True, text=True,
                          timeout=timeout, env=env, check=False)


def read_state(path):
    try:
        return json.loads(path.read_text())
    except (OSError, ValueError):
        return {}


def write_state(path, value):
    temporary = path.with_name(path.name + f".{os.getpid()}.tmp")
    temporary.write_text(json.dumps(value))
    temporary.chmod(0o600)
    os.replace(temporary, path)


def load_environment():
    env_file = DEV_DIR / "env-restored"
    if not env_file.is_file():
        raise RuntimeError("缺少本地 .local-dev/env-restored 环境文件")
    result = subprocess.run(["/bin/zsh", "-c", 'set -ae; source "$1"; env -0', "local-dev", str(env_file)],
                            cwd=PROJECT, capture_output=True, timeout=10)
    if result.returncode:
        raise RuntimeError("本地环境文件加载失败，请检查该文件")
    env = dict(item.decode().split("=", 1) for item in result.stdout.split(b"\0") if b"=" in item)
    expected = {"DATABASE_HOST": "127.0.0.1", "DATABASE_PORT": "55429", "REDIS_HOST": "127.0.0.1",
                "REDIS_PORT": "56331", "SERVER_HOST": "127.0.0.1", "SERVER_PORT": "8081",
                "DATA_DIR": str(VOLUME / "runtime/data")}
    if any(env.get(key) != value for key, value in expected.items()):
        raise RuntimeError("环境文件与已记录的本机数据库/端口不符，请先核对配置")
    return env


def backend_fingerprint(env):
    digest = hashlib.sha256(BUILD_LINK_FLAGS.encode() + b"\0")
    # Reuse Git blob IDs for unchanged files and hash worktree edits as blobs.
    # This keeps the fingerprint stable when identical contents enter the index.
    index = run(["git", "ls-files", "--stage", "-z", "--", "backend"])
    changed = run(["git", "diff-files", "--name-only", "-z", "--", "backend"])
    added = run(["git", "ls-files", "--others", "--exclude-standard", "-z", "--", "backend"])
    object_format = run(["git", "rev-parse", "--show-object-format"])
    if any(result.returncode for result in (index, changed, added, object_format)):
        raise RuntimeError("无法检查后端源码")
    blobs = {}
    for entry in filter(None, index.stdout.split("\0")):
        metadata, name = entry.split("\t", 1)
        _, blob, stage = metadata.split()
        if stage != "0":
            raise RuntimeError("后端源码存在未解决的合并冲突")
        blobs[name] = blob
    for name in set(filter(None, (changed.stdout + added.stdout).split("\0"))):
        if name.endswith("_test.go"):
            continue
        path = PROJECT / name
        try:
            payload = path.read_bytes()
        except (FileNotFoundError, IsADirectoryError):
            blobs.pop(name, None)
            continue
        blob = hashlib.new(object_format.stdout.strip())
        blob.update(f"blob {len(payload)}\0".encode())
        blob.update(payload)
        blobs[name] = blob.hexdigest()
    for name, blob in sorted(blobs.items()):
        if not name.endswith("_test.go"):
            digest.update(f"{name}\0{blob}\0".encode())
    if env.get("GOVERSION"):
        identity = env["GOVERSION"]
    else:
        result = run(["go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT"], env=env)
        if result.returncode:
            raise RuntimeError("无法读取 Go 编译环境")
        identity = result.stdout
    digest.update(identity.encode())
    return digest.hexdigest()


def runtime_fingerprint(env, config):
    # Hash only; no plaintext credentials are stored in runtime metadata.
    prefixes = ("DATABASE_", "POSTGRES_", "REDIS_", "JWT_", "TOTP_", "SERVER_", "DATA_", "GATEWAY_")
    stable_env = {
        key: value for key, value in env.items()
        if key.startswith(prefixes) or key.endswith("_ENABLED")
        or key in {"RUN_MODE", "CONFIG_FILE", "LOG_FORMAT", "GOMAXPROCS", "TZ"}
    }
    return hashlib.sha256(config + json.dumps(stable_env, sort_keys=True).encode()).hexdigest()


def listener_pids(port):
    result = run(["lsof", "-nP", "-t", f"-iTCP:{port}", "-sTCP:LISTEN"])
    if result.returncode not in (0, 1):
        raise RuntimeError(f"无法检查端口 {port}")
    return sorted({int(value) for value in result.stdout.split()})


def process_details(pid):
    result = run(["lsof", "-a", "-p", str(pid), "-d", "cwd", "-Fn"])
    cwd = next((Path(line[1:]).resolve() for line in result.stdout.splitlines() if line.startswith("n")), None)
    return cwd, run(["ps", "-p", str(pid), "-o", "command="]).stdout.strip()


def process_binary_path(pid):
    cwd, command = process_details(pid)
    args = shlex.split(command)
    return ((cwd or PROJECT) / args[0]).resolve() if args else None


def require_owned_listener(pid, role):
    cwd, command = process_details(pid)
    if role == "frontend":
        owned = cwd is not None and cwd.resolve() == (PROJECT / "frontend").resolve() and "vite" in command
    else:
        binary = process_binary_path(pid)
        owned = (cwd is not None and cwd.resolve() == PROJECT.resolve() and binary is not None
                 and binary.is_relative_to(DEV_DIR.resolve()) and binary.name.startswith("server-"))
    if not owned:
        raise RuntimeError(f"端口被其他进程占用，未停止该进程。角色={role} PID={pid}")


def stop_app(port, role):
    for pid in listener_pids(port):
        require_owned_listener(pid, role)
        os.kill(pid, signal.SIGTERM)
    deadline = time.monotonic() + 8
    while listener_pids(port):
        if time.monotonic() >= deadline:
            raise RuntimeError(f"本地 {role} 未及时退出，请检查进程")
        time.sleep(0.1)


def http_get(url):
    with HTTP.open(url, timeout=2) as response:
        if response.status != 200:
            raise RuntimeError(f"本地接口未就绪：{url}")
        return response.read()


def ready(url, process=None, timeout=90):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if process is not None and process.poll() is not None:
            raise RuntimeError("服务启动后退出，请检查 .local-dev/logs 下的 fast 日志")
        try:
            return http_get(url)
        except (OSError, urllib.error.URLError, RuntimeError):
            time.sleep(0.15)
    raise RuntimeError(f"本地接口等待 {timeout}s 后仍未就绪：{url}")


def ensure_dependencies():
    if not VOLUME.is_mount() or not (VOLUME / "postgres/data/PG_VERSION").is_file() or not (VOLUME / "runtime/data/config.yaml").is_file():
        raise RuntimeError("Sub2LocalData 未挂载或既有数据库/配置缺失")
    pg = [str(PG_BIN / "pg_isready"), "-h", "127.0.0.1", "-p", "55429"]
    redis = ["/opt/homebrew/bin/redis-cli", "-h", "127.0.0.1", "-p", "56331", "ping"]
    if run(pg).returncode:
        result = run([str(PG_BIN / "pg_ctl"), "-D", str(VOLUME / "postgres/data"), "-l", str(VOLUME / "runtime/postgres.log"),
                      "-o", f"-h 127.0.0.1 -p 55429 -k {VOLUME / 'runtime/pgsocket'}", "start"], timeout=45)
        if result.returncode or run(pg).returncode:
            raise RuntimeError("本地 PostgreSQL 未就绪")
    if run(redis).stdout.strip() != "PONG":
        result = run(["/opt/homebrew/opt/redis/bin/redis-server", "--bind", "127.0.0.1", "--port", "56331", "--daemonize", "yes",
                      "--dir", str(VOLUME / "runtime/redis"), "--pidfile", str(VOLUME / "runtime/redis/redis.pid"),
                      "--logfile", str(VOLUME / "runtime/logs/redis.log")])
        if result.returncode or run(redis).stdout.strip() != "PONG":
            raise RuntimeError("本地 Redis 未就绪")


def ensure_binary(env, source):
    previous = read_state(BUILD_STATE)
    binary_stat = [BINARY.stat().st_size, BINARY.stat().st_mtime_ns] if BINARY.is_file() else []
    if previous.get("source") == source and previous.get("binary") == binary_stat:
        return False
    running = run(["ps", "-axo", "pid,command"]).stdout
    if re.search(r"(?m)^\s*\d+\s+(?:\S*/)?(?:go\s+(?:build|test)|golangci-lint\S*\s+run|\S*vitest\s+run|\S*vite\s+build)\b", running):
        raise RuntimeError("已有开发检查或构建在运行，请其结束后重试")
    commit = run(["git", "rev-parse", "--short=10", "HEAD"]).stdout.strip()
    temporary = BINARY.with_name(BINARY.name + f".{os.getpid()}.tmp")
    print("后端源码有变化或尚无缓存，进行 Go 增量编译...", flush=True)
    started = time.monotonic()
    try:
        subprocess.run(
            ["go", "build", "-p", "2", "-ldflags", f"{BUILD_LINK_FLAGS} -X main.Commit={commit}",
             "-o", str(temporary), "./cmd/server"],
            cwd=PROJECT / "backend", env=env, check=True,
        )
        temporary.chmod(0o700)
        os.replace(temporary, BINARY)
    except subprocess.CalledProcessError as error:
        raise RuntimeError("编译失败，现有本地服务保持运行") from error
    finally:
        temporary.unlink(missing_ok=True)
    print(f"Go 构建完成，耗时 {time.monotonic() - started:.2f}s", flush=True)
    write_state(BUILD_STATE, {"source": source, "commit": commit, "binary": [BINARY.stat().st_size, BINARY.stat().st_mtime_ns]})
    return True


def spawn(role, env):
    if role == "backend":
        command, cwd, url = [str(BINARY)], PROJECT, BACKEND_URL + "/health"
    else:
        env = frontend_environment(env)
        command = ["pnpm", "exec", "vite", "--host", "127.0.0.1", "--port", "3000", "--strictPort"]
        cwd, url = PROJECT / "frontend", FRONTEND_URL + "/"
    with (DEV_DIR / f"logs/{role}-fast.log").open("ab") as log:
        process = subprocess.Popen(command, cwd=cwd, env=env, stdin=subprocess.DEVNULL,
                                   stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
    try:
        ready(url, process)
    except BaseException:
        if process.poll() is None:
            os.killpg(process.pid, signal.SIGTERM)
        raise
    (DEV_DIR / f"{role}-current.pid").write_text(str(process.pid))
    return process.pid


def frontend_environment(env):
    result = env.copy()
    result.update(VITE_DEV_PROXY_TARGET=BACKEND_URL, VITE_DEV_PORT="3000",
                  VITE_DEV_SKIP_TYPECHECKER="true")
    return result


def start(restart=False):
    began = time.monotonic()
    env = load_environment()
    ensure_dependencies()
    for port, role in [(8081, "backend"), (3000, "frontend")]:
        for pid in listener_pids(port):
            require_owned_listener(pid, role)
    source = backend_fingerprint(env)
    config = (VOLUME / "runtime/data/config.yaml").read_bytes()
    runtime = runtime_fingerprint(env, config)
    old = read_state(RUN_STATE)
    rebuilt = ensure_binary(env, source)
    backend_pids = listener_pids(8081)
    if restart or rebuilt or old.get("source") != source or old.get("runtime") != runtime:
        stop_app(8081, "backend")
        backend_pids = []
    if backend_pids:
        ready(BACKEND_URL + "/health")
        print(f"复用后端 PID {backend_pids[0]}")
    else:
        print(f"后端已启动 PID {spawn('backend', env)}")
    frontend_pids = listener_pids(3000)
    if restart or old.get("frontend_env") != runtime:
        stop_app(3000, "frontend")
        frontend_pids = []
    if frontend_pids:
        ready(FRONTEND_URL + "/")
        print(f"复用前端 PID {frontend_pids[0]}")
    else:
        print(f"前端已启动 PID {spawn('frontend', env)}")
    ready(FRONTEND_URL + "/api/v1/settings/public")
    write_state(RUN_STATE, {"source": source, "runtime": runtime, "frontend_env": runtime})
    print(f"就绪 {FRONTEND_URL}/  耗时 {time.monotonic() - began:.2f}s  编译={'是' if rebuilt else '否'}", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["start", "status"])
    parser.add_argument("--restart", action="store_true", help="重启本地前后端，保留数据库与构建缓存")
    args = parser.parse_args()
    try:
        if args.action == "status":
            for name, port in [("前端", 3000), ("后端", 8081), ("PostgreSQL", 55429), ("Redis", 56331)]:
                print(f"{name} {port}: {listener_pids(port)}")
            return 0
        (DEV_DIR / "logs").mkdir(parents=True, exist_ok=True)
        with (DEV_DIR / "fast-start.lock").open("a") as lock:
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError:
                raise RuntimeError("已有本项目启动器运行，请等待其结束") from None
            start(args.restart)
        return 0
    except (RuntimeError, OSError, subprocess.TimeoutExpired) as error:
        print(f"启动失败：{error}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
