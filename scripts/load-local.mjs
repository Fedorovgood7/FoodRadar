// Fixed local target and bounded concurrency. Never use production credentials.
import { performance } from "node:perf_hooks";
import { setTimeout as sleep } from "node:timers/promises";
const host = process.argv.includes("--standalone") ? "http://127.0.0.1:3100" : "http://127.0.0.1:3000";
const routes = ["/", "/api/v1/ingredients?query=мол", "/api/v1/recipes", "/api/v1/recipes/match"];
const mix = [0,1,2,3,1,2,3,1,2,3];
async function request(i) {
  const started = performance.now();
  const opts = { redirect:"error", signal:AbortSignal.timeout(5000) };
  if(i===3)Object.assign(opts,{method:"POST",headers:{"content-type":"application/json","x-foodradar":"1"},
    body:JSON.stringify({servings:2,equipment:["Плита"],lots:[{canonical:"Яйца",unit:"шт.",quantity:4},{canonical:"Молоко",unit:"мл",quantity:200}]})});
  try {
    const r = await fetch(host+routes[i],opts);
    const body=await r.text();
    if(!r.ok||!body.includes(["FoodRadar","Молоко","Омлет","Group"][i])) return r.ok?"invalid":"http"+r.status;
    return performance.now()-started;
  }catch(e){return e.name==="TimeoutError"?"timeout":"network"}
}
function stats(samples){
  const failures={}; for(const x of samples)if(typeof x==="string")failures[x]=(failures[x]||0)+1;
  const ok=samples.filter(x=>typeof x==="number").sort((a,b)=>a-b);
  const at=p=>Number(ok[Math.ceil(ok.length*p)-1]?.toFixed(2)??0);
  return {requests:samples.length,failures,errors:samples.length-ok.length,p50:at(.5),p95:at(.95),p99:at(.99),max:at(1)};
}
for(let i=0;i<8;i++)if(await request(i%4)===null)throw Error("Local FoodRadar is not ready");
for (const rate of [10,30,60]){
  const started=performance.now(), pending=new Set(), rows=routes.map(()=>[]);
  for(let i=0;i<rate*15;i++){
    const delay=started+i*1000/rate-performance.now();
    if(delay>0)await sleep(delay);
    const route=mix[i%mix.length];
    if(pending.size>=16){rows[route].push("concurrencyLimit");continue}
    const p=request(route).then(t=>rows[route].push(t)).finally(()=>pending.delete(p));
    pending.add(p);
  }
  await Promise.all(pending);
  const all=stats(rows.flat());
  console.log(JSON.stringify({rate,duration_s:+((performance.now()-started)/1000).toFixed(2),...all,routes:rows.map(stats)}));
  if(all.errors>0)process.exitCode=1;
  if(all.errors>all.requests*.05)break;
}
