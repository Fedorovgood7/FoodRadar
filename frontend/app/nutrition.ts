export function totals(
  rows: { nutrients: (number | null)[]; quantity: number; unit: string }[],
  i: number,
) {
  let sum = 0,
    known = 0;
  for (const m of rows) {
    const value = m.nutrients[i];
    if (value !== null) {
      sum +=
        (value * m.quantity) /
        (m.unit === "порц." || m.unit === "шт." ? 1 : 100);
      known++;
    }
  }
  return { sum: +sum.toFixed(2), known, partial: known < rows.length };
}
