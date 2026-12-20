"""Restore gateway routes after Docker reallocates published ports on startup."""

import argparse
import datetime
import fcntl
import json
import os
import re
import subprocess
import tempfile
import time
from pathlib import Path

SITES = Path('/etc/nginx/sites-enabled')
RELEASES = Path('/opt/sub2api-releases')
ROLES = {'sub2api.conf': 'api', 'direct-passionapi.conf': 'direct',
         'status.passionapi.com.conf': 'api'}


def command(*args):
    return subprocess.check_output(args, text=True, stderr=subprocess.STDOUT, timeout=15)


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def container_port(container):
    state = container['State']
    require(state['Running'] and not state.get('OOMKilled')
            and state.get('Health', {}).get('Status') == 'healthy', 'container is not healthy')
    ports = container['NetworkSettings']['Ports'].get('8080/tcp') or []
    require(len(ports) == 1 and ports[0]['HostIp'] == '127.0.0.1',
            'expected one loopback gateway port')
    return int(ports[0]['HostPort'])


def active_ports(release, containers):
    indexed = {item['Name'].lstrip('/'): item for item in containers}
    result = {}
    for role in ('api', 'direct'):
        name = release['gateways'][role]['container']
        require(name in indexed, f'missing active {role} container {name}')
        container = indexed[name]
        require((container['Config'].get('Labels') or {}).get('passion.release.commit')
                == release['commit'], f'{role} container commit differs from deployment result')
        result[role] = container_port(container)
    return result


def rewrite_config(config, role, active_port, historical_ports):
    location = ''
    lines = []
    for line in config.splitlines(keepends=True):
        if re.match(r'\s*location\s', line):
            location = line.strip()
        historical = re.search(r'@sub2api_previous_([a-f0-9]+)_assets', location)
        target = historical_ports.get((role, historical[1])) if historical else active_port
        applicable = historical or location == 'location / {' or (
            location.startswith('location ~* ^/(assets/')
            or location.startswith('location ~ ^/api/v1/(?:model-status'))
        if applicable and target is not None:
            line = re.sub(r'proxy_pass http://127\.0\.0\.1:\d+;',
                          f'proxy_pass http://127.0.0.1:{target};', line)
        lines.append(line)
    return ''.join(lines)


def atomic_write(path, content):
    target = path.resolve()
    stat = target.stat()
    temporary = None
    try:
        with tempfile.NamedTemporaryFile(dir=target.parent, prefix='.passion-ports-',
                                         delete=False) as stream:
            temporary = Path(stream.name)
            os.fchmod(stream.fileno(), stat.st_mode & 0o7777)
            if (stat.st_uid, stat.st_gid) != (os.geteuid(), os.getegid()):
                os.fchown(stream.fileno(), stat.st_uid, stat.st_gid)
            stream.write(content.encode())
            stream.flush()
            os.fsync(stream.fileno())
        temporary.replace(target)
    finally:
        if temporary is not None:
            temporary.unlink(missing_ok=True)


def reconcile(check=False):
    require(not (RELEASES / '.rolling-pending.json').exists(),
            'unfinished rolling deployment requires operator review')
    results = list(RELEASES.glob('*/deployment-result.json'))
    require(results, 'missing successful deployment result')
    result_path = max(results, key=lambda path: path.stat().st_mtime_ns)
    release = json.loads(result_path.read_text())
    names = command('docker', 'ps', '-aq').splitlines()
    require(names, 'Docker has no containers')
    containers = json.loads(command('docker', 'inspect', *names))
    ports = active_ports(release, containers)
    for role, port in ports.items():
        body = json.loads(command('curl', '--noproxy', '*', '-fsS', '--max-time', '5',
                                  f'http://127.0.0.1:{port}/health'))
        require(body.get('status') == 'ok', f'{role} health response is invalid')
    historical = {}
    for container in containers:
        match = re.fullmatch(r'/sub2api-(api|direct)-[0-9.]+-([a-f0-9]{9})-[a-f0-9]+',
                             container['Name'])
        if match and container['State']['Running']:
            try:
                historical[(match[1], match[2])] = container_port(container)
            except RuntimeError:
                continue
    changes = []
    for filename, role in ROLES.items():
        path = SITES / filename
        before = path.read_text()
        after = rewrite_config(before, role, ports[role], historical)
        if before != after:
            changes.append((path, before, after))
    if check or not changes:
        print(json.dumps({'commit': release['commit'], 'ports': ports,
                          'changed_configs': [path.name for path, _, _ in changes]}), flush=True)
        return
    backup = Path('/opt/backups') / ('passion-startup-ports-'
             + datetime.datetime.now(datetime.timezone.utc).strftime('%Y%m%dT%H%M%S%fZ'))
    backup.mkdir(mode=0o700, parents=True)
    try:
        for path, before, after in changes:
            saved = backup / path.name
            saved.write_text(before)
            saved.chmod(0o600)
            atomic_write(path, after)
        command('nginx', '-t')
    except BaseException:
        for path, before, _ in changes:
            atomic_write(path, before)
        raise
    print(json.dumps({'commit': release['commit'], 'ports': ports,
                      'backup': str(backup), 'changed_configs': [p.name for p, _, _ in changes]}),
          flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true', help='report changes without writing files')
    parser.add_argument('--wait', type=int, default=0, help='seconds to wait for Docker and app health')
    args = parser.parse_args()
    deadline = time.monotonic() + args.wait
    while True:
        try:
            with open('/var/lock/sub2api-deployment.lock', 'a') as lock:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
                reconcile(args.check)
            return
        except (OSError, RuntimeError, ValueError, KeyError, subprocess.SubprocessError) as error:
            if time.monotonic() >= deadline:
                raise
            print(f'Waiting for gateway startup: {error}', flush=True)
            time.sleep(2)


if __name__ == '__main__':
    main()
