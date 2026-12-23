"use client";
import { Diary, type Meal } from "./Diary";
import { Shopping } from "./Shopping";
import { Barcode } from "./Barcode";
import Recipes from "./Recipes";
import { useState, useEffect, FormEvent } from "react";

export type Product = { id: number; name: string; unit: string };
export type Lot = Product & {
  canonical: string | null;
  custom: string | null;
  ingredient: number;
  quantity: number | null;
  approximate: boolean;
  expires: string | null;
  days: number | null;
};
type User = {
  equipment: string[] | null;
  name: string;
  email: string;
  timezone: string;
};
const lotsPath = "/me/pantry/lots";
export async function api(path: string, method = "GET", data?: object) {
  const response = await fetch("/api/v1" + path, {
    method,
    headers: { "Content-Type": "application/json", "X-FoodRadar": "1" },
    body: JSON.stringify(data),
    cache: "no-store",
  });
  if (!response.ok)
    throw Error((await response.text()).trim() || "Ошибка запроса");
  if (response.status !== 204) return response.json();
}
function expiry(l: Lot) {
  if (l.days === null) return "Без даты";
  if (l.days < 0) return "Срок прошёл · " + l.expires;
  if (!l.days) return "Сегодня";
  if (l.days === 1) return "Завтра";
  return "До " + l.expires?.split("-").reverse().join(".");
}
const urgent = (l: Lot) => l.days !== null && l.days >= 0 && l.days <= 2;
export default function Kitchen({
  items,
  query,
}: {
  items: Product[] | null;
  query: string;
}) {
  const [screen, show] = useState("home"),
    [user, setUser] = useState<User | null>(null);
  const [lots, setLots] = useState<Lot[]>([]),
    [catalog, setCatalog] = useState<Product[]>([]);
  const [editing, edit] = useState<Lot | null>(null),
    [chosen, choose] = useState(0);
  const [error, warn] = useState(""),
    [busy, lock] = useState(false),
    [filter, select] = useState(0);
  const [link, setLink] = useState(0);
  const [measure, setMeasure] = useState("г");
  const [meal, setMeal] = useState<Meal | null>(null),
    [recipe, setRecipe] = useState<{
      id: number;
      servings: number;
      cream: boolean;
    } | null>(null),
    [scanned, scan] = useState("");
  const [repeatAction, setRepeatAction] = useState("resend");
  const [token, setToken] = useState(""),
    [email, setEmail] = useState(""),
    [notice, notify] = useState("");
  const [ready, setReady] = useState(false);
  function go(s: string) {
    show(s);
    notify("");
    warn("");
    select(0);
    window.scrollTo(0, 0);
  }
  async function refresh() {
    const me = await api("/me");
    const list = await api("/me/pantry");
    setUser(me);
    setLots(list);
  }
  useEffect(() => {
    api("/ingredients")
      .then(setCatalog)
      .catch(() => warn("Не удалось загрузить каталог"));
    refresh()
      .catch((e) => {
        if (e.message !== "Войдите в аккаунт")
          warn("Не удалось загрузить профиль");
      })
      .finally(() => setReady(true));
  }, []);
  useEffect(() => {
    function readLink() {
      const link = new URLSearchParams(window.location.hash.slice(1));
      for (const action of ["verify", "reset"]) {
        const value = link.get(action);
        if (value) {
          setToken(value);
          go(action);
          window.history.replaceState(null, "", window.location.pathname);
          return;
        }
      }
    }
    readLink();
    window.addEventListener("hashchange", readLink);
    return () => window.removeEventListener("hashchange", readLink);
  }, []);
  function openLot(l: Lot | null = null, id = 0) {
    scan("");
    edit(l);
    setLink(0);
    setMeasure("г");
    choose(l?.ingredient || id);
    go(user ? "lot" : "login");
  }
  async function run(fn: () => Promise<void>) {
    lock(true);
    warn("");
    try {
      await fn();
    } catch (e) {
      warn(e instanceof Error ? e.message : "Повторите запрос");
    } finally {
      lock(false);
    }
  }
  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = Object.fromEntries(new FormData(e.currentTarget)) as Record<
      string,
      string
    >;
    await run(async () => {
      if (f.email) setEmail(f.email);
      if (["forgot", "resend", "register"].includes(screen)) {
        await api("/auth/" + screen, "POST", f);
        setRepeatAction(screen === "forgot" ? "forgot" : "resend");
        go("sent");
        notify(
          screen === "forgot"
            ? "Если аккаунт существует, придёт ссылка для смены пароля. Она действует 30 минут."
            : "Если адрес ожидает подтверждения, придёт ссылка на 24 часа. Проверьте также папку «Спам».",
        );
        return;
      }
      if (screen === "verify" || screen === "reset") {
        if (screen === "reset" && f.password !== f.confirm)
          throw Error("Пароли не совпадают");
        await api("/auth/" + screen, "POST", { token, password: f.password });
        setToken("");
        if (screen === "reset") reset();
        go("login");
        notify(
          screen === "verify"
            ? "Почта подтверждена. Войдите в аккаунт."
            : "Пароль изменён. Войдите с новым паролем.",
        );
        return;
      }
      if (screen === "lot") {
        await api(
          lotsPath + (editing ? "/" + editing.id : ""),
          editing ? "PATCH" : "POST",
          {
            ingredient: chosen === -1 ? link : chosen || catalog[0]?.id,
            custom: f.custom,
            unit: measure,
            quantity: f.quantity ? Number(f.quantity) : null,
            approximate: !!f.quantity && !!f.approximate,
            expires: f.expires || null,
          },
        );
      } else if (screen === "profile") await api("/me/preferences", "PATCH", f);
      else await api("/auth/" + screen, "POST", f);
      await refresh();
      if (!user && chosen) go("lot");
      else go("pantry");
    });
  }
  const auth = screen === "login" || screen === "register",
    profile = screen === "profile";
  function remove(account: boolean) {
    if (
      !confirm(
        account
          ? "Удалить аккаунт и все партии без возможности восстановления?"
          : "Удалить эту партию?",
      )
    )
      return;
    run(async () => {
      await api(account ? "/me" : lotsPath + "/" + editing?.id, "DELETE");
      if (account) reset();
      else {
        await refresh();
        go("pantry");
      }
    });
  }
  function reset() {
    setUser(null);
    setLots([]);
    edit(null);
    choose(0);
    go("home");
  }
  const unit =
    editing?.unit ||
    (chosen === -1 ? measure : undefined) ||
    catalog.find((x) => x.id === chosen)?.unit ||
    catalog[0]?.unit;
  const visible = lots.filter(
    (l) =>
      [true, urgent(l), l.days === null, l.days !== null && l.days < 0][filter],
  );
  function row(l: Lot) {
    return (
      <button className="stock" key={l.id} onClick={() => openLot(l)}>
        <span>
          <strong>{l.name}</strong>
          <small
            className={
              urgent(l) ? "soon" : l.days !== null && l.days < 0 ? "red" : ""
            }
          >
            {expiry(l)}
          </small>
        </span>
        <span>
          {l.quantity === null
            ? "Не указано"
            : (l.approximate ? "≈ " : "") + l.quantity + " " + l.unit}
          　✎
        </span>
      </button>
    );
  }
  return (
    <>
      <header>
        <nav>
          <button className="brand" onClick={() => go("home")}>
            ◉ FoodRadar
          </button>
          <button
            className={screen === "home" ? "green" : ""}
            onClick={() => go("home")}
          >
            Главная
          </button>
          <button
            className={screen === "pantry" ? "green" : ""}
            disabled={!ready}
            onClick={() => go(user ? "pantry" : "login")}
          >
            Кладовая
          </button>
          <button
            className={screen === "recipes" ? "green" : ""}
            disabled={!ready}
            onClick={() => go("recipes")}
          >
            Рецепты
          </button>
          {["shopping", "diary"].map((s, i) => (
            <button
              key={s}
              className={screen === s ? "green" : ""}
              disabled={!ready}
              onClick={() => {
                setMeal(null);
                setRecipe(null);
                choose(0);
                go(user ? s : "login");
              }}
            >
              {i ? "Дневник" : "Покупки"}
            </button>
          ))}
          <button
            disabled={!ready}
            onClick={() => {
              choose(0);
              go(user ? "profile" : "login");
            }}
          >
            {user ? "Профиль" : "Войти"}
          </button>
        </nav>
      </header>
      <main>
        {error && (
          <p className="red" role="alert">
            {error}
          </p>
        )}
        <fieldset disabled={busy}>
          {user && screen === "shopping" && (
            <Shopping catalog={catalog} lots={lots} recipe={recipe} />
          )}
          {user && screen === "diary" && (
            <Diary timezone={user.timezone} catalog={catalog} initial={meal} />
          )}
          {screen === "recipes" && (
            <Recipes
              record={(m) => {
                setMeal(m);
                go("diary");
              }}
              shop={(id) => {
                setRecipe(id);
                go("shopping");
              }}
              lots={lots}
              catalog={catalog}
              equipment={user?.equipment ?? null}
              signed={!!user}
              save={async (equipment) => {
                await api("/me/equipment", "PUT", { equipment });
                await refresh();
              }}
            />
          )}

          {screen === "home" && (
            <>
              <section className="hero">
                <div>
                  <h1>Что есть дома?</h1>
                  <p>Найдите продукт и добавьте упаковку в свою кладовую.</p>
                  <form className="search">
                    <input
                      name="q"
                      defaultValue={query}
                      aria-label="Продукт"
                      placeholder="Например, молоко"
                    />
                    <button className="green">Найти</button>
                  </form>
                </div>
                <aside />
              </section>
              <div className="title">
                <h2>Каталог продуктов</h2>
                <button onClick={() => openLot(null, -1)}>
                  ＋ Свой продукт
                </button>
              </div>
              {!items ? (
                "Каталог временно недоступен"
              ) : !items.length ? (
                <a href="/">Ничего не найдено · Все продукты</a>
              ) : (
                <div className="products">
                  {items.map((i) => (
                    <button
                      disabled={!ready}
                      key={i.id}
                      onClick={() => openLot(null, i.id)}
                    >
                      {i.name}
                      <span>{i.unit}　＋</span>
                    </button>
                  ))}
                </div>
              )}
            </>
          )}
          {screen === "pantry" && (
            <>
              <div className="title">
                <h1>Кладовая</h1>
                <button className="green" onClick={() => openLot()}>
                  ＋ Добавить
                </button>
              </div>
              <div className="columns">
                <section className="tint">
                  <Barcode
                    accept={(f) => {
                      openLot(null, -1);
                      scan(f.name);
                      setMeasure("г");
                    }}
                  />
                  <h2>Использовать скорее</h2>
                  <button className="green" onClick={() => go("recipes")}>
                    Подобрать блюда →
                  </button>
                  {lots.some(urgent)
                    ? lots.filter(urgent).map(row)
                    : "Нет партий со сроком в ближайшие два дня."}
                </section>
                <section>
                  <div className="tabs">
                    {["Все партии", "До 2 дней", "Без даты", "Срок прошёл"].map(
                      (t, i) => (
                        <button
                          key={t}
                          className={filter === i ? "green" : ""}
                          onClick={() => select(i)}
                        >
                          {t}
                        </button>
                      ),
                    )}
                  </div>
                  {visible.length ? (
                    visible.map(row)
                  ) : (
                    <p>
                      {lots.length
                        ? "В этой группе нет партий"
                        : "Добавьте первую упаковку, чтобы отслеживать остаток и срок."}
                    </p>
                  )}
                </section>
              </div>
            </>
          )}
          {screen === "lot" && (
            <form className="panel" onSubmit={submit}>
              <h2>{editing ? editing.name : "Новая упаковка"}</h2>
              {!editing && (
                <label>
                  Продукт
                  <select
                    required
                    value={chosen || catalog[0]?.id || ""}
                    onChange={(e) => choose(+e.target.value)}
                  >
                    <option value="-1">＋ Своё название</option>
                    {catalog.map((i) => (
                      <option key={i.id} value={i.id}>
                        {i.name}
                      </option>
                    ))}
                  </select>
                </label>
              )}
              {chosen === -1 && !editing && (
                <>
                  <label>
                    Название
                    <input
                      name="custom"
                      required
                      maxLength={100}
                      defaultValue={scanned || query}
                    />
                  </label>
                  <label>
                    Единица
                    <select
                      value={measure}
                      onChange={(e) => {
                        setMeasure(e.target.value);
                        setLink(0);
                      }}
                    >
                      {["г", "мл", "шт."].map((x) => (
                        <option key={x}>{x}</option>
                      ))}
                    </select>
                  </label>
                  <label>
                    Учитывать в рецептах как
                    <select
                      value={link}
                      onChange={(e) => setLink(+e.target.value)}
                    >
                      <option value={0}>Только хранить в кладовой</option>
                      {catalog
                        .filter((i) => i.unit === measure)
                        .map((i) => (
                          <option key={i.id} value={i.id}>
                            {i.name}
                          </option>
                        ))}
                    </select>
                  </label>
                </>
              )}
              {editing?.custom && (
                <p>Для рецептов · {editing.canonical || "без привязки"}</p>
              )}
              <label>
                Остаток, {unit}
                <input
                  type="number"
                  min="0.001"
                  step="any"
                  name="quantity"
                  defaultValue={editing?.quantity ?? ""}
                  placeholder="Количество неизвестно"
                />
              </label>
              <label>
                <input
                  type="checkbox"
                  name="approximate"
                  defaultChecked={editing?.approximate}
                />{" "}
                Примерное количество
              </label>
              <label>
                Годен до
                <input
                  type="date"
                  name="expires"
                  defaultValue={editing?.expires || ""}
                />
              </label>
              <button className="green">Сохранить</button>
              <button type="button" onClick={() => go("pantry")}>
                Отмена
              </button>
              {editing && (
                <button
                  type="button"
                  className="red"
                  onClick={() => remove(false)}
                >
                  Удалить партию
                </button>
              )}
            </form>
          )}
          {notice && (
            <p className="panel tint" role="status">
              {notice}
            </p>
          )}
          {["forgot", "resend", "verify", "reset", "sent"].includes(screen) && (
            <form key={screen} className="panel" onSubmit={submit}>
              <h2>
                {
                  (
                    {
                      forgot: "Восстановление пароля",
                      resend: "Новое письмо",
                      verify: "Подтверждение почты",
                      reset: "Новый пароль",
                      sent: "Проверьте почту",
                    } as Record<string, string>
                  )[screen]
                }
              </h2>
              {["forgot", "resend"].includes(screen) && (
                <label>
                  Почта
                  <input
                    type="email"
                    name="email"
                    autoComplete="email"
                    required
                    defaultValue={email}
                  />
                </label>
              )}
              {screen === "reset" && (
                <>
                  <label>
                    Новый пароль
                    <input
                      type="password"
                      name="password"
                      minLength={10}
                      autoComplete="new-password"
                      required
                      placeholder="От 10 символов"
                    />
                  </label>
                  <label>
                    Повторите пароль
                    <input
                      type="password"
                      name="confirm"
                      minLength={10}
                      autoComplete="new-password"
                      required
                    />
                  </label>
                </>
              )}
              {screen === "verify" && (
                <p>Подтвердите адрес, если вы регистрировались в FoodRadar.</p>
              )}
              {screen !== "sent" && (
                <button className="green">
                  {screen === "verify"
                    ? "Подтвердить почту"
                    : screen === "reset"
                      ? "Изменить пароль"
                      : "Отправить письмо"}
                </button>
              )}
              {["sent", "verify", "reset"].includes(screen) && (
                <button
                  type="button"
                  onClick={() =>
                    go(
                      screen === "reset"
                        ? "forgot"
                        : screen === "sent"
                          ? repeatAction
                          : "resend",
                    )
                  }
                >
                  Запросить новую ссылку
                </button>
              )}
              <button type="button" onClick={() => go("login")}>
                Ко входу
              </button>
            </form>
          )}
          {(auth || profile) && (
            <form className="panel" key={screen} onSubmit={submit}>
              <h2>
                {profile
                  ? "Мой профиль"
                  : screen === "login"
                    ? "Вход в FoodRadar"
                    : "Регистрация"}
              </h2>
              {auth ? (
                <>
                  <label>
                    Почта
                    <input
                      type="email"
                      name="email"
                      autoComplete="email"
                      defaultValue={email}
                      required
                    />
                  </label>
                  <label>
                    Пароль
                    <input
                      type="password"
                      name="password"
                      minLength={10}
                      required
                      placeholder="От 10 символов"
                      autoComplete={
                        screen === "login" ? "current-password" : "new-password"
                      }
                    />
                  </label>
                </>
              ) : (
                <p>{user?.email} · подтверждена</p>
              )}
              {screen !== "login" && (
                <>
                  <label>
                    Имя
                    <input
                      name="name"
                      required
                      maxLength={60}
                      defaultValue={user?.name}
                    />
                  </label>
                  <label>
                    Часовой пояс
                    <select
                      name="timezone"
                      defaultValue={
                        user?.timezone ||
                        Intl.DateTimeFormat().resolvedOptions().timeZone
                      }
                    >
                      {Array.from(
                        new Set([
                          user?.timezone || "UTC",
                          "UTC",
                          Intl.DateTimeFormat().resolvedOptions().timeZone,
                          ...Intl.supportedValuesOf("timeZone"),
                        ]),
                      ).map((z) => (
                        <option key={z}>{z}</option>
                      ))}
                    </select>
                  </label>
                </>
              )}
              <button className="green">
                {profile
                  ? "Сохранить"
                  : screen === "login"
                    ? "Войти"
                    : "Создать аккаунт"}
              </button>
              {screen === "login" && (
                <>
                  <button type="button" onClick={() => go("forgot")}>
                    Забыли пароль?
                  </button>
                  <button type="button" onClick={() => go("resend")}>
                    Отправить подтверждение повторно
                  </button>
                </>
              )}
              {auth ? (
                <button
                  type="button"
                  onClick={() => go(screen === "login" ? "register" : "login")}
                >
                  {screen === "login" ? "Регистрация" : "Уже есть аккаунт"}
                </button>
              ) : (
                <>
                  <button
                    type="button"
                    onClick={() =>
                      run(async () => {
                        await api("/auth/logout", "POST");
                        reset();
                      })
                    }
                  >
                    Выйти
                  </button>
                  <button
                    type="button"
                    className="red"
                    onClick={() => remove(true)}
                  >
                    Удалить аккаунт
                  </button>
                </>
              )}
            </form>
          )}
        </fieldset>
      </main>
    </>
  );
}
