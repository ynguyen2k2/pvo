from pathlib import Path
import yaml, zipfile, re, hashlib, copy
from jsonschema import Draft7Validator
root=Path(__file__).resolve().parents[1]
ref=root/'backend/db/reference'; mig=root/'backend/db/migrations'
with zipfile.ZipFile(root/'docs/baselines/PVO_Physical_Database_Design_v1.0.zip') as z:
 for f in ['001_schema.sql','002_seed.sql','003_integrity_audit.sql','normalization_reference.py']:
  name=next(n for n in z.namelist() if n.split('/')[-1]==f)
  assert (ref/f).read_bytes()==z.read(name),f
  print(f,hashlib.sha256((ref/f).read_bytes()).hexdigest())
for a,b in [('001_schema.sql','00001_domain_schema.sql'),('002_seed.sql','00002_domain_seed.sql'),('004_language_seed.sql','00003_languages.sql')]:
 old=(ref/a).read_text();new=(mig/b).read_text()
 old=re.sub(r'^BEGIN;\s*\n','',old,count=1,flags=re.M);old=re.sub(r'^COMMIT;\s*\Z','',old,flags=re.M)
 new=re.sub(r'^-- \+goose .*\n','',new,flags=re.M)
 assert old.strip()==new.strip(),a
print('Original SQL byte preservation and Goose wrapper equivalence: passed.')
a=yaml.safe_load((root/'api/openapi.yaml').read_text());old=yaml.safe_load((root/'docs/baselines/openapi-v1.1.0-rc.1.yaml').read_text());old['info']=a['info'];assert old==a
print('Approved v1.1 contract: metadata-only change from accepted candidate.')
search=a['components']['schemas']['SearchRequest'];prop=search['properties']['enrichmentFilter'];v=Draft7Validator(prop)
for val,ok in [('any',True),('without_meaning',True),('with_meaning',False),('pending',False),(1,False),(None,False),('',False)]:assert v.is_valid(val)==ok,(val,prop)
print('7 Inbox enum checks passed.')
expected={(method.upper(),'/api/v1'+p) for p,ops in a['paths'].items() for method,op in ops.items() if op['operationId'] not in ('login','getSession','logout','getReceipt')}
actual=set(re.findall(r'\{"([A-Z]+)",\s*"([^"]+)"\}',(root/'backend/internal/httpapi/routes.go').read_text()));assert expected==actual
print(f'{len(actual)} disabled-route declarations match API; three auth handlers and read-only receipt lookup enabled.')
