"use client";
import { useEffect, useRef, useState } from "react";
import { api } from "./Kitchen";
export type Food = {
  name: string;
  brand: string;
  code: string;
  nutrients: (number | null)[];
  basis: string;
};
type Detector = new () => {
  detect: (el: HTMLVideoElement) => Promise<{ rawValue: string }[]>;
};
export function Barcode({ accept }: { accept: (food: Food) => void }) {
  const [code, set] = useState(""),
    [result, show] = useState<Food>(),
    [error, warn] = useState(""),
    [busy, wait] = useState(false);
  const video = useRef<HTMLVideoElement>(null);
  const [camera, start] = useState(false);
  async function search(value: string) {
    wait(true);
    warn("");
    show(undefined);
    try {
      show(await api("/products/barcode/" + encodeURIComponent(value.trim())));
    } catch (e) {
      warn((e as Error).message);
    } finally {
      wait(false);
    }
  }
  useEffect(() => {
    if (!camera) return;
    let live = true,
      stream: MediaStream | undefined;
    async function scan() {
      try {
        const Reader = (window as Window & { BarcodeDetector?: Detector })
          .BarcodeDetector;
        if (!Reader) throw Error();
        const reader = new Reader();
        stream = await navigator.mediaDevices.getUserMedia({
          video: { facingMode: { ideal: "environment" } },
        });
        if (!live) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        const el = video.current!;
        el.srcObject = stream;
        await el.play();
        while (live) {
          const data = await reader.detect(el);
          const value = data.find((x) =>
            /^(\d{8}|\d{12,14})$/.test(x.rawValue),
          )?.rawValue;
          if (live && value) {
            set(value);
            start(false);
            void search(value);
            break;
          }
          await new Promise((r) => setTimeout(r, 300));
        }
      } catch {
        if (live) {
          warn("Камера или сканер недоступны. Введите цифры вручную.");
          start(false);
        }
      }
    }
    void scan();
    return () => {
      live = false;
      stream?.getTracks().forEach((t) => t.stop());
    };
  }, [camera]);
  return (
    <section className="scan">
      <h2>По штрихкоду</h2>
      <form
        className="search"
        onSubmit={(e) => {
          e.preventDefault();
          void search(code);
        }}
      >
        <input
          required
          inputMode="numeric"
          pattern="[0-9]{8}|[0-9]{12,14}"
          placeholder="8, 12, 13 или 14 цифр"
          value={code}
          onChange={(e) => {
            set(e.target.value);
            show(undefined);
          }}
        />
        <button className="green" disabled={busy || camera}>
          {busy ? "Ищем…" : "Найти"}
        </button>
      </form>
      <button type="button" disabled={busy} onClick={() => start(!camera)}>
        {camera ? "Выключить" : "Камера"}
      </button>
      {camera && <video muted playsInline ref={video} />}
      {error && <p role="alert">{error}</p>}
      {result && (
        <div>
          <b>
            {result.name} · {result.brand}
          </b>
          <p>
            Ккал / Б / Ж / У на 100 г или мл ·{" "}
            {result.nutrients.map((v) => v ?? "—").join(" / ")}
          </p>
          <button className="green" onClick={() => accept(result)}>
            Выбрать товар
          </button>
        </div>
      )}
      <small>
        Код отправляется в{" "}
        <a
          href="https://world.openfoodfacts.org/"
          target="_blank"
          rel="noreferrer"
        >
          Open Food Facts
        </a>{" "}
        · ODbL. Сверьте данные с упаковкой.
      </small>
    </section>
  );
}
