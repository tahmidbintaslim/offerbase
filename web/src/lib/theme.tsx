import { createContext, useContext, useEffect, useState, type ReactNode } from "react";

export type ThemeChoice = "light" | "dark" | "system";
const KEY = "offerbase-theme";

function read(): ThemeChoice {
  try {
    const v = localStorage.getItem(KEY);
    if (v === "light" || v === "dark") return v;
  } catch {
    /* storage blocked: fall back to system */
  }
  return "system";
}

const systemDark = () => typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;

const Ctx = createContext<{ choice: ThemeChoice; set(c: ThemeChoice): void }>({ choice: "system", set() {} });

/** Applies data-theme on <html>; "system" follows the OS and updates live. */
export function ThemeProvider({ children }: { children: ReactNode }) {
  const [choice, setChoice] = useState<ThemeChoice>(read);
  useEffect(() => {
    const apply = () => (document.documentElement.dataset.theme = choice === "system" ? (systemDark() ? "dark" : "light") : choice);
    apply();
    if (choice !== "system" || typeof matchMedia !== "function") return;
    const mq = matchMedia("(prefers-color-scheme: dark)");
    mq.addEventListener("change", apply);
    return () => mq.removeEventListener("change", apply);
  }, [choice]);
  const set = (c: ThemeChoice) => {
    setChoice(c);
    try {
      if (c === "system") localStorage.removeItem(KEY);
      else localStorage.setItem(KEY, c);
    } catch {
      /* storage blocked: theme lasts for this visit only */
    }
  };
  return <Ctx.Provider value={{ choice, set }}>{children}</Ctx.Provider>;
}

export const useTheme = () => useContext(Ctx);
