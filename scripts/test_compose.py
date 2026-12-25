#!/usr/bin/env python3
"""Secret-safe static deployment contract checks; requires Docker Compose."""
import ipaddress
import json
import os
from pathlib import Path
import secrets
import subprocess
import unittest

ROOT = Path(__file__).resolve().parents[1]


def config():
    env = dict(os.environ, JWT_SECRET=secrets.token_hex(32), DB_PASSWORD=secrets.token_hex(24))
    return json.loads(subprocess.check_output(
        ['docker', 'compose', '--env-file', '/dev/null', '-f', str(ROOT / 'docker-compose.yml'),
         'config', '--format', 'json'], env=env))


class ComposeContract(unittest.TestCase):
    def test_postgres18_volume_contains_pgdata(self):
        postgres = config()['services']['postgres']
        self.assertEqual(postgres['image'], 'postgres:18-alpine')
        self.assertIn('/var/lib/postgresql', [v['target'] for v in postgres['volumes']])

    def test_backend_waits_for_migrations_and_database_readiness(self):
        services = config()['services']
        self.assertIn('migrate', list(services))
        self.assertEqual(services['backend']['depends_on']['migrate']['condition'], 'service_completed_successfully')
        self.assertIn('/ready', ' '.join(services['backend']['healthcheck']['test']))

    def test_database_and_api_are_not_published_to_the_network(self):
        services = config()['services']
        for name in ['postgres', 'backend']:
            for port in services[name]['ports']:
                self.assertEqual(port.get('host_ip'), '127.0.0.1', name)

    def test_backend_trusts_only_private_proxies(self):
        trusted = config()['services']['backend']['environment']['TRUSTED_PROXIES'].split(',')
        for network in trusted:
            self.assertTrue(ipaddress.ip_network(network).is_private, network)


if __name__ == '__main__':
    unittest.main()
