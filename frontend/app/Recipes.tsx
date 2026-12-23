"use client";
import { useEffect, useState } from "react";
import { api, type Lot, type Product } from "./Kitchen";
type Dish = {
  Image: string;
  Grid: number;
  Tile: number;
  Source: string;
  URL: string;
  Quality: string;
  NutritionSource: string;
  ToolMode: string;
  ID: number;
  Title: string;
  Description: string;
  Prep: number;
  Cook: number;
  Nutrition: number[] | null;
  Parts: {
    Name: string;
    Amount: number;
    Unit: string;
    Weight: number;
    Note: string;
  }[];
  Tools: string[] | null;
  Steps: string[];
  Group: string;
  ToolNote: string;
  Soon: string[] | null;
  Score: number | null;
};
type Props = {
  record: (m: import("./Diary").Meal) => void;
  shop: (selection: { id: number; servings: number; cream: boolean }) => void;

  lots: Lot[];
  catalog: Product[];
  equipment: string[] | null;
  signed: boolean;
  save: (tools: string[]) => Promise<void>;
};
function picture(d: Dish) {
  return (
    <div
      className="dishPhoto"
      role="img"
      aria-label={d.Title}
      style={{
        backgroundImage: "url(/" + d.Image + ")",
        backgroundSize: d.Grid * 100 + "% " + d.Grid * 100 + "%",
        backgroundPosition:
          ((d.Tile % d.Grid) * 100) / Math.max(1, d.Grid - 1) +
          "% " +
          (Math.floor(d.Tile / d.Grid) * 100) / Math.max(1, d.Grid - 1) +
          "%",
      }}
    />
  );
}
export default function Recipes({
  record,
  shop,
  lots,
  catalog,
  equipment,
  signed,
  save,
}: Props) {
  const [cream, setCream] = useState(false);
  const [devices, setDevices] = useState<string[]>([]),
    [tools, setTools] = useState(equipment);
  const [editing, edit] = useState(false),
    [draft, setDraft] = useState(equipment || []);
  const [guest, setGuest] = useState<Product[]>([]),
    [portions, count] = useState(1);
  const [list, setList] = useState<Dish[]>([]),
    [id, open] = useState<number | null>(null);
  const [query, search] = useState(""),
    [filter, select] = useState(0),
    [error, warn] = useState("");
  const [pending, wait] = useState(false);
  useEffect(() => {
    api("/equipment")
      .then(setDevices)
      .catch(() => warn("Проверьте подключение к API"));
  }, []);
  useEffect(() => {
    let live = true;

    api("/recipes/match", "POST", {
      lots: signed
        ? lots
        : guest.map((i) => ({ canonical: i.name, unit: i.unit })),
      equipment: tools,
      servings: portions,
      cream,
    })
      .then((items) => {
        if (live) {
          setList(items);
          warn("");
        }
      })
      .catch(() => {
        if (live) {
          setList([]);
          warn("Не удалось подобрать блюда");
        }
      });
    return () => {
      live = false;
    };
  }, [lots, tools, portions, guest, signed, cream]);
  const dish = list.find((d) => d.ID === id);
  const results = list.filter(
    (d) =>
      [
        true,
        d.Group === "Можно приготовить сейчас",
        d.Group === "Почти всё есть",
        d.Soon?.length &&
          !d.ToolNote &&
          ["Можно приготовить сейчас", "Почти всё есть"].includes(d.Group),
        d.Prep + d.Cook <= 15,
      ][filter] &&
      [d.Title, ...d.Parts.map((p) => p.Name)]
        .join(" ")
        .toLowerCase()
        .includes(query.toLowerCase().trim()),
  );
  const stepper = (
    <div className="portions">
      Порции{" "}
      <button disabled={portions <= 1} onClick={() => count(portions - 1)}>
        −
      </button>
      <b>{portions}</b>
      <button disabled={portions >= 12} onClick={() => count(portions + 1)}>
        ＋
      </button>
    </div>
  );
  function change(n: number | null) {
    open(n);
    window.scrollTo(0, 0);
  }
  return (
    <>
      <div className="title">
        {id === null ? (
          <h1>Рецепты</h1>
        ) : (
          <button onClick={() => change(null)}>← Все рецепты</button>
        )}
        <button
          className="green"
          onClick={() => {
            setDraft(tools || []);
            edit(!editing);
          }}
        >
          Моя техника · {tools?.length ?? "настроить"}
        </button>
      </div>
      {error && (
        <p className="red" role="alert">
          {error}
        </p>
      )}
      {editing && (
        <section className="deviceBox">
          <h2>Что есть на кухне?</h2>
          <p>
            Отметьте доступную технику. Если ничего нет, сохраните пустой
            список.
          </p>
          <div className="tools">
            {devices.map((t) => (
              <label key={t}>
                <input
                  type="checkbox"
                  checked={draft.includes(t)}
                  onChange={(e) =>
                    setDraft(
                      e.target.checked
                        ? [...draft, t]
                        : draft.filter((x) => x !== t),
                    )
                  }
                />{" "}
                {t}
              </label>
            ))}
          </div>
          <button
            className="green"
            disabled={pending || !devices.length}
            onClick={async () => {
              wait(true);
              try {
                if (signed) await save(draft);
                setTools(draft);
                edit(false);
              } catch {
                warn("Не удалось сохранить технику");
              } finally {
                wait(false);
              }
            }}
          >
            {signed ? "Сохранить" : "Применить"}
          </button>
          <button onClick={() => edit(false)}>Отмена</button>
        </section>
      )}
      {id === null ? (
        <>
          {!signed && (
            <details className="deviceBox">
              <summary>Выбрать продукты без входа · {guest.length}</summary>
              <p>Выбор временный. Для точных остатков войдите в аккаунт.</p>
              <div className="tools">
                {catalog.map((i) => (
                  <label key={i.id}>
                    <input
                      type="checkbox"
                      checked={guest.includes(i)}
                      onChange={(e) =>
                        setGuest(
                          e.target.checked
                            ? [...guest, i]
                            : guest.filter((x) => x !== i),
                        )
                      }
                    />{" "}
                    {i.name}
                  </label>
                ))}
              </div>
            </details>
          )}
          <div className="searchBar">
            <input
              placeholder="Найти блюдо или ингредиент"
              aria-label="Поиск рецептов"
              value={query}
              onChange={(e) => search(e.target.value)}
            />
            {stepper}
          </div>
          <div className="tabs">
            {[
              "Все блюда",
              "Всё есть",
              "Почти всё есть",
              "Использовать скорее",
              "До 15 минут",
            ].map((f, i) => (
              <button
                key={f}
                className={i === filter ? "green" : ""}
                onClick={() => select(i)}
              >
                {f}
              </button>
            ))}
          </div>
          <div className="dishGrid">
            {results.map((d) => (
              <button
                className="dishCard"
                key={d.ID}
                onClick={() => change(d.ID)}
              >
                {picture(d)}
                <div>
                  <span className="badge">{d.Group}</span>
                  <h2>{d.Title}</h2>
                  <small>
                    {d.Prep + d.Cook} мин ·{" "}
                    {d.Nutrition
                      ? d.Nutrition[0] + " ккал на порцию"
                      : d.ID === 0 && cream
                        ? "со сливками"
                        : "КБЖУ неизвестны"}
                  </small>
                  <p>
                    {d.Parts.filter((p) => p.Weight && p.Note !== "Есть")
                      .map((p) => p.Name + " · " + p.Note)
                      .slice(0, 2)
                      .join(" / ") ||
                      d.ToolNote ||
                      "Все продукты есть"}
                  </p>
                  {d.Soon && (
                    <small className="soon">
                      Скоро истекает срок · {d.Soon.join(", ")}
                    </small>
                  )}
                </div>
              </button>
            ))}
          </div>
          {!!list.length && !results.length && (
            <p>
              Нет подходящих блюд.{" "}
              <button
                onClick={() => {
                  select(0);
                  search("");
                }}
              >
                Сбросить фильтры
              </button>
            </p>
          )}
        </>
      ) : (
        dish && (
          <>
            <section className="hero detail">
              {picture(dish)}
              <div>
                <span className="badge">{dish.Group}</span>
                <h1>{dish.Title}</h1>
                <p>{dish.Description}</p>
                <b>
                  Подготовка {dish.Prep} мин · Готовка {dish.Cook} мин
                </b>
                <p>
                  {dish.Tools?.join(
                    dish.ToolMode === "all" ? " и " : " или ",
                  ) || "Без техники"}{" "}
                  {dish.ToolNote && "· " + dish.ToolNote}
                </p>
                <small>
                  На порцию ·{" "}
                  {dish.Nutrition ? dish.NutritionSource : dish.Source}
                </small>
                <strong>
                  {!dish.Nutrition
                    ? "КБЖУ неизвестны"
                    : dish.Nutrition.map(
                        (v, i) =>
                          ["", "Б ", "Ж ", "У "][i] + v + (i ? " г" : " ккал"),
                      ).join(" · ")}
                </strong>
                {signed && (
                  <div className="inlineForm">
                    <button
                      className="green"
                      onClick={() =>
                        record({
                          name:
                            dish.Title +
                            (dish.ID === 0 && cream ? " со сливками" : ""),
                          quantity: 1,
                          unit: "порц.",
                          source: dish.Nutrition
                            ? dish.NutritionSource
                            : dish.Source,
                          nutrients: dish.Nutrition || [null, null, null, null],
                        })
                      }
                    >
                      В дневник
                    </button>
                    <button
                      onClick={() =>
                        shop({
                          id: dish.ID,
                          servings: portions,
                          cream: dish.ID === 0 && cream,
                        })
                      }
                    >
                      Что докупить?
                    </button>
                  </div>
                )}
              </div>
            </section>
            <div className="columns">
              <section>
                <h2>Ингредиенты</h2>
                {dish.ID === 0 && (
                  <label className="block mb-4">
                    <input
                      type="checkbox"
                      checked={cream}
                      onChange={(e) => setCream(e.target.checked)}
                    />{" "}
                    Заменить молоко сливками
                  </label>
                )}
                {stepper}
                {dish.Score !== null && (
                  <p>Совпадение по продуктам · {dish.Score}%</p>
                )}
                {dish.Parts.map((p) => (
                  <div key={p.Name} className="stock">
                    <span>
                      <b>{p.Name}</b>
                      <small>
                        {
                          [
                            "По желанию",
                            "Дополнение",
                            "Дополнение",
                            "Важный",
                            "",
                            "Основной",
                          ][p.Weight]
                        }
                      </small>
                    </span>
                    <span>
                      {p.Amount} {p.Unit}
                      <small className={p.Note === "Есть" ? "" : "soon"}>
                        {p.Note}
                      </small>
                    </span>
                  </div>
                ))}
              </section>
              <section>
                <h2>Как приготовить</h2>
                {dish.Steps.map((s, i) => (
                  <p key={i}>
                    <b className="badge">{i + 1}</b>　{s}
                  </p>
                ))}
                <small>
                  Источник ·{" "}
                  <a
                    href={dish.URL}
                    target="_blank"
                    rel="noreferrer"
                    className="underline"
                  >
                    {dish.Source}
                  </a>{" "}
                  · {dish.Quality}
                </small>
              </section>
            </div>
          </>
        )
      )}
    </>
  );
}
