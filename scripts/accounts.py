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
    shopping='me/shopping-lists'
    a('POST',shopping,dict(name='Дом'))
    key=str(a('GET',shopping,status=200)['lists'][0]['id'])
    target=shopping+'/'+key+'/items'
    item=dict(name='Яйца',amount='2 шт.',suggestion='recipe:eggs')
    for _ in range(2):
        a('POST',target,item)
    a('PUT','me/minimums',dict(ingredient=1,quantity=500))
    stored=a('GET',shopping,status=200)
    assert stored['minimums']['1']==500 and len(stored['lists'][0]['items'])==1
    b('POST',target,item,404)
    url='me/shopping-items/'+str(stored['lists'][0]['items'][0]['id'])
    b('DELETE',url,status=404)
    a('PATCH',url,dict(item,checked=True))
    assert a('GET',shopping,status=200)['lists'][0]['items'][0]['checked']
    a('DELETE',url)
    a('DELETE',shopping+'/'+key)
    diary='me/nutrition/entries'
    week=diary+'?from=2026-01-01&to=2026-01-07'
    for d in ['01','07']:
        a('PUT','me/nutrition/goals',dict(day='2026-01-'+d,nutrients=[None,100,65,240]))
    meal=dict(day='2026-01-02',name='Омлет',source='Тест',quantity=1.5,unit='порц.',nutrients=[None,12,None,8])
    a('POST',diary,meal)
    result=a('GET',week,status=200)
    assert len(result['goals'])==2 and result['entries'][0]['nutrients']==meal['nutrients']
    assert b('GET',week,status=200)['entries']==[]
    url=diary+'/'+str(result['entries'][0]['id'])
    b('PATCH',url,meal,404)
    a('PATCH',url,dict(meal,quantity=2))
    assert a('GET',week,status=200)['entries'][0]['quantity']==2
    a('DELETE',url)
    assert not a('GET',week,status=200)['entries']
    a('GET','products/barcode/3017620422004',status=422)
    print('Accounts, pantry, shopping and nutrition OK')
    import os
    if os.getenv('CHECK_OFF'):
        print(a('GET','products/barcode/3017620422003',status=200))
finally:
    for c in (a,b):
        try: c('DELETE','me')
        except AssertionError: pass
