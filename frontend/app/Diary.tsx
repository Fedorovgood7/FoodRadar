"use client";
import { useEffect, useState } from "react";
import { api, type Product } from "./Kitchen";
import { totals } from "./nutrition";
import { Barcode } from "./Barcode";
type Values = (number | null)[];
export type Meal = {
  id?: number;
  day?: string;
  name: string;
  source: string;
  unit: string;
  quantity: number;
  nutrients: Values;
};
type Data = { entries: Meal[]; goals: { day: string; nutrients: Values }[] };
const fields = ["Ккал", "Белки", "Жиры", "Углеводы"],
  empty = [null, null, null, null];
const base = "/me/nutrition/entries";
const manual: Meal = {
  name: "",
  quantity: 1,
  unit: "порц.",
  source: "Вручную",
  nutrients: empty,
};
function shift(day: string, n: number) {
  return new Date(Date.parse(day) + 86400000 * n).toISOString().slice(0, 10);
}
function summary(rows: Meal[], goals?: Values) {
  return fields.map((title, i) => {
    const { sum, known, partial } = totals(rows, i),
      goal = goals?.[i],
      unit = i ? " г" : " ккал";
    return (
      <div key={title}>
        <div className="title">
          <b>{title}</b>
          <span>
            {known ? sum : "—"}
            {goal ? " / " + goal : ""}
            {unit}
          </span>
        </div>
        {goal && (
          <div className="progress">
            <div
              style={{
                width: Math.min(100, (100 * sum) / goal) + "%",
                background: ["#24553e", "#839941", "#df984c", "#839dbe"][i],
              }}
            />
          </div>
        )}
        <small>
          {partial
            ? "Неполные данные"
            : !rows.length
              ? "Нет записей"
              : goal
                ? (sum > goal ? "Сверх цели " : "Осталось ") +
                  Math.abs(+(goal - sum).toFixed(2)) +
                  unit
                : ""}
        </small>
      </div>
    );
  });
}
export function Diary({
  timezone,
  catalog,
  initial,
}: {
  timezone: string;
  catalog: Product[];
  initial: Meal | null;
}) {
  const today = new Intl.DateTimeFormat("sv-SE", { timeZone: timezone }).format(
    new Date(),
  );
  const [day, setDay] = useState(today),
    [from, start] = useState(shift(today, -6)),
    [to, end] = useState(today);
  const [history, period] = useState(false),
    [data, store] = useState<Data>(),
    [meal, edit] = useState<Meal | null>(initial),
    [goal, goals] = useState(false);
  const [error, warn] = useState(""),
    [busy, lock] = useState(false),
    [version, reload] = useState(0);
  useEffect(() => {
    let live = true;
    store(undefined);
    warn("");
    api(
      base + "?from=" + (history ? from : day) + "&to=" + (history ? to : day),
    )
      .then((d) => {
        if (live) store(d);
      })
      .catch((e) => {
        if (live) warn(e.message);
      });
    return () => {
      live = false;
    };
  }, [day, from, to, history, version]);
  async function save(url: string, method: string, payload?: object) {
    lock(true);
    warn("");
    try {
      await api(url, method, payload);
      edit(null);
      goals(false);
      reload((v) => v + 1);
    } catch (e) {
      warn((e as Error).message);
    } finally {
      lock(false);
    }
  }
  const rows = data?.entries || [],
    target = data?.goals[0]?.nutrients || empty;
  function change(d: string) {
    if (!d) return;
    setDay(d);
    edit(null);
    goals(false);
    period(false);
  }
  const days = [...new Set(rows.map((x) => x.day!))].reverse();
  return (
    <fieldset disabled={busy}>
      <div className="title">
        <h1>Дневник питания</h1>
        <button
          className="green"
          onClick={() => {
            period(!history);
            edit(null);
            goals(false);
          }}
        >
          {history ? "К дневнику" : "История"}
        </button>
      </div>
      {error && <p role="alert">{error}</p>}
      {history ? (
        <>
          <div className="inlineForm">
            <label>
              С
              <input
                type="date"
                value={from}
                onChange={(e) => e.target.value && start(e.target.value)}
              />
            </label>
            <label>
              По
              <input
                type="date"
                value={to}
                onChange={(e) => e.target.value && end(e.target.value)}
              />
            </label>
          </div>
          <div className="columns">
            <section className="stack">
              <h2>Сумма за период</h2>
              {summary(rows)}
            </section>
            <section>
              <h2>Дни с записями · {days.length}</h2>
              {days.map((d) => (
                <button className="stock" key={d} onClick={() => change(d)}>
                  {d}
                  <small>
                    {rows.filter((r) => r.day === d).length} записей →
                  </small>
                </button>
              ))}
            </section>
          </div>
        </>
      ) : (
        <>
          <div className="columns">
            <div className="stack">
              <section className="stack">
                <div className="inlineForm">
                  <button onClick={() => change(shift(day, -1))}>←</button>
                  <input
                    type="date"
                    value={day}
                    onChange={(e) => change(e.target.value)}
                  />
                  <button onClick={() => change(shift(day, 1))}>→</button>
                </div>
                <small>
                  {timezone} ·{" "}
                  <button onClick={() => change(today)}>Сегодня</button>
                </small>
                {summary(rows, target)}
                <button
                  className="green"
                  disabled={!data}
                  onClick={() => {
                    goals(true);
                    edit(null);
                  }}
                >
                  Мои цели
                </button>
              </section>
            </div>
            <div className="stack">
              {goal || meal ? (
                <>
                  {meal && !meal.id && (
                    <Barcode
                      accept={(x) =>
                        edit({
                          name: x.name,
                          quantity: 100,
                          unit: "г",
                          source: "Open Food Facts · " + x.code,
                          nutrients: x.nutrients,
                        })
                      }
                    />
                  )}
                  <form
                    className="panel planner"
                    key={goal ? "goal" : meal?.source + ":" + meal?.name}
                    onSubmit={(e) => {
                      e.preventDefault();
                      const f = new FormData(e.currentTarget);
                      const nutrients = fields.map((k) =>
                        f.get(k) === "" ? null : Number(f.get(k)),
                      );
                      if (goal)
                        save("/me/nutrition/goals", "PUT", { day, nutrients });
                      else if (meal)
                        save(
                          base + (meal.id ? "/" + meal.id : ""),
                          meal.id ? "PATCH" : "POST",
                          {
                            day,
                            nutrients,
                            name: f.get("name"),
                            quantity: Number(f.get("quantity")),
                            unit: f.get("unit"),
                            source: meal.source,
                          },
                        );
                    }}
                  >
                    <h2>{goal ? "Цели с " + day : "Запись за " + day}</h2>
                    {meal && (
                      <>
                        <label>
                          Продукт или блюдо
                          <input
                            name="name"
                            required
                            maxLength={200}
                            defaultValue={meal.name}
                            list="catalogNames"
                          />
                        </label>
                        <datalist id="catalogNames">
                          {catalog.map((i) => (
                            <option key={i.id} value={i.name} />
                          ))}
                        </datalist>
                        <div className="inlineForm">
                          <label>
                            Съедено
                            <input
                              type="number"
                              min="0.001"
                              step="any"
                              name="quantity"
                              required
                              defaultValue={meal.quantity}
                            />
                          </label>
                          <label>
                            Единица
                            <select
                              name="unit"
                              value={meal.unit}
                              onChange={(e) =>
                                edit({ ...meal, unit: e.target.value })
                              }
                            >
                              {["порц.", "г", "мл", "шт."].map((u) => (
                                <option key={u}>{u}</option>
                              ))}
                            </select>
                          </label>
                        </div>
                        <p>
                          КБЖУ на{" "}
                          {["г", "мл"].includes(meal.unit) ? "100" : "1"}{" "}
                          {meal.unit} · {meal.source}
                        </p>
                        <small>
                          Сверьте единицу и значения. Неизвестные поля оставьте
                          пустыми.
                        </small>
                      </>
                    )}
                    <div className="metrics">
                      {fields.map((k, i) => (
                        <label key={k}>
                          {k}
                          {i ? ", г" : ""}
                          <input
                            type="number"
                            min={goal ? 0.01 : 0}
                            step="any"
                            name={k}
                            required={goal && i > 0}
                            defaultValue={
                              (goal ? target : meal!.nutrients)[i] ?? ""
                            }
                          />
                        </label>
                      ))}
                    </div>
                    <button className="green" disabled={!data}>
                      Сохранить
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        edit(null);
                        goals(false);
                      }}
                    >
                      Отмена
                    </button>
                    {meal?.id && (
                      <button
                        type="button"
                        className="red"
                        onClick={() =>
                          confirm("Удалить запись?") &&
                          save(base + "/" + meal.id, "DELETE")
                        }
                      >
                        Удалить запись
                      </button>
                    )}
                  </form>
                </>
              ) : (
                <section>
                  <div className="title">
                    <h2>Приёмы пищи</h2>
                    <button className="green" onClick={() => edit(manual)}>
                      ＋ Запись
                    </button>
                  </div>
                  {!rows.length && <p>За этот день записей пока нет.</p>}
                  {rows.map((m) => (
                    <button
                      className="stock"
                      key={m.id}
                      onClick={() => edit(m)}
                    >
                      <span>
                        {m.name}
                        <small>
                          {m.quantity} {m.unit} · {m.source}
                        </small>
                      </span>
                      <span>
                        {m.nutrients[0] === null
                          ? "—"
                          : totals([m], 0).sum + " ккал"}
                        　✎
                      </span>
                    </button>
                  ))}
                </section>
              )}
            </div>
          </div>
        </>
      )}
    </fieldset>
  );
}
