async function proxy(req: Request) {
  const { pathname, search } = new URL(req.url);
  const headers = new Headers();
  for (const key of ["cookie", "content-type", "x-foodradar"]) {
    const value = req.headers.get(key);
    if (value) headers.set(key, value);
  }
  const api = process.env.API_URL || "http://127.0.0.1:8080";
  const res = await fetch(api + pathname + search, {
    method: req.method,
    headers,
    cache: "no-store",
    redirect: "error",
    body: req.body ? await req.text() : undefined,
    signal: AbortSignal.timeout(8000),
  });
  const out = new Headers({ "cache-control": "no-store" });
  for (const key of ["content-type", "set-cookie"]) {
    const value = res.headers.get(key);
    if (value) out.set(key, value);
  }
  return new Response(res.body, { status: res.status, headers: out });
}
export {
  proxy as GET,
  proxy as POST,
  proxy as PATCH,
  proxy as PUT,
  proxy as DELETE,
};
