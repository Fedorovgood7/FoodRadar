import "./style.css";
import type { ReactNode } from "react";

export const metadata = { title: "FoodRadar — Моя кухня" };

export default function Layout({ children }: { children: ReactNode }) {
  return <html lang="ru"><body>{children}</body></html>;
}
