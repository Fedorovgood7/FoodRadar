"""Smoke test against the running Next.js proxy. Uses two disposable accounts."""
import json, secrets, urllib.request, urllib.error, http.cookiejar

def client():
    agent = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
    def call(method, path, data=None, status=204):
        req = urllib.request.Request('http://127.0.0.1:3000/api/v1/'+path,
            json.dumps(data).encode() if data else None,
            {'Content-Type':'application/json','X-FoodRadar':'1'}, method=method)
        try:
            result = agent.open(req)
        except urllib.error.HTTPError as exc:
            result = exc
        body = result.read()
        assert result.code == status, (method,path,result.code,body[:200])
        if status == 200:
            return json.loads(body)
    return call

a,b = client(),client()
creds = dict(email=secrets.token_hex(10)+'@example.org',password=secrets.token_hex(20))
path = 'me/pantry/lots'
try:
    a('GET','me',status=401)
    for c in (a,b):
        c('POST','auth/register',dict(creds,name='Тест',timezone='UTC',email=creds['email'] if c==a else 'b'+creds['email']))
    a('PATCH','me/preferences',dict(name='Анна',timezone='Europe/Moscow'))
    a('POST',path,dict(ingredient=1,quantity=125,expires='2025-01-01'))
    a('POST',path,dict(ingredient=1))
    rows=a('GET','me/pantry',status=200)
    assert len(rows)==2 and rows[0]['days']<0 and rows[1]['quantity'] is None
    item=path+'/'+str(rows[0]['id'])
    assert not b('GET','me/pantry',status=200)
    b('PATCH',item,dict(quantity=50),404)
    b('DELETE',item,status=404)
    a('PATCH',item,dict(quantity=80,approximate=True))
    a('POST','auth/logout')
    a('GET','me',status=401)
    a('POST','auth/login',creds)
    assert a('GET','me',status=200)['name']=='Анна'
    assert any(l['quantity']==80 for l in a('GET','me/pantry',status=200))
    a('DELETE',item)
    a('PUT','me/equipment',dict(equipment=['Духовка']))
    assert a('GET','me',status=200)['equipment']==['Духовка']
    a('POST',path,dict(ingredient=0,custom='Кефир домашний',unit='мл',quantity=200))
    a('POST',path,dict(ingredient=1,custom='Молоко домашнее',unit='мл',quantity=100))
    lots=a('GET','me/pantry',status=200)
    assert any(l['canonical']=='Молоко' and l['custom'] for l in lots)
    assert not b('GET','me/pantry',status=200)
    results=a('POST','recipes/match',dict(lots=lots,equipment=['Духовка'],servings=1),200)
    assert next(x for x in results if x['ID']==0)['Parts'][1]['Note']=='Есть'
    print('Accounts and lots OK')
finally:
    for c in (a,b):
        try: c('DELETE','me')
        except AssertionError: pass
