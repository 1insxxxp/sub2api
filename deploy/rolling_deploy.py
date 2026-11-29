import argparse,copy,fcntl,http.client,json,os,pathlib,re,socket,subprocess,time
from concurrent.futures import ThreadPoolExecutor
parser=argparse.ArgumentParser(description="无损滚动部署 Sub2API 双网关")
parser.add_argument("commit")
parser.add_argument("--version", required=True)
parser.add_argument("--image", required=True)
parser.add_argument("--old-rev", required=True)
parser.add_argument("--old-version", default="0.2.25")
args=parser.parse_args()
sha=args.commit
assert re.fullmatch('[0-9a-f]{40}',sha)
rev=sha[:9]
version=args.version
image=args.image
old_rev=args.old_rev
old_version=args.old_version
root=pathlib.Path(f'/opt/sub2api-releases/{version}-{rev}')
backup=pathlib.Path(f'/opt/backups/sub2api-release-{rev}')
os.umask(0o077)
lock=open('/var/lock/sub2api-deployment.lock','w')
fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
def run(*args):
 return subprocess.check_output(args,stderr=subprocess.STDOUT,timeout=60)
def inspect(name):
 return json.loads(run('docker','inspect',name))[0]
def get(url,host=None):
 args=['curl','--noproxy','*','-fsS','--max-time','15']
 if host: args+=['--resolve',f'{host}:443:127.0.0.1']
 return run(*args,url)
def public_version(host):
 for attempt in range(16):
  try:
   response=json.loads(get(f'https://{host}/api/v1/settings/public',host))
   if response['data']['version']==version:
    return
  except (subprocess.SubprocessError, KeyError, ValueError):
   pass
  time.sleep(1)
 raise RuntimeError(f'{host}: expected release version {version}')

def healthy(port):
 return json.loads(get(f'http://127.0.0.1:{port}/health'))['status']=='ok'
def api(method,path,data=None):
 class Engine(http.client.HTTPConnection):
  def connect(self):
   self.sock=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM)
   self.sock.settimeout(60)
   self.sock.connect('/var/run/docker.sock')
 conn=Engine('localhost')
 conn.request(method,path,json.dumps(data) if data else None,{'Content-Type':'application/json'})
 resp=conn.getresponse(); raw=resp.read(); conn.close()
 assert resp.status in (200,201,204), ('Docker API status', resp.status)
 return json.loads(raw) if raw else None
backup.mkdir(parents=True,exist_ok=False)
assert sha.encode() in run('docker','run','--rm','--entrypoint','/app/sub2api',image,'-version')
roles=[('direct','direct-passionapi.conf',18481,18483,'direct.passionapi.com'),('api','sub2api.conf',18480,18482,'api.passionapi.com')]
configs={}
prepared=[]
for role,filename,oldport,newport,host in roles:
 name=f'sub2api-{role}-{old_version}-{old_rev}'
 old=inspect(name)
 assert old['State']['Health']['Status']=='healthy'
 assert old['HostConfig']['PortBindings']['8080/tcp'][0]['HostPort']==str(oldport)
 assert old_rev.encode() in run('docker','exec',name,'/app/sub2api','-version')
 assert not run('ss','-H','-lnt',f'sport = :{newport}').strip()
 (backup/f'{role}-container.json').write_text(json.dumps(old))
 path=pathlib.Path('/etc/nginx/sites-enabled')/filename
 before=path.read_bytes()
 assert before.count(f'proxy_pass http://127.0.0.1:{oldport};'.encode())==2
 assert b'proxy_read_timeout 1800s;' in before
 (backup/filename).write_bytes(before)
 configs[role]=(path,before)
 prepared.append((role, oldport, newport, old))

def start_candidate(item):
 role,oldport,newport,old=item
 body=copy.deepcopy(old['Config']); body.update(Hostname='',Image=image)
 body['Labels']={**(body.get('Labels') or {}),'passion.release.commit':sha}
 body['HostConfig']=copy.deepcopy(old['HostConfig'])
 body['HostConfig']['PortBindings']={'8080/tcp':[{'HostIp':'127.0.0.1','HostPort':str(newport)}]}
 networks=old['NetworkSettings']['Networks']
 assert networks and not any(n.get('IPAMConfig') or n.get('Links') or n.get('DriverOpts') for n in networks.values())
 body['NetworkingConfig']={'EndpointsConfig':{key:{} for key in networks}}
 newname=f'sub2api-{role}-{version}-{rev}'
 api('POST',f'/containers/create?name={newname}',body)
 api('POST',f'/containers/{newname}/start')
 for _ in range(60):
  try:
   if healthy(newport) and inspect(newname)['State'].get('Health',{}).get('Status')=='healthy':
    assert sha.encode() in run('docker','exec',newname,'/app/sub2api','-version')
    assert inspect(newname)['Config']['Env']==old['Config']['Env']
    assert inspect(newname)['Mounts']==old['Mounts']
    oldhtml=get(f'http://127.0.0.1:{oldport}/')
    oldasset=re.search(rb'<script[^>]+src=["\'](/assets/[^"\']+\.js)',oldhtml)[1].decode()
    print(f'{role} candidate healthy port={newport}',flush=True)
    return role, oldasset
  except Exception:
   time.sleep(2)
 raise RuntimeError(f'{role} candidate unhealthy')

with ThreadPoolExecutor(max_workers=2) as pool:
 for role,oldasset in pool.map(start_candidate, prepared):
  path,before=configs[role]
  configs[role]=(path,before,oldasset)
status=pathlib.Path('/etc/nginx/sites-enabled/status.passionapi.com.conf')
statusbefore=status.read_bytes()
(backup/status.name).write_bytes(statusbefore)
changed=[]
try:
 for role,filename,oldport,newport,host in roles:
  path,before,oldasset=configs[role]
  assert path.read_bytes()==before
  after=before.replace(f'proxy_pass http://127.0.0.1:{oldport};'.encode(),f'proxy_pass http://127.0.0.1:{newport};'.encode())
  oldfallback=f'@sub2api_previous_92049a167_{role}_assets'.encode()
  assert after.count(b'error_page 404 = '+oldfallback+b';') == 1
  newfallback=b'@sub2api_previous_fb3598c58_assets'
  assert newfallback not in after
  after=after.replace(b'error_page 404 = '+oldfallback+b';',b'error_page 404 = '+newfallback+b';',1)
  marker=b'    location '+oldfallback+b' {'
  assert after.count(marker)==1
  block=(f'    location {newfallback.decode()} {{\n        proxy_pass http://127.0.0.1:{oldport};\n        proxy_http_version 1.1;\n        proxy_set_header Host $host;\n        proxy_intercept_errors on;\n        recursive_error_pages on;\n        error_page 404 = {oldfallback.decode()};\n        add_header Cache-Control "public, max-age=2592000, immutable";\n    }}\n\n').encode()
  after=after.replace(marker,block+marker,1)
  path.write_bytes(after); changed.append((path,before))
  run('nginx','-t'); run('systemctl','reload','nginx')
  assert json.loads(get(f'https://{host}/health',host))['status']=='ok'
  public_version(host)
  html=get(f'https://{host}/',host)
  asset=re.search(rb'<script[^>]+src=["\'](/assets/[^"\']+\.js)',html)[1].decode()
  assert get(f'https://{host}{asset}',host)
  assert get(f'https://{host}{oldasset}',host)
  print(f'{role} switched and verified',flush=True)
 assert status.read_bytes()==statusbefore
 assert statusbefore.count(b'proxy_pass http://127.0.0.1:18480;')==1
 status.write_bytes(statusbefore.replace(b'proxy_pass http://127.0.0.1:18480;',b'proxy_pass http://127.0.0.1:18482;'))
 changed.append((status,statusbefore)); run('nginx','-t'); run('systemctl','reload','nginx')
 public_version('status.passionapi.com')
 for role,_,_,newport,host in roles:
  assert json.loads(get(f'https://{host}/health'))['status']=='ok'
  state=inspect(f'sub2api-{role}-{version}-{rev}')['State']
  assert state['Health']['Status']=='healthy' and not state['OOMKilled']
 print('DEPLOYMENT_VERIFIED '+sha,flush=True)
except Exception:
 for path,before in reversed(changed): path.write_bytes(before)
 run('nginx','-t'); run('systemctl','reload','nginx')
 print('ROUTES_ROLLED_BACK',flush=True)
 raise
root.mkdir(parents=True, exist_ok=True)
(root/'deployment-result.json').write_text(json.dumps({'commit':sha,'image':image,'backup':str(backup),'roles':roles}))
