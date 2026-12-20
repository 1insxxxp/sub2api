import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import reconcile_gateway_ports as reconcile


class ReconcileGatewayPortsTest(unittest.TestCase):
    def test_rewrites_ports_by_location_without_cascading_port_swaps(self):
        config = '''    location / {
        proxy_pass http://127.0.0.1:32775;
    }
    location ~* ^/(assets/.*|logo\\.png|favicon\\.ico)$ {
        proxy_pass http://127.0.0.1:32775;
    }
    location @sub2api_previous_abcdef123_assets {
        proxy_pass http://127.0.0.1:32771;
    }
'''
        result = reconcile.rewrite_config(config, 'api', 32771, {('api', 'abcdef123'): 32775})
        self.assertEqual(result.count('proxy_pass http://127.0.0.1:32771;'), 2)
        self.assertIn('location @sub2api_previous_abcdef123_assets {\n'
                      '        proxy_pass http://127.0.0.1:32775;', result)
        self.assertEqual(reconcile.rewrite_config(result, 'api', 32771,
                                                  {('api', 'abcdef123'): 32775}), result)

    def test_preserves_other_upstreams_and_stopped_asset_fallbacks(self):
        config = '''    location ~ ^/api/v1/(?:model-status(?:/png)?|settings/public)$ {
        proxy_pass http://127.0.0.1:32775;
    }
    location @sub2api_previous_abcdef123_assets {
        proxy_pass http://127.0.0.1:32772;
    }
    location = /internal/catalog/snapshot {
        proxy_pass https://43.134.235.139;
    }
'''
        result = reconcile.rewrite_config(config, 'api', 32771, {})
        self.assertIn('proxy_pass http://127.0.0.1:32771;', result)
        self.assertIn('proxy_pass http://127.0.0.1:32772;', result)
        self.assertIn('proxy_pass https://43.134.235.139;', result)

    def test_validates_manifest_container_identity_and_health(self):
        result = {'commit': 'a' * 40, 'gateways': {'api': {'container': 'active-api'},
                                                'direct': {'container': 'active-direct'}}}
        containers = []
        for name, port in [('active-api', '32771'), ('active-direct', '32769')]:
            containers.append({'Name': '/' + name, 'Config': {'Labels': {
                'passion.release.commit': 'a' * 40}},
                'State': {'Running': True, 'OOMKilled': False, 'Health': {'Status': 'healthy'}},
                'NetworkSettings': {'Ports': {'8080/tcp': [{'HostIp': '127.0.0.1',
                                                          'HostPort': port}]}}})
        self.assertEqual(reconcile.active_ports(result, containers), {'api': 32771, 'direct': 32769})
        containers[0]['Config']['Labels']['passion.release.commit'] = 'b' * 40
        with self.assertRaisesRegex(RuntimeError, 'commit'):
            reconcile.active_ports(result, containers)
        containers[0]['Config']['Labels']['passion.release.commit'] = 'a' * 40
        containers[0]['State']['Health']['Status'] = 'starting'
        with self.assertRaisesRegex(RuntimeError, 'healthy'):
            reconcile.active_ports(result, containers)

    def test_rejects_non_loopback_published_port(self):
        container = {'State': {'Running': True, 'OOMKilled': False,
                               'Health': {'Status': 'healthy'}},
                     'NetworkSettings': {'Ports': {'8080/tcp': [{'HostIp': '0.0.0.0',
                                                                'HostPort': '32771'}]}}}
        with self.assertRaisesRegex(RuntimeError, 'loopback'):
            reconcile.container_port(container)

    def test_atomic_write_preserves_symlink_and_permissions(self):
        with tempfile.TemporaryDirectory() as directory:
            target = Path(directory) / 'available.conf'
            target.write_text('before')
            target.chmod(0o640)
            link = Path(directory) / 'enabled.conf'
            link.symlink_to(target)
            reconcile.atomic_write(link, 'after')
            self.assertTrue(link.is_symlink())
            self.assertEqual(target.read_text(), 'after')
            self.assertEqual(target.stat().st_mode & 0o777, 0o640)


if __name__ == '__main__':
    unittest.main()
