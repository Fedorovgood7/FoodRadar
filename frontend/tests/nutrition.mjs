import test from "node:test";
import assert from "node:assert/strict";
import { totals } from "../app/nutrition.ts";
const rows = [
  { unit: "порц.", quantity: 1.5, nutrients: [null, 12, null, 0] },
  { unit: "г", quantity: 50, nutrients: [null, 4, 8, 0] },
  { unit: "мл", quantity: 200, nutrients: [null, 3, 2, 0] },
];
test("Дробные порции и значения на 100 г и 100 мл", () => {
  assert.deepEqual(totals(rows, 1), { sum: 26, known: 3, partial: false });
});
test("Отличаем ноль, неполные и неизвестные значения", () => {
  assert.deepEqual(totals(rows, 0), { sum: 0, known: 0, partial: true });
  assert.deepEqual(totals(rows, 2), { sum: 8, known: 2, partial: true });
  assert.deepEqual(totals(rows, 3), { sum: 0, known: 3, partial: false });
});
