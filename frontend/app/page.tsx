type Ingredient = { id: number; name: string; unit: string };

async function search(query: string): Promise<Ingredient[] | null> {
  const api = process.env.API_URL || "http://127.0.0.1:8080";
  try {
    const res = await fetch(api + "/api/v1/ingredients?query=" + encodeURIComponent(query), {
      cache: "no-store", signal: AbortSignal.timeout(4000)
    });
    return res.ok ? await res.json() : null;
  } catch {
    return null;
  }
}

export default async function Home({ searchParams }: {
  searchParams: Promise<{ q?: string }>
}) {
  const { q = "" } = await searchParams;
  const items = await search(q);
  return <main className="max-w-4xl mx-auto p-5 md:p-12">
    <header className="font-bold text-2xl tracking-tight mb-10">◉ FoodRadar</header>
    <section className="bg-[#e5edcf] rounded-3xl p-6 md:p-12">
      <h1 className="font-serif text-4xl md:text-6xl tracking-tight">Что есть дома?</h1>
      <form className="flex gap-2 mt-6">
        <input className="bg-white rounded-full p-4 flex-1 min-w-0" name="q"
          defaultValue={q} aria-label="Продукт" placeholder="Например, молоко" />
        <button className="bg-[#24553e] text-white rounded-full px-6 cursor-pointer">Найти</button>
      </form>
    </section>
    <h2 className="text-2xl font-semibold mt-9 mb-4">Каталог продуктов</h2>
    {items === null ? <p role="alert">Каталог временно недоступен. Повторите поиск позже.</p>
      : items.length ? <ul className="grid gap-3 sm:grid-cols-2">
        {items.map(item => <li key={item.id} className="bg-white p-5 rounded-2xl flex justify-between">
          <strong>{item.name}</strong><span>{item.unit}</span>
        </li>)}
      </ul> : <p>Ничего не найдено. <a className="underline" href="/">Все продукты</a></p>}
  </main>;
}
