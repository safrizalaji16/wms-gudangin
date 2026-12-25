#!/usr/bin/env python3
"""Build/test a NEW isolated stack; never loads .env or touches existing volumes.
Requires Python 3 and Docker Compose. All generated credentials stay temporary.
"""
import json
import os
from pathlib import Path
import secrets
import subprocess
import tempfile
import time
import urllib.request
import urllib.error

ROOT = Path(__file__).resolve().parents[1]


def latest_migration():
    return max(int(path.name.split('_')[0]) for path in (ROOT / 'backend/migrations').glob('*.up.sql'))


def main():
    project = 'gudangin-smoke-' + secrets.token_hex(6)
    password = secrets.token_hex(24)
    env = dict(os.environ, JWT_SECRET=secrets.token_hex(32), DB_PASSWORD=secrets.token_hex(24),
               COMPOSE_PROJECT_NAME=project, APP_ENV='production', DB_SSLMODE='disable',
               DB_USER='smoke', DB_NAME='smoke')
    with tempfile.TemporaryDirectory(prefix=project) as temp:
        config = json.loads(subprocess.check_output(['docker', 'compose', '--env-file', '/dev/null',
            '-f', str(ROOT / 'docker-compose.yml'), 'config', '--format', 'json'], env=env))
        config['name'] = project
        for name, volume in config.get('volumes', {}).items():
            volume.pop('external', None)
            volume['name'] = project + '_' + name
        for service in config['services'].values():
            for port in service.get('ports', []):
                port.update(host_ip='127.0.0.1', published='0')
        path = Path(temp) / 'compose.json'
        path.write_text(json.dumps(config))
        path.chmod(0o600)
        compose = ['docker', 'compose', '-p', project, '-f', str(path)]
        def run(*args, input=None):
            result = subprocess.run(compose + list(args), input=input, text=True, capture_output=True)
            if result.returncode:
                output = result.stdout + result.stderr
                for secret in [password, env['JWT_SECRET'], env['DB_PASSWORD']]:
                    output = output.replace(secret, '[REDACTED]')
                raise RuntimeError(output)
            return result.stdout.strip()
        def sql(statement):
            return run('exec', '-T', 'postgres', 'psql', '-U', 'smoke', '-d', 'smoke',
                       '-v', 'ON_ERROR_STOP=1', '-At', input=statement)
        try:
            print('PROJECT', project, flush=True)
            run('up', '-d', '--build', '--wait', '--wait-timeout', '240')
            print('PASS image builds and all service health checks', flush=True)
            assert sql('SELECT version, dirty FROM schema_migrations;') == f'{latest_migration()}|f'
            print('PASS fresh migrations at the latest version, clean', flush=True)
            backend = 'http://' + run('port', 'backend', '3000')
            frontend = 'http://' + run('port', 'frontend', '80')
            token = ''
            def request(method, route, body=None, expected=200, base=None):
                headers = {'Content-Type': 'application/json'}
                if token:
                    headers['Authorization'] = 'Bearer ' + token
                req = urllib.request.Request((base or backend) + route,
                    data=json.dumps(body).encode() if body is not None else None,
                    headers=headers, method=method)
                try:
                    with urllib.request.urlopen(req, timeout=10) as resp:
                        status, raw = resp.status, resp.read()
                except urllib.error.HTTPError as err:
                    status, raw = err.code, err.read()
                assert status == expected, f'{method} {route}: HTTP {status}, expected {expected}'
                return json.loads(raw) if raw.startswith(b'{') else raw
            assert request('GET', '/ready')['status'] == 'ready'
            request('GET', '/', base=frontend)
            request('GET', '/api/products', expected=401, base=frontend)
            print('PASS readiness, SPA, nginx API proxy, API closed without a token', flush=True)
            run('exec', '-T', 'backend', '/app/create-owner', '-name', 'Smoke Owner',
                '-email', 'smoke@example.test', input=password + '\n')
            token = request('POST', '/api/auth/login', {'email':'smoke@example.test','password':password})['data']['token']
            for route, payload in [('suppliers',{'supplierName':'Smoke Supplier'}),('customers',{'customerName':'Smoke Customer'}),('warehouses',{'warehouseName':'Smoke Warehouse'}),('products',{'productName':'Smoke Product','sku':'SMOKE-1','pcsPerDus':12})]:
                request('POST', '/api/' + route, payload, 201)
            def first(route):
                data = request('GET', '/api/' + route)['data']
                return data[0] if isinstance(data,list) else data['items'][0]
            supplier = first('suppliers')['supplierPK']; customer = first('customers')['customerPK']
            warehouse = first('warehouses')['warehousePK']; product = first('products')['productPK']
            def stock(expected):
                assert int(sql('SELECT COALESCE(sum(total_pcs),0) FROM stocks;')) == expected
                data = request('GET','/api/stock')['data']
                items = data if isinstance(data,list) else data['items']
                assert sum(item['totalPcs'] for item in items) == expected
            inbound = {'trxInNo':'SMOKE-IN','whsId':warehouse,'trxInDate':'2026-10-07','trxInSupplId':supplier,'details':[{'trxInDProductId':product,'trxInDQtyDus':2,'trxInDQtyPcs':5}]}
            request('POST','/api/inbound',inbound,201); stock(29)
            outbound = {'trxOutNo':'SMOKE-OUT','whsId':warehouse,'trxOutDate':'2026-10-07','trxOutSupplId':customer,'details':[{'trxOutDProductId':product,'trxOutDQtyDus':1,'trxOutDQtyPcs':2}]}
            request('POST','/api/outbound',outbound,201); stock(15)
            bad = dict(outbound, trxOutNo='SMOKE-OVER', details=[{'trxOutDProductId':product,'trxOutDQtyPcs':999}])
            request('POST','/api/outbound',bad,409); stock(15)
            assert sql('SELECT count(*) FROM outbound_headers;') == '1'
            out_id=first('outbound')['trxOutPK']; in_id=first('inbound')['trxInPK']
            request('POST',f'/api/outbound/{out_id}/cancel',{'reason':'Smoke rollback'}); stock(29)
            request('POST',f'/api/inbound/{in_id}/cancel',{'reason':'Smoke rollback'}); stock(0)
            assert sql('SELECT count(*) FROM stock_mutations;') == '4'
            for report in ['stock', 'stock-mutations']:
                assert request('GET', f'/api/reports/{report}?format=xlsx', base=frontend).startswith(b'PK')
                assert request('GET', f'/api/reports/{report}?format=pdf', base=frontend).startswith(b'%PDF')
            print('PASS login/master data/inbound 29/outbound 15/oversell rollback/cancel 29 then 0/four mutations/reports', flush=True)
            run('up','-d','--force-recreate','postgres')
            for _ in range(60):
                try:
                    if sql('SELECT count(*) FROM stock_mutations;') == '4': break
                except RuntimeError: pass
                time.sleep(1)
            else: raise AssertionError('postgres recreation did not retain data')
            stock(0)
            assert request('GET','/ready')['status'] == 'ready'
            run('run','--rm','migrate')
            print('PASS PostgreSQL container recreation persistence and idempotent migration rerun', flush=True)
        finally:
            run('down','--volumes','--remove-orphans','--rmi','local')
            left = subprocess.check_output(['docker','ps','-aq','--filter','label=com.docker.compose.project='+project],text=True).strip()
            volumes = subprocess.check_output(['docker','volume','ls','-q','--filter','label=com.docker.compose.project='+project],text=True).strip()
            assert not left and not volumes, 'temporary project cleanup incomplete'
            print('PASS isolated runtime and own volumes cleaned', flush=True)


if __name__ == '__main__':
    main()
