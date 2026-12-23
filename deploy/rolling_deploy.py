"""Roll out an already loaded Sub2API image on the Passion gateways."""

import argparse
import copy
import fcntl
import hashlib
import http.client
import json
import os
import re
import secrets
import signal
import socket
import subprocess
import sys
import tempfile
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import dataclass
from pathlib import Path

SITES = Path('/etc/nginx/sites-enabled')
ROLES = (
    ('direct', 'direct-passionapi.conf', 'direct.passionapi.com'),
    ('api', 'sub2api.conf', 'api.passionapi.com'),
)
STATUS_HOST = 'status.passionapi.com'
PUBLIC_SETTINGS = '/api/v1/settings/public'
PROXY = r'(?m)^([ \t]*proxy_pass http://127\.0\.0\.1:)([0-9]+)(;[ \t]*\r?$)'
ROOT = r'(?ms)^([ \t]+)location / \{\r?\n(.*?)^\1\}'
ASSET_LOCATION = r'(?ms)^(?P<indent>[ \t]+)location ~\* \^/\(assets/[^\n]+\{\r?\n(?P<body>.*?)^(?P=indent)\}'
FALLBACK = (r'(?m)^[ \t]*error_page[ \t]+(?P<codes>404(?:[ \t]+(?:502|503|504))*)'
            r'[ \t]+=[ \t]+(?P<target>@[\w-]+);[ \t]*\r?$')
SCRIPT = rb'<script\b[^>]*\bsrc=["\x27](/assets/[^"\x27]+\.js)["\x27]'
PORT = '8080/tcp'
RELEASES = Path('/opt/sub2api-releases')
PENDING = RELEASES / '.rolling-pending.json'


class DeployError(RuntimeError):
    pass


def require(condition, message):
    if not condition:
        raise DeployError(message)


def only(matches, description):
    matches = list(matches)
    require(len(matches) == 1, f'expected one {description}, found {len(matches)}')
    return matches[0]


@dataclass(frozen=True)
class GatewayRoute:
    config: str
    port: int
    asset_body: str
    fallback: str
    marker: str
    fallback_codes: str

    @classmethod
    def parse(cls, config):
        asset = only(re.finditer(ASSET_LOCATION, config), 'gateway asset location')
        body = asset['body']
        proxy = only(re.finditer(PROXY, body), 'asset proxy')
        port = int(proxy[2])
        roots = [match for match in re.finditer(ROOT, config)
                 if any(item[2] == proxy[2] for item in re.finditer(PROXY, match[2]))]
        only(roots, 'active gateway root location')
        rule = only(re.finditer(FALLBACK, body), 'asset fallback')
        fallback = rule['target']
        marker = only(re.finditer(rf'(?m)^[ \t]*location {re.escape(fallback)} \{{[ \t]*$', config),
                      'existing asset fallback location')[0]
        return cls(config, port, body, fallback, marker, rule['codes'])

    def switch(self, new_port, old_rev, release_key=None):
        suffix = f'_{release_key}' if release_key else ''
        fallback = f'@sub2api_previous_{old_rev}{suffix}_assets'
        require(fallback not in self.config, f'asset fallback already exists: {fallback}')
        asset = re.sub(FALLBACK, lambda match: match[0].replace(match['target'], fallback), self.asset_body)
        config = self.config.replace(self.asset_body, replace_port(asset, self.port, new_port), 1)
        config = re.sub(ROOT, lambda match: replace_port(match[0], self.port, new_port), config)
        indent = self.marker[:len(self.marker) - len(self.marker.lstrip())]
        block = (
            f'location {fallback} {{\n'
            f'    proxy_pass http://127.0.0.1:{self.port};\n'
            '    proxy_http_version 1.1;\n'
            '    proxy_set_header Host $host;\n'
            '    proxy_intercept_errors on;\n'
            '    recursive_error_pages on;\n'
            f'    error_page {self.fallback_codes} = {self.fallback};\n'
            '    add_header Cache-Control "public, max-age=2592000, immutable";\n'
            '}\n\n'
        )
        return config.replace(self.marker, ''.join(indent + line if line.strip() else line
                                                   for line in block.splitlines(keepends=True)) + self.marker, 1)


def replace_port(config, before, after):
    return re.sub(PROXY, lambda match: (f'{match[1]}{after}{match[3]}'
                                       if int(match[2]) == before else match[0]), config)


def run(*args):
    return subprocess.check_output(args, stderr=subprocess.STDOUT, timeout=60)


def inspect(name):
    return json.loads(run('docker', 'container', 'inspect', name))[0]


def docker_api(method, path, data=None):
    class DockerConnection(http.client.HTTPConnection):
        def connect(self):
            self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
            self.sock.settimeout(60)
            self.sock.connect('/var/run/docker.sock')

    connection = DockerConnection('localhost')
    try:
        connection.request(method, path, json.dumps(data) if data is not None else None,
                           {'Content-Type': 'application/json'})
        response = connection.getresponse()
        body = response.read()
        require(response.status in (200, 201, 204),
                f'Docker {method} {path}: HTTP {response.status}')
        return json.loads(body) if body else None
    finally:
        connection.close()


def get(host, path, *, origin=False):
    args = ['curl', '--noproxy', '*', '-fsS', '--max-time', '8']
    if origin:
        args += ['--resolve', f'{host}:443:127.0.0.1']
    scheme = 'http' if host.startswith('127.0.0.1:') else 'https'
    return run(*args, f'{scheme}://{host}{path}')


def check_health(host, *, origin=False):
    require(json.loads(get(host, '/health', origin=origin)).get('status') == 'ok',
            f'{host}: unhealthy HTTP response')


def check_version(host, version, *, origin=False):
    result = json.loads(get(host, PUBLIC_SETTINGS, origin=origin))
    require(result['data']['version'] == version, f'{host}: expected version {version}')


def asset_path(host, *, origin=False):
    match = re.search(SCRIPT, get(host, '/', origin=origin))
    require(match is not None, f'{host}: missing frontend entry asset')
    return match[1].decode()


def asset_digest(host, path, *, origin=False):
    body = get(host, path, origin=origin)
    require(body and not body.lstrip().lower().startswith((b'<!doctype html', b'<html')),
            f'{host}: invalid asset {path}')
    return hashlib.sha256(body).hexdigest()


def wait_for(description, check, seconds):
    deadline = time.monotonic() + seconds
    while True:
        try:
            return check()
        except (DeployError, subprocess.SubprocessError, ValueError, KeyError) as error:
            if time.monotonic() >= deadline:
                raise DeployError(f'{description}: {error}') from error
            time.sleep(1)


def published_port(container):
    binding = only(container['NetworkSettings']['Ports'].get(PORT) or [], 'Docker port binding')
    require(binding['HostIp'] == '127.0.0.1', 'expected a loopback-only Docker port')
    return int(binding['HostPort'])


def docker_healthy(container):
    state = container['State']
    return state['Running'] and not state['OOMKilled'] and state.get('Health', {}).get('Status') == 'healthy'


def clone_config(old, image_id, commit, *, allow_dynamic_network_addresses=False):
    body = copy.deepcopy(old['Config'])
    body.update(Hostname='', Image=image_id)
    body['Labels'] = {**(body.get('Labels') or {}), 'passion.release.commit': commit}
    body['HostConfig'] = copy.deepcopy(old['HostConfig'])
    require(set(body['HostConfig']['PortBindings']) == {PORT}, 'unexpected additional port bindings')
    body['HostConfig']['PortBindings'] = {PORT: [{'HostIp': '127.0.0.1', 'HostPort': ''}]}
    networks = old['NetworkSettings']['Networks']
    require(networks, 'missing Docker networks')
    for net in networks.values():
        ipam = net.get('IPAMConfig') or {}
        require(not net.get('Links') and not net.get('DriverOpts') and not net.get('Aliases')
                and not any(value for key, value in ipam.items()
                            if key not in ('IPv4Address', 'IPv6Address')),
                'unsupported custom Docker network configuration')
        require(allow_dynamic_network_addresses or not any(ipam.values()),
                'unsupported custom Docker network configuration; '
                'use --allow-dynamic-network-addresses to allocate fresh candidate addresses')
    # The old and new containers coexist. Do not advertise the old instance aliases.
    body['NetworkingConfig'] = {'EndpointsConfig': {
        key: {'GwPriority': net['GwPriority']} if net.get('GwPriority') else {}
        for key, net in networks.items()
    }}
    return body


@dataclass
class Gateway:
    role: str
    path: Path
    host: str
    route: GatewayRoute
    old: dict
    old_asset: str
    old_digest: str
    candidate: str
    port: int = 0
    new_asset: str = ''
    new_digest: str = ''
    elapsed: float = 0

    def start(self, body, commit, version, created):
        start = time.monotonic()
        container = docker_api('POST', f'/containers/create?name={self.candidate}', body)
        created.append(container['Id'])
        details = inspect(container['Id'])
        for key in ('Env', 'Entrypoint', 'Cmd', 'User'):
            require(details['Config'][key] == self.old['Config'][key],
                    f'{self.role}: candidate {key} differs from active container')
        require(details['Mounts'] == self.old['Mounts'], f'{self.role}: candidate mounts differ')
        docker_api('POST', f"/containers/{container['Id']}/start")
        details = wait_for(f'{self.role} candidate health', self.ready, 120)
        self.port = published_port(details)
        require(commit.encode() in run('docker', 'exec', self.candidate, '/app/sub2api', '-version'),
                f'{self.role}: unexpected candidate commit')
        require(details['NetworkSettings']['Networks'].keys() ==
                self.old['NetworkSettings']['Networks'].keys(), f'{self.role}: candidate networks differ')
        local = f'127.0.0.1:{self.port}'
        check_version(local, version)
        self.new_asset = asset_path(local)
        self.new_digest = asset_digest(local, self.new_asset)
        self.elapsed = time.monotonic() - start
        print(f'{self.role} candidate ready on {self.port} in {self.elapsed:.2f}s', flush=True)

    def ready(self):
        details = inspect(self.candidate)
        require(docker_healthy(details), f'{self.role}: Docker health check pending')
        check_health(f'127.0.0.1:{published_port(details)}')
        return details

    def verify_origin(self, version):
        check_health(self.host, origin=True)
        check_version(self.host, version, origin=True)
        require(asset_path(self.host, origin=True) == self.new_asset,
                f'{self.host}: new frontend entry asset has not propagated')
        for path, digest in ((self.new_asset, self.new_digest), (self.old_asset, self.old_digest)):
            require(asset_digest(self.host, path, origin=True) == digest,
                    f'{self.host}: asset content differs for {path}')


def atomic_write(path, content):
    target = path.resolve()
    stat = target.stat() if target.exists() else None
    with tempfile.NamedTemporaryFile(dir=target.parent, prefix='.sub2api-', delete=False) as temp:
        temporary = Path(temp.name)
        try:
            if stat and (stat.st_uid, stat.st_gid) != (os.geteuid(), os.getegid()):
                os.fchown(temp.fileno(), stat.st_uid, stat.st_gid)
            if stat:
                os.fchmod(temp.fileno(), stat.st_mode & 0o7777)
            temp.write(content.encode())
            temp.flush()
            os.fsync(temp.fileno())
            temporary.replace(target)
        finally:
            temporary.unlink(missing_ok=True)


def nginx_workers():
    master = int(run('systemctl', 'show', '-p', 'MainPID', '--value', 'nginx'))
    require(master > 0, 'Nginx master process is missing')
    children = Path(f'/proc/{master}/task/{master}/children').read_text().split()
    workers = set()
    for child in children:
        try:
            title = Path(f'/proc/{child}/cmdline').read_bytes().split(b'\x00')[0].strip()
        except FileNotFoundError:
            continue
        if title == b'nginx: worker process':
            workers.add(child)
    return workers


def reload_nginx():
    try:
        run('nginx', '-t')
        before = nginx_workers()
        run('systemctl', 'reload', 'nginx')

        def reloaded():
            require(nginx_workers() - before, 'no new Nginx workers')

        wait_for('Nginx reload', reloaded, 15)
    except subprocess.CalledProcessError as error:
        raise DeployError(f'Nginx test/reload failed: {error.output.decode(errors="replace").strip()}') from error


class RouteChanges:
    def __init__(self):
        self.changed = []
        self.rolled_back = False

    def __enter__(self):
        return self

    def apply(self, path, expected, updated):
        require(path.read_text() == expected, f'{path}: changed during deployment')
        self.changed.append((path, expected, updated))
        atomic_write(path, updated)
        reload_nginx()

    def __exit__(self, error_type, error, traceback):
        if error_type is None or not self.changed:
            return
        restore_routes(self.changed)
        self.rolled_back = True


def restore_routes(changes):
    failures = []
    for path, before, after in reversed(changes):
        try:
            current = path.read_text()
            if current != before:
                require(current == after, f'{path}: modified externally during deployment')
                atomic_write(path, before)
        except (OSError, DeployError) as failure:
            failures.append(str(failure))
    try:
        reload_nginx()
    except (DeployError, OSError, subprocess.SubprocessError) as failure:
        failures.append(str(failure))
    if failures:
        raise DeployError(f'route rollback incomplete: {" | ".join(failures)}')
    print('ROUTES_ROLLED_BACK', flush=True)


def recover_pending():
    if not PENDING.exists():
        return
    pending = json.loads(PENDING.read_text())
    result = RELEASES / pending['release'] / 'deployment-result.json'
    if not result.exists() or json.loads(result.read_text()).get('attempt') != pending['attempt']:
        restore_routes([(SITES / filename, before, after)
                        for filename, before, after in pending['routes']])
    PENDING.unlink()


def active_container(names, port, role):
    candidates = []
    for name in names:
        candidate = inspect(name)
        bindings = candidate['NetworkSettings']['Ports'].get(PORT) or []
        if any(binding['HostIp'] == '127.0.0.1' and int(binding['HostPort']) == port
               for binding in bindings):
            candidates.append(candidate)
    return only(candidates, f'active {role} container on Nginx port {port}')


RELEASE_LABEL = 'passion.release.commit'
RELEASE_CONTAINER_PREFIXES = ('sub2api-api-', 'sub2api-direct-')


def container_name(container):
    return str(container.get('Name', '')).lstrip('/')


def container_identities(container):
    identities = set()
    for key in ('Id', 'ID'):
        value = container.get(key)
        if value:
            identities.add(str(value))
    name = container_name(container)
    if name:
        identities.add(name)
    return identities


def cleanup_old_containers(gateways, current_commit):
    """Remove old Passion gateway containers after a verified route cutover."""
    keep = {gateway.candidate for gateway in gateways}
    for gateway in gateways:
        keep.update(container_identities(gateway.old))

    try:
        names = run('docker', 'ps', '-a', '--filter', f'label={RELEASE_LABEL}',
                    '--format', '{{.Names}}').decode().splitlines()
    except (OSError, subprocess.SubprocessError, UnicodeDecodeError) as error:
        print(f'WARNING: old container cleanup could not list containers: {error}',
              file=sys.stderr, flush=True)
        return False

    failures = []
    removed = 0
    for name in filter(None, (item.strip() for item in names)):
        normalized = name.lstrip('/')
        if normalized in keep or not normalized.startswith(RELEASE_CONTAINER_PREFIXES):
            continue
        try:
            details = inspect(name)
            labels = (details.get('Config') or {}).get('Labels') or {}
            if not labels.get(RELEASE_LABEL):
                continue
            identity = details.get('Id') or normalized
            if identity in keep or normalized in keep:
                continue
            state = details.get('State') or {}
            if state.get('Running'):
                run('docker', 'stop', identity)
            run('docker', 'rm', identity)
            removed += 1
            print(f'Cleaned old {normalized} (release {labels[RELEASE_LABEL]})', flush=True)
        except (OSError, subprocess.SubprocessError, ValueError, KeyError) as error:
            failures.append(f'{normalized}: {error}')

    if failures:
        print(f'WARNING: old container cleanup incomplete for {current_commit[:9]}: '
              + ' | '.join(failures), file=sys.stderr, flush=True)
        return False
    print(f'Old container cleanup complete: removed {removed}, kept {len(keep)}', flush=True)
    return True


def preflight(args, attempt):
    names = run('docker', 'ps', '--format', '{{.Names}}').decode().splitlines()
    gateways = []
    for role, filename, host in ROLES:
        path = SITES / filename
        route = GatewayRoute.parse(path.read_text())
        old = active_container(names, route.port, role)
        require(docker_healthy(old), f'{role}: active container is unhealthy')
        require(args.old_rev.encode() in run('docker', 'exec', old['Id'], '/app/sub2api', '-version'),
                f'{role}: active commit does not match --old-rev')
        local = f'127.0.0.1:{route.port}'
        check_health(local)
        check_version(local, args.old_version)
        old_asset = asset_path(local)
        candidate = f'sub2api-{role}-{args.version}-{args.commit[:9]}'
        gateways.append(Gateway(role, path, host, route, old, old_asset,
                                asset_digest(local, old_asset), candidate + '-' + attempt))
        clone_config(old, args.image, args.commit,
                     allow_dynamic_network_addresses=getattr(args, 'allow_dynamic_network_addresses', False))
        route.switch(1, args.old_rev, attempt)
    status_path = SITES / f'{STATUS_HOST}.conf'
    status_before = status_path.read_text()
    api_port = gateways[-1].route.port
    require(int(only(re.finditer(PROXY, status_before), 'status site application proxy')[2]) == api_port,
            'status site does not point to active API gateway')
    run('nginx', '-t')
    return gateways, status_path, status_before


def start_candidates(gateways, image_id, args, created):
    with ThreadPoolExecutor(max_workers=len(gateways)) as pool:
        pending = [pool.submit(gateway.start, clone_config(
            gateway.old, image_id, args.commit,
            allow_dynamic_network_addresses=getattr(args, 'allow_dynamic_network_addresses', False)),
                               args.commit, args.version, created) for gateway in gateways]
        for future in pending:
            future.result()


def release(args):
    started = time.monotonic()
    attempt = secrets.token_hex(3)
    gateways, status_path, status_before = preflight(args, attempt)
    print('Active ports: ' + ', '.join(f'{g.role}={g.route.port}' for g in gateways), flush=True)
    if args.check:
        return
    image_id = run('docker', 'image', 'inspect', '--format', '{{.Id}}', args.image).decode().strip()
    require(args.commit.encode() in run('docker', 'run', '--rm', '--network', 'none',
                                       '--entrypoint', '/app/sub2api', image_id, '-version'),
            'loaded image does not match requested commit')
    backup = Path('/opt/backups') / f'sub2api-release-{args.commit[:9]}-{attempt}'
    backup.mkdir(mode=0o700, parents=True)
    root = RELEASES / f'{args.version}-{args.commit[:9]}'
    root.mkdir(parents=True, exist_ok=True)
    for gateway in gateways:
        (backup / gateway.path.name).write_text(gateway.route.config)
        (backup / f'{gateway.role}-container.json').write_text(json.dumps(gateway.old))
    (backup / status_path.name).write_text(status_before)
    print(f'Rollback files: {backup}', flush=True)

    candidate_start = time.monotonic()
    created = []
    changes = RouteChanges()
    try:
        start_candidates(gateways, image_id, args, created)
        switch_start = time.monotonic()
        api = gateways[-1]
        routes = [(g.path, g.route.config, g.route.switch(g.port, args.old_rev, attempt)) for g in gateways]
        routes.append((status_path, status_before, replace_port(status_before, api.route.port, api.port)))
        journal = {'release': root.name, 'attempt': attempt,
                   'routes': [(path.name, before, after) for path, before, after in routes]}
        atomic_write(PENDING, json.dumps(journal))
        with changes:
            for gateway, route in zip(gateways, routes):
                changes.apply(*route)
                wait_for(gateway.host, lambda: gateway.verify_origin(args.version), 20)
                print(f'{gateway.role} switched and verified', flush=True)
            changes.apply(*routes[-1])
            wait_for(STATUS_HOST, lambda: check_version(STATUS_HOST, args.version, origin=True), 20)
            for gateway in gateways:
                gateway.ready()
                check_health(gateway.host)
            check_version(STATUS_HOST, args.version)
            timing = {
                'preflight_seconds': round(candidate_start - started, 3),
                'candidates_seconds': round(switch_start - candidate_start, 3),
                'cutover_seconds': round(time.monotonic() - switch_start, 3),
                'total_seconds': round(time.monotonic() - started, 3),
                'candidate_seconds_by_role': {g.role: round(g.elapsed, 3) for g in gateways},
            }
            result = {'attempt': attempt, 'commit': args.commit, 'image': args.image, 'image_id': image_id,
                      'backup': str(backup), 'timing': timing,
                      'gateways': {g.role: {'container': g.candidate, 'port': g.port}
                                   for g in gateways}}
            atomic_write(root / 'deployment-result.json', json.dumps(result, indent=2) + '\n')
        PENDING.unlink()
        try:
            cleanup_old_containers(gateways, args.commit)
        except Exception as error:
            # Route and public health checks already passed. Never roll back a
            # verified release solely because stale-container cleanup failed.
            print(f'WARNING: old container cleanup failed: {error}',
                  file=sys.stderr, flush=True)
    except BaseException:
        if changes.rolled_back or not changes.changed:
            PENDING.unlink(missing_ok=True)
        if not changes.changed:
            for container_id in created:
                try:
                    run('docker', 'rm', '--force', container_id)
                except (OSError, subprocess.SubprocessError):
                    print(f'Could not remove candidate {container_id}', file=sys.stderr)
        else:
            print('Candidates retained for any requests still draining', file=sys.stderr)
        raise
    print(f'DEPLOYMENT_VERIFIED {args.commit} {json.dumps(timing)}', flush=True)


def main():
    parser = argparse.ArgumentParser(description='Roll out Sub2API gateways one route at a time')
    parser.add_argument('commit')
    parser.add_argument('--version', required=True)
    parser.add_argument('--image', required=True)
    parser.add_argument('--old-rev', required=True)
    parser.add_argument('--old-version', default='0.2.25')
    parser.add_argument('--check', action='store_true', help='validate active routes and containers only')
    parser.add_argument('--allow-dynamic-network-addresses', action='store_true',
                        help='allocate fresh candidate IP addresses in the existing Docker networks')
    args = parser.parse_args()
    for value, pattern in ((args.commit, r'[0-9a-f]{40}'), (args.old_rev, r'[0-9a-f]{9}'),
                           (args.version, r'[0-9]+\.[0-9]+\.[0-9]+'),
                           (args.old_version, r'[0-9]+\.[0-9]+\.[0-9]+')):
        if not re.fullmatch(pattern, value):
            parser.error(f'invalid version or commit: {value}')
    if args.commit.startswith(args.old_rev):
        parser.error('target commit is already active')

    def stop(signum, _frame):
        raise DeployError(f'interrupted by signal {signum}')

    os.umask(0o077)
    signal.signal(signal.SIGTERM, stop)
    try:
        with open('/var/lock/sub2api-deployment.lock', 'a') as lock:
            try:
                fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except BlockingIOError as error:
                raise DeployError('another deployment is running') from error
            if args.check:
                require(not PENDING.exists(), f'pending release recovery: {PENDING}')
            else:
                recover_pending()
            release(args)
    except (DeployError, OSError, subprocess.SubprocessError, ValueError, KeyError, KeyboardInterrupt) as error:
        print(f'Deployment failed: {error}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
