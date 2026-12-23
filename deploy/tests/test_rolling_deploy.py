import json
import io
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rolling_deploy as deploy

GATEWAY = """
    location ~* ^/(assets/.*|logo\\.png|favicon\\.ico)$ {
        proxy_pass http://127.0.0.1:18484;
        error_page 404 = @previous_assets;
    }
    location / {
        proxy_pass http://127.0.0.1:18484;
        proxy_read_timeout 1800s;
    }
    location @previous_assets {
        proxy_pass http://127.0.0.1:18482;
    }
"""


class RollingDeployTest(unittest.TestCase):
    def test_poolfix_fallback_keeps_all_statuses_on_both_hops(self):
        config = GATEWAY.replace('404 =', '404 502 503 504 =')
        switched = deploy.GatewayRoute.parse(config).switch(32950, '02e1826f9')
        self.assertIn('404 502 503 504 = @sub2api_previous_02e1826f9_assets;', switched)
        self.assertIn('404 502 503 504 = @previous_assets;', switched)
        self.assertTrue(switched.endswith(config[config.index('    location @previous_assets'):]))

    def test_discovers_poolfix_container_by_exact_nginx_port(self):
        names = ['sub2api-poolfix-main-current', 'sub2api-poolfix-direct-current',
                 'sub2api-poolfix-17', 'unrelated']
        ports = dict(zip(names, (32901, 32902, 32900, 32888)))
        def container(name):
            return {'Id': name, 'NetworkSettings': {'Ports': {deploy.PORT: [
                {'HostIp': '127.0.0.1', 'HostPort': str(ports[name])},
            ]}}}
        with patch.object(deploy, 'inspect', side_effect=container):
            for role, name in zip(('api', 'direct', 'api', 'direct'), names):
                self.assertEqual(deploy.active_container(names, ports[name], role)['Id'], name)
            with self.assertRaisesRegex(deploy.DeployError, 'found 0'):
                deploy.active_container(names, 32899, 'api')

    def test_clones_networks_with_empty_compose_ipam_placeholders(self):
        old = {
            'Config': {},
            'HostConfig': {'PortBindings': {deploy.PORT: [{'HostPort': '32901'}]}},
            'NetworkSettings': {'Networks': {
                'deploy_sub2api-network': {'IPAMConfig': None, 'Links': None,
                                           'Aliases': None, 'DriverOpts': None},
                'migration-ingress': {'IPAMConfig': {'IPv4Address': '', 'IPv6Address': ''},
                                      'Links': None, 'Aliases': [], 'DriverOpts': {}},
            }},
        }
        candidate = deploy.clone_config(old, 'sha256:image', 'a' * 40)
        self.assertEqual(candidate['NetworkingConfig'], {'EndpointsConfig': {
            'deploy_sub2api-network': {}, 'migration-ingress': {},
        }})

    def test_rejects_explicit_custom_network_address(self):
        old = {
            'Config': {},
            'HostConfig': {'PortBindings': {deploy.PORT: [{'HostPort': '32901'}]}},
            'NetworkSettings': {'Networks': {'migration-ingress': {
                'IPAMConfig': {'IPv4Address': '172.30.250.6'}, 'Links': None,
                'Aliases': [], 'DriverOpts': {},
            }}},
        }
        with self.assertRaisesRegex(deploy.DeployError, 'custom Docker network configuration'):
            deploy.clone_config(old, 'sha256:image', 'a' * 40)

    def test_allocates_fresh_network_addresses_only_when_explicitly_enabled(self):
        old = {
            'Config': {},
            'HostConfig': {'PortBindings': {deploy.PORT: [{'HostPort': '32901'}]},
                           'NetworkMode': 'deploy_sub2api-network'},
            'NetworkSettings': {'Networks': {
                'deploy_sub2api-network': {'IPAMConfig': {'IPv4Address': '172.19.0.18'}},
                'migration-ingress': {'IPAMConfig': {'IPv4Address': '172.30.250.18',
                                                    'IPv6Address': 'fd00::18'}, 'GwPriority': 10},
            }},
        }
        candidate = deploy.clone_config(old, 'sha256:image', 'a' * 40,
                                        allow_dynamic_network_addresses=True)
        self.assertEqual(candidate['NetworkingConfig'], {'EndpointsConfig': {
            'deploy_sub2api-network': {}, 'migration-ingress': {'GwPriority': 10},
        }})
        self.assertEqual(candidate['HostConfig']['NetworkMode'], 'deploy_sub2api-network')
        self.assertEqual(old['NetworkSettings']['Networks']['deploy_sub2api-network']['IPAMConfig'],
                         {'IPv4Address': '172.19.0.18'})

    def test_dynamic_addresses_keep_rejecting_custom_network_options(self):
        for options in ({'Aliases': ['api']}, {'Links': ['database']},
                        {'DriverOpts': {'custom': 'value'}},
                        {'IPAMConfig': {'LinkLocalIPs': ['169.254.1.2']}}):
            with self.subTest(options=options):
                old = {'Config': {}, 'HostConfig': {'PortBindings': {deploy.PORT: []}},
                       'NetworkSettings': {'Networks': {'migration-ingress': options}}}
                with self.assertRaisesRegex(deploy.DeployError, 'custom Docker network configuration'):
                    deploy.clone_config(old, 'sha256:image', 'a' * 40,
                                        allow_dynamic_network_addresses=True)

    def test_successive_releases_keep_static_fallback(self):
        first = deploy.GatewayRoute.parse(GATEWAY)
        self.assertEqual(first.port, 18484)
        first_config = first.switch(32772, '5e5b6ce95')
        second = deploy.GatewayRoute.parse(first_config)
        self.assertEqual(second.port, 32772)
        second_config = second.switch(32942, '15a21bb29')
        self.assertEqual(deploy.GatewayRoute.parse(second_config).port, 32942)
        self.assertIn('error_page 404 = @sub2api_previous_5e5b6ce95_assets;', second_config)
        self.assertIn('error_page 404 = @previous_assets;', second_config)
        self.assertEqual(second_config.count('proxy_pass http://127.0.0.1:18482;'), 1)
        self.assertIn('proxy_read_timeout 1800s;', second_config)

    def test_repeated_release_from_same_revision_uses_unique_asset_fallback(self):
        first = deploy.GatewayRoute.parse(GATEWAY)
        first_config = first.switch(32772, 'f77a13cd3', 'a1b2c3')
        second = deploy.GatewayRoute.parse(first_config)
        second_config = second.switch(32942, 'f77a13cd3', 'd4e5f6')
        self.assertIn('error_page 404 = @sub2api_previous_f77a13cd3_d4e5f6_assets;', second_config)
        self.assertIn('location @sub2api_previous_f77a13cd3_a1b2c3_assets {', second_config)
        self.assertIn('location @sub2api_previous_f77a13cd3_d4e5f6_assets {', second_config)

    def test_keeps_shared_port_static_fallback_on_previous_gateway(self):
        config = GATEWAY.replace(':18482', ':18484')
        route = deploy.GatewayRoute.parse(config)
        switched = route.switch(32772, '307ae1ea5')
        self.assertEqual(deploy.GatewayRoute.parse(switched).port, 32772)
        self.assertEqual(switched.count('proxy_pass http://127.0.0.1:32772;'), 2)
        self.assertEqual(switched.count('proxy_pass http://127.0.0.1:18484;'), 2)
        self.assertIn('location @previous_assets {\n'
                      '        proxy_pass http://127.0.0.1:18484;', switched)

    def test_rejects_mismatched_asset_port(self):
        with self.assertRaises(deploy.DeployError):
            deploy.GatewayRoute.parse(GATEWAY.replace(':18484', ':18483', 1))

    def test_discovers_active_container_after_retry(self):
        prefix = 'sub2api-api-0.2.26-5e5b6ce95'
        names = [prefix, prefix + '-d34d55', 'unrelated']
        def container(name):
            port = {'sub2api-api-0.2.26-5e5b6ce95': 18484,
                    'sub2api-api-0.2.26-5e5b6ce95-d34d55': 32772,
                    'unrelated': 32800}[name]
            return {'Id': name, 'NetworkSettings': {'Ports': {deploy.PORT: [
                {'HostIp': '127.0.0.1', 'HostPort': str(port)},
            ]}}}

        with patch.object(deploy, 'inspect', side_effect=container) as inspect:
            active = deploy.active_container(names, 32772, 'api')
        self.assertEqual(active['Id'], names[1])
        self.assertEqual(inspect.call_count, len(names))

    def test_rolls_back_all_routes_on_failure_and_preserves_symlink(self):
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory) / 'actual.conf'
            target.write_text('old gateway')
            target.chmod(0o640)
            link = Path(directory) / 'enabled.conf'
            link.symlink_to(target)
            status = Path(directory) / 'status.conf'
            status.write_text('old status')
            with patch.object(deploy, 'reload_nginx') as reload:
                with self.assertRaisesRegex(deploy.DeployError, 'health failure'):
                    with deploy.RouteChanges() as changes:
                        changes.apply(link, 'old gateway', 'new gateway')
                        changes.apply(status, 'old status', 'new status')
                        raise deploy.DeployError('health failure')
                self.assertEqual(reload.call_count, 3)
            self.assertEqual(target.read_text(), 'old gateway')
            self.assertEqual(status.read_text(), 'old status')
            self.assertTrue(link.is_symlink())
            self.assertEqual(target.stat().st_mode & 0o777, 0o640)


    def test_resumes_rollback_when_previous_process_exited_mid_cutover(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            pending = root / '.rolling-pending.json'
            gateway = root / 'gateway.conf'
            status = root / 'status.conf'
            gateway.write_text('new gateway')
            status.write_text('old status')
            journal = {
                'attempt': 'ab1234', 'release': '0.2.26-sample',
                'routes': [
                    [gateway.name, 'old gateway', 'new gateway'],
                    [status.name, 'old status', 'new status'],
                ],
            }
            pending.write_text(json.dumps(journal))
            with patch.multiple(deploy, PENDING=pending, RELEASES=root, SITES=root):
                with patch.object(deploy, 'reload_nginx') as reload:
                    deploy.recover_pending()
                    reload.assert_called_once()
            self.assertEqual(gateway.read_text(), 'old gateway')
            self.assertEqual(status.read_text(), 'old status')
            self.assertFalse(pending.exists())

    def test_reload_waits_for_new_worker_generation(self):
        with patch.object(deploy, 'run') as run:
            with patch.object(deploy, 'nginx_workers', side_effect=[{'111'}, {'111'}, {'222'}]):
                with patch.object(deploy.time, 'sleep') as sleep:
                    deploy.reload_nginx()
        sleep.assert_called_once_with(1)
        self.assertEqual(run.call_count, 2)

    def test_mismatched_mounts_stop_candidate_before_start(self):
        gateway = deploy.Gateway('api', Path('sub2api.conf'), 'api.passionapi.com',
                                 deploy.GatewayRoute.parse(GATEWAY),
                                 {'Mounts': [{'Source': '/original'}]}, '', '', 'candidate')
        config = {'Env': [], 'Entrypoint': [], 'Cmd': [], 'User': ''}
        gateway.old['Config'] = config
        details = {'Config': config, 'Mounts': [{'Source': '/unexpected'}]}
        created = []
        with patch.object(deploy, 'inspect', return_value=details):
            with patch.object(deploy, 'docker_api', return_value={'Id': 'new-id'}) as docker:
                with self.assertRaisesRegex(deploy.DeployError, 'candidate mounts differ'):
                    gateway.start({}, 'commit', 'version', created)
        docker.assert_called_once_with('POST', '/containers/create?name=candidate', {})
        self.assertEqual(created, ['new-id'])

    def test_cleanup_keeps_current_and_previous_gateway_containers(self):
        gateways = [
            SimpleNamespace(candidate='sub2api-api-current',
                            old={'Id': 'api-previous-id', 'Name': '/sub2api-api-previous'}),
            SimpleNamespace(candidate='sub2api-direct-current',
                            old={'Id': 'direct-previous-id', 'Name': '/sub2api-direct-previous'}),
        ]
        names = [
            'sub2api-api-current', 'sub2api-api-previous',
            'sub2api-direct-current', 'sub2api-direct-previous',
            'sub2api-api-stale', 'sub2api-direct-stale',
            'sub2api-worker-stale', 'sub2api-direct-unlabeled',
        ]
        details = {
            name: {
                'Id': f'{name}-id', 'Name': f'/{name}',
                'Config': {'Labels': {'passion.release.commit': 'old-commit'}},
                'State': {'Running': name != 'sub2api-direct-stale'},
            }
            for name in names
        }
        details['sub2api-direct-unlabeled']['Config']['Labels'] = {}
        calls = []

        def command(*args):
            calls.append(args)
            if args[:3] == ('docker', 'ps', '-a'):
                return ('\n'.join(names) + '\n').encode()
            return b''

        with patch.object(deploy, 'run', side_effect=command):
            with patch.object(deploy, 'inspect', side_effect=lambda name: details[name]):
                self.assertTrue(deploy.cleanup_old_containers(gateways, 'a' * 40))

        self.assertIn(('docker', 'stop', 'sub2api-api-stale-id'), calls)
        self.assertNotIn(('docker', 'stop', 'sub2api-direct-stale-id'), calls)
        self.assertIn(('docker', 'rm', 'sub2api-api-stale-id'), calls)
        self.assertIn(('docker', 'rm', 'sub2api-direct-stale-id'), calls)
        self.assertFalse(any('sub2api-api-current' in call for call in calls if call[0:2] == ('docker', 'rm')))
        self.assertFalse(any('sub2api-api-previous' in call for call in calls if call[0:2] == ('docker', 'rm')))
        self.assertFalse(any('sub2api-worker-stale' in call for call in calls if call[0:2] == ('docker', 'rm')))
        self.assertFalse(any('sub2api-direct-unlabeled' in call for call in calls if call[0:2] == ('docker', 'rm')))

    def test_cleanup_failure_is_reported_without_raising(self):
        gateway = SimpleNamespace(candidate='sub2api-api-current',
                                  old={'Id': 'api-previous-id', 'Name': '/sub2api-api-previous'})

        def command(*args):
            if args[:3] == ('docker', 'ps', '-a'):
                return b'sub2api-api-stale\n'
            raise deploy.subprocess.CalledProcessError(1, args, output=b'docker failed')

        with patch.object(deploy, 'run', side_effect=command):
            with patch.object(deploy, 'inspect', return_value={
                'Id': 'stale-id', 'Config': {'Labels': {'passion.release.commit': 'old'}},
                'State': {'Running': True},
            }):
                with patch('sys.stderr', new_callable=io.StringIO) as stderr:
                    self.assertFalse(deploy.cleanup_old_containers([gateway], 'b' * 40))
        self.assertIn('WARNING: old container cleanup incomplete', stderr.getvalue())

    def test_check_mode_does_not_cleanup_containers(self):
        args = SimpleNamespace(check=True)
        with patch.object(deploy, 'preflight', return_value=([], Path('status.conf'), '')):
            with patch.object(deploy, 'cleanup_old_containers') as cleanup:
                deploy.release(args)
        cleanup.assert_not_called()
