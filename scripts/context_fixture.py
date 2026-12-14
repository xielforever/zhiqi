#!/usr/bin/env python3
"""RA-09 isolated contexts/cache scenes. Earlier scenes and evidence are immutable."""
import argparse,importlib.util,json,os,secrets,subprocess,sys,time
from pathlib import Path
ROOT=Path(__file__).resolve().parents[1]
spec=importlib.util.spec_from_file_location('download_base',ROOT/'scripts/download_fixture.py');download=importlib.util.module_from_spec(spec);spec.loader.exec_module(download);base=download.base
STATE_ROOT=Path.home()/'.local/state/zhiqi-ra09';STATE_ROOT.mkdir(parents=True,exist_ok=True,mode=0o700);os.chmod(STATE_ROOT,0o700)
base.BUILD=ROOT/'.dev/ra09-build';base.POINTER=ROOT/'.dev/ra09-latest';base.Path=lambda *parts:STATE_ROOT if parts==('/tmp',) else Path(*parts)
def runner(args,state=None,env=None,**kwargs):
    if state and env:
        cfg=json.loads((state/'env.json').read_text());env=env|{'ZHIQI_TEST_CREDENTIAL_DSN':cfg['credentialDsn'],'ZHIQI_TEST_DELIVERY_DSN':cfg['deliveryDsn'],'ZHIQI_TEST_CONTEXT_DSN':cfg['contextDsn'],'ZHIQI_RA_PACKAGE_KEYS':'/fixture/package-keys.json','ZHIQI_TEST_CATALOG_BINARY':'/work/.dev/ra09-build/zhiqi-catalog'}
    return download.credential.previous_runner(args,state,env,**kwargs)
def build():
    base.BUILD.mkdir(parents=True,exist_ok=True);commands=['python3 scripts/generate_v02_contracts.py --check']
    for name in ('zhiqi','zhiqi-catalog','zhiqi-connect','zhiqi-demo-http','zhiqi-provision','zhiqi-credentials','zhiqi-download','zhiqi-session'):
        if (ROOT/'cmd'/name).exists():commands.append(f'go build -p 2 -o .dev/ra09-build/{name} ./cmd/{name}')
    commands.append('go test -c -o .dev/ra09-build/resources.test ./internal/resources');download.credential.recovery.provision.original_runner(['sh','-c',' && '.join(commands)])
base.build=build;base.runner=runner
def prepare():
    download.prepare();state,cfg=base.selected();from urllib.parse import urlsplit
    cfg['context_password']=secrets.token_hex(24);base.admin(cfg,'postgres',f"CREATE ROLE zhiqi_contexts LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '{cfg['context_password']}';GRANT CONNECT ON DATABASE zhiqi_meta TO zhiqi_contexts;")
    address=urlsplit(cfg['ZHIQI_METADATA_DSN']).netloc.rsplit('@',1)[1];cfg['contextDsn']=f"postgres://zhiqi_contexts:{cfg['context_password']}@{address}/zhiqi_meta?sslmode=disable"
    env=os.environ|{'ZHIQI_MIGRATION_DSN':cfg['ZHIQI_MIGRATION_DSN']}
    for args in (['grant-context-runtime','zhiqi_contexts'],['grant-context-enrollment','zhiqi_credentials']):subprocess.run([str(base.BUILD/'zhiqi-catalog'),*args],env=env,check=True,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    cfg['raContextPhase']=True;base.dev.write_private(state/'env.json',json.dumps(cfg));print(json.dumps({'phase':'RA-09','runId':cfg['runId'],'privateState':str(state),'separateContextRuntime':True,'legacyScenesChanged':False}))
def smoke():
    state,cfg=base.selected();env=base.dev.runtime_env(cfg)|{'ZHIQI_TEST_STATE':str(state),'ZHIQI_TEST_BINARY':str(base.BUILD/'zhiqi'),'ZHIQI_TEST_CONNECT_BINARY':str(base.BUILD/'zhiqi-connect'),'ZHIQI_TEST_PROVISION_BINARY':str(base.BUILD/'zhiqi-provision'),'ZHIQI_TEST_CREDENTIAL_BINARY':str(base.BUILD/'zhiqi-credentials'),'ZHIQI_TEST_DOWNLOAD_BINARY':str(base.BUILD/'zhiqi-download'),'ZHIQI_TEST_SESSION_BINARY':str(base.BUILD/'zhiqi-session')}
    r=subprocess.run([sys.executable,'tests/context_e2e.py'],cwd=ROOT,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True);log=state/('context-wire-'+str(time.time_ns())+'.log');base.dev.write_private(log,r.stdout)
    if r.returncode:raise SystemExit('RA-09 process verification failed; private evidence: '+str(log))
    report=json.loads((state/'context-e2e-results.json').read_text());print(json.dumps({'exitCode':0,'checks':report['passed'],'evidence':str(state/'context-e2e-results.json')}))
if __name__=='__main__':
    p=argparse.ArgumentParser();p.add_argument('command',choices=['prepare','test','wire','access-smoke','provision-smoke','credential-smoke','download-smoke','recovery-smoke','smoke','contracts']);a=p.parse_args()
    try:{'prepare':prepare,'test':base.test,'wire':base.wire,'access-smoke':download.credential.recovery.provision.access.smoke,'provision-smoke':download.credential.recovery.provision.smoke,'credential-smoke':download.credential.smoke,'download-smoke':download.smoke,'recovery-smoke':download.credential.recovery.smoke,'smoke':smoke,'contracts':base.contracts}[a.command]()
    except subprocess.CalledProcessError as e:raise SystemExit(f'RA-09 isolated command failed (exit {e.returncode}); private failure scene retained.')
