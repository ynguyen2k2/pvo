"""Local structural and JSON-schema smoke checks; not a full OAS validator.
Run: python verify_contract.py (requires PyYAML, jsonschema; FastAPI optional).
"""
from pathlib import Path
import re, json, yaml, copy
from jsonschema import Draft7Validator, FormatChecker
P=Path(__file__).resolve().parent
D=yaml.safe_load((P/'openapi.yaml').read_text()); S=D['components']['schemas']; ops={}; pairs=set(); refs=0

def resolve(r):
 assert r.startswith('#/'), r
 v=D
 for n in r[2:].split('/'):v=v[n.replace('~1','/').replace('~0','~')]
 return v

def walk(x):
 global refs
 if isinstance(x,dict):
  if '$ref' in x:resolve(x['$ref']);refs+=1
  for v in x.values():walk(v)
 elif isinstance(x,list):
  for v in x:walk(v)
walk(D)
for path, methods in D['paths'].items():
 for method,o in methods.items():
  assert method in ('get','post','patch','put','delete')
  oid=o['operationId'];assert oid not in ops;ops[oid]=o;pairs.add((method,path))
  pars=[resolve(p['$ref']) if '$ref' in p else p for p in o.get('parameters',[])]
  names=[(p['in'],p['name']) for p in pars];assert len(names)==len(set(names)),oid
  assert {p['name'] for p in pars if p['in']=='path'}==set(re.findall(r'\{([^}]+)\}',path)),oid
  assert all(p.get('required') for p in pars if p['in']=='path'),oid
  if method!='get' and oid!='login':assert ('header','X-CSRF-Token') in names,oid
  assert (o.get('security',D['security'])==[])==(oid=='login'),oid
  if any('MutationOutcome' in json.dumps(v) for k,v in o['responses'].items() if k.startswith('2')):assert ('header','Idempotency-Key') in names,oid
  if method in ('get','delete'):assert 'requestBody' not in o,oid
  if 'requestBody' in o:assert o['requestBody']['required'] and o['requestBody']['content'],oid
  assert any(k.startswith('2') for k in o['responses']),oid
  assert o['x-first-phase'] in ('P0','P1') and o['x-fr'],oid
  for k,v in o['responses'].items():
   v=resolve(v['$ref']) if '$ref' in v else v
   assert v['description']
   if k=='204':assert 'content' not in v
   else:assert v['content']
# Convert local OAS schema subset to JSON Schema for payload smoke validation.
def translate(x):
 if isinstance(x,list):return [translate(v) for v in x]
 if not isinstance(x,dict):return x
 x={k:translate(v) for k,v in x.items() if k!='nullable'} if not x.get('nullable') else {k:translate(v) for k,v in x.items() if k!='nullable'}|{'type':[x['type'],'null']}
 if isinstance(x.get('type'),list) and 'enum' in x:x['enum']=x['enum']+[None]
 return x
# use definitions and refs to match original pointer location
for n,s in S.items():Draft7Validator.check_schema(translate(s))
root={'components':{'schemas':translate(S)}}
uid='123e4567-e89b-42d3-a456-426614174000'; uid2='123e4567-e89b-42d3-a456-426614174001'; key='20261215T080000Z_'+'a'*32
fixtures=[('Login',{'username':'owner','password':'example-not-real'},True),('Login',{'username':'owner'},False),('Login',{'username':'owner','password':'x','admin':True},False),('CaptureDraft',{'languageId':uid,'originalText':'take off'},True),('CaptureDraft',{'languageId':'not-uuid','originalText':'x'},False),('CaptureDraft',{'languageId':uid,'originalText':''},False),('AssignmentInput',{'state':'explicit','valueIds':[uid]},True),('AssignmentInput',{'state':'other','valueIds':[]},False),('SearchRequest',{'mode':'all','query':'take','limit':25,'filters':[{'dimensionId':uid,'valueIds':[uid2],'includeUnspecified':False}]},True),('SearchRequest',{'mode':'all','limit':101},False),('PlanCommit',{'planId':uid,'planToken':'opaque-example','confirmed':True,'choices':[]},True),('PlanCommit',{'planId':uid,'planToken':'opaque-example','confirmed':False,'choices':[]},False),('PlanCommit',{'planId':uid,'confirmed':True,'choices':[]},False),('MeaningPatch',{'expectedHeads':[{'subjectId':uid,'revisionId':uid2}],'pos':None},True),('RelationshipCreate',{'typeId':uid,'sourceId':uid,'targetId':uid2,'expectedHeads':[]},True),('IdempotencyKey',key,True),('IdempotencyKey','arbitrary-key',False),('Error',{'code':'STALE_PLAN','message':'Preview expired or changed','requestId':'req-example','retryable':False},True),('Error',{'code':'SQL_FAILURE','message':'x','requestId':'r','retryable':False},False),('ExportRequest',{'format':'native_json','scope':'complete','dependencyPolicy':'include','includeHistory':True},True)]
# Collection Studio can carry a root item reference in a preview using existing
# schema fields. The server must still enforce the preview-to-commit invariant.
capture_plan = {
    'id': uid, 'kind': 'capture', 'expiresAt': '2026-12-19T10:00:00Z',
    'expectedHeads': [], 'conflicts': [], 'readyToCommit': True,
    'warnings': [], 'planToken': 'opaque-example', 'targetId': uid2,
    'effects': [{'action': 'create', 'localKey': 'item', 'subjectId': uid2,
                 'description': 'Proposed item'}],
}
fixtures.extend([
    ('Plan', capture_plan, True),
    ('Plan', dict(capture_plan, targetId='not-a-uuid'), False),
    ('Plan', dict(capture_plan, effects=[
        {'action': 'reuse', 'localKey': 'item', 'subjectId': uid2,
         'description': 'Reuse selected item'}
    ]), True),
])
for name,payload,valid in fixtures:
 v=Draft7Validator(dict(root,**{'$ref':'#/components/schemas/'+name}),format_checker=FormatChecker())
 assert v.is_valid(payload)==valid,(name,payload,list(v.iter_errors(payload)))
print(f'{len(ops)} operations; {len(pairs)} method/path pairs; {len(D["paths"])} paths; {len(S)} schemas; {refs} local reference occurrences resolved.')
print(f'{len(fixtures)} JSON-schema smoke fixtures passed ({sum(v for _,_,v in fixtures)} valid / {sum(not v for _,_,v in fixtures)} invalid).')
try:
 from fastapi.openapi.models import OpenAPI
except ImportError:print('FastAPI model validation unavailable.')
else:OpenAPI.model_validate(D);print('FastAPI OpenAPI object model validation passed.')
print('Cross-field domain invariants, full OAS validation, generators, Go/SQL runtime not tested by this script.')
