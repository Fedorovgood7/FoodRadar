import Kitchen from "./Kitchen";
type Ingredient = { id: number; name: string; unit: string };

async function search(query: string): Promise<Ingredient[] | null> {
  const api = process.env.API_URL || "http://127.0.0.1:8080";
  try {
    const res = await fetch(
      api + "/api/v1/ingredients?query=" + encodeURIComponent(query),
      {
        cache: "no-store",
        signal: AbortSignal.timeout(4000),
      },
    );
    return res.ok ? await res.json() : null;
  } catch {
    return null;
  }
}

export default async function Home({
  searchParams,
}: {
  searchParams: Promise<{ q?: string }>;
}) {
  const { q = "" } = await searchParams;
  const items = await search(q);
  return <Kitchen items={items} query={q} />;
}
