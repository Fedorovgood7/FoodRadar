"use client";
import { useState, useEffect } from "react";
import { api, type Lot, type Product } from "./Kitchen";
type Item = {
  id: number;
  name: string;
  amount: string;
  checked: boolean;
  suggestion: string | null;
};
type List = { id: number; name: string; items: Item[] };
type Dish = {
  ID: number;
  Title: string;
  Parts: { Name: string; Note: string; Unit: string }[];
};
const path = "/me/shopping-lists";
export function Shopping({
  lots,
  catalog,
  recipe,
}: {
  lots: Lot[];
  catalog: Product[];
  recipe: { id: number; servings: number; cream: boolean } | null;
}) {
  const [lists, update] = useState<List[]>([]),
    [mins, minimums] = useState<Record<number, number>>({}),
    [selected, pick] = useState(0);
  const [dishes, results] = useState<Dish[]>([]),
    [dish, choose] = useState(recipe?.id ?? 0),
    [n, count] = useState(recipe?.servings ?? 1);
  const [suggest, toggle] = useState(recipe !== null),
    [product, select] = useState(0),
    [error, warn] = useState(""),
    [busy, lock] = useState(false);
  async function load(last = false) {
    const data = await api(path);
    update(data.lists);
    minimums(data.minimums);
    if (last) pick(data.lists.at(-1)?.id || 0);
  }
  useEffect(() => {
    load().catch((e) => warn(e.message));
  }, []);
  useEffect(() => {
    let live = true;
    results([]);
    api("/recipes/match", "POST", { lots, servings: n, cream: recipe?.cream })
      .then((d) => {
        if (live) results(d);
      })
      .catch((e) => warn(e.message));
    return () => {
      live = false;
    };
  }, [lots, n, recipe?.cream]);
  const list = lists.find((l) => l.id === selected) || lists[0],
    ingredient = catalog.find((i) => i.id === product) || catalog[0];
  async function change(url: string, method: string, data?: object) {
    lock(true);
    warn("");
    try {
      await api(url, method, data);
      await load(url === path);
      return true;
    } catch (e) {
      warn((e as Error).message);
      return false;
    } finally {
      lock(false);
    }
  }
  function add(name: string, amount: string, suggestion?: string) {
    return change(path + "/" + list.id + "/items", "POST", {
      name,
      amount,
      suggestion,
    });
  }
  function form(
    label: string,
    action: (name: string, amount: string) => Promise<boolean>,
    qty = false,
  ) {
    return (
      <form
        className="inlineForm"
        onSubmit={async (e) => {
          e.preventDefault();
          const el = e.currentTarget,
            f = new FormData(el);
          if (
            await action(String(f.get("name")), String(f.get("amount") || ""))
          )
            el.reset();
        }}
      >
        <input name="name" required placeholder={label} maxLength={100} />
        {qty && <input name="amount" placeholder="Сколько" maxLength={80} />}
        <button className="green">Добавить</button>
      </form>
    );
  }
  const ideas: { name: string; amount: string; reason: string; key: string }[] =
    [];
  for (const i of catalog) {
    const stock = lots.filter(
      (l) => l.ingredient === i.id && (l.days === null || l.days >= 0),
    );
    if (!mins[i.id] || stock.some((x) => x.approximate || x.quantity === null))
      continue;
    const rest = stock.reduce((s, x) => s + (x.quantity || 0), 0);
    if (rest < mins[i.id])
      ideas.push({
        name: i.name,
        amount: +(mins[i.id] - rest).toFixed(3) + " " + i.unit,
        reason: "Ниже минимума · осталось " + rest + " " + i.unit,
        key: "min" + i.id,
      });
  }
  const meal = dishes.find((d) => d.ID === dish);
  meal?.Parts.forEach((p) => {
    if (p.Note.startsWith("Не хватает "))
      ideas.push({
        name: p.Name,
        amount: p.Note.slice("Не хватает ".length),
        reason: meal.Title,
        key: "recipe" + dish + ":" + p.Name,
      });
  });
  return (
    <fieldset disabled={busy}>
      <h1>Покупки</h1>
      <div className="tabs plannerTabs">
        <button
          className={!suggest ? "green" : ""}
          onClick={() => toggle(false)}
        >
          Мои списки
        </button>
        <button className={suggest ? "green" : ""} onClick={() => toggle(true)}>
          Рекомендации
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
      <div className="columns">
        <div className="stack">
          <section className="tint">
            <h2>{suggest ? "Перенести в список" : "Мои списки"}</h2>
            {lists.map((l) => (
              <button
                className={list === l ? "green" : ""}
                key={l.id}
                onClick={() => pick(l.id)}
              >
                {l.name} · {l.items.filter((i) => !i.checked).length}
              </button>
            ))}
            {form("Новый список", (name) => change(path, "POST", { name }))}
          </section>
          {suggest && ingredient && (
            <section>
              <h2>Минимальный запас</h2>
              <select
                value={ingredient.id}
                onChange={(e) => select(+e.target.value)}
              >
                {catalog.map((i) => (
                  <option key={i.id} value={i.id}>
                    {i.name} · {mins[i.id] ?? 0} {i.unit}
                  </option>
                ))}
              </select>
              <form
                className="inlineForm"
                key={ingredient.id}
                onSubmit={(e) => {
                  e.preventDefault();
                  change("/me/minimums", "PUT", {
                    ingredient: ingredient.id,
                    quantity: Number(new FormData(e.currentTarget).get("q")),
                  });
                }}
              >
                <input
                  name="q"
                  type="number"
                  min="0"
                  step="any"
                  required
                  defaultValue={mins[ingredient.id] || 0}
                />
                <button className="green">Сохранить</button>
              </form>
              <small>
                0 отключает напоминание. При неизвестном остатке уточните
                количество в кладовой.
              </small>
            </section>
          )}
        </div>
        {suggest ? (
          <section>
            <h2>Что докупить</h2>
            <div className="inlineForm">
              <select value={dish} onChange={(e) => choose(+e.target.value)}>
                {dishes.map((d) => (
                  <option key={d.ID} value={d.ID}>
                    {d.Title}
                    {d.ID === 0 && recipe?.cream ? " со сливками" : ""}
                  </option>
                ))}
              </select>
              <select value={n} onChange={(e) => count(+e.target.value)}>
                {Array.from({ length: 12 }, (_, i) => (
                  <option key={i} value={i + 1}>
                    Порций · {i + 1}
                  </option>
                ))}
              </select>
            </div>
            {!list && <p>Создайте список для переноса.</p>}
            {!ideas.length && <p>Нет подтверждённой нехватки.</p>}
            {ideas.map((x) => {
              const exists = list?.items.some((i) => i.suggestion === x.key);
              return (
                <div className="stock" key={x.key}>
                  <span>
                    {x.name} · {x.amount}
                    <small>{x.reason}</small>
                  </span>
                  <button
                    disabled={!list || exists}
                    onClick={() => add(x.name, x.amount, x.key)}
                  >
                    {exists ? "В списке" : "＋ Перенести"}
                  </button>
                </div>
              );
            })}
          </section>
        ) : list ? (
          <section>
            <h2>{list.name}</h2>
            {form("Продукт", add, true)}
            {list.items.map((i) => {
              const url = "/me/shopping-items/" + i.id;
              return (
                <div className="stock" key={i.id}>
                  <label>
                    <input
                      type="checkbox"
                      checked={i.checked}
                      onChange={() =>
                        change(url, "PATCH", {
                          name: i.name,
                          amount: i.amount,
                          checked: !i.checked,
                        })
                      }
                    />{" "}
                    <span
                      style={{
                        textDecoration: i.checked ? "line-through" : "none",
                      }}
                    >
                      {i.name} {i.amount}
                    </span>
                  </label>
                  <div>
                    <button
                      aria-label="Изменить"
                      onClick={() => {
                        const name = prompt("Продукт", i.name);
                        if (name) {
                          const amount = prompt("Количество", i.amount);
                          if (amount !== null)
                            change(url, "PATCH", {
                              name,
                              amount,
                              checked: i.checked,
                            });
                        }
                      }}
                    >
                      ✎
                    </button>
                    <button
                      aria-label="Удалить"
                      onClick={() => change(url, "DELETE")}
                    >
                      ×
                    </button>
                  </div>
                </div>
              );
            })}
            <button
              onClick={() => {
                const name = prompt("Название списка", list.name);
                if (name) change(path + "/" + list.id, "PATCH", { name });
              }}
            >
              Переименовать
            </button>
            <button
              className="red"
              onClick={() =>
                confirm("Удалить список с покупками?") &&
                change(path + "/" + list.id, "DELETE")
              }
            >
              Удалить список
            </button>
          </section>
        ) : (
          <section>Создайте первый список покупок.</section>
        )}
      </div>
    </fieldset>
  );
}
