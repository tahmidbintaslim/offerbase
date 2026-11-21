// AI provider choice (ADR-0008). Kept in this browser only: BYO keys are never stored by the server.
import { useCallback, useSyncExternalStore } from "react";

export type AiProvider = "builtin" | "anthropic" | "openai" | "off";
export type AiSettings = { provider: AiProvider; key: string; baseUrl: string; model: string };

/** OpenAI-compatible endpoints a hosted server accepts (mirrors the server allowlist). */
export const OPENAI_BASES: [string, string][] = [
  ["https://api.openai.com/v1", "OpenAI"],
  ["https://openrouter.ai/api/v1", "OpenRouter"],
  ["https://api.groq.com/openai/v1", "Groq"],
  ["https://api.together.xyz/v1", "Together"],
  ["https://api.mistral.ai/v1", "Mistral"],
];

const STORAGE = "offerbase-ai";
const DEFAULTS: AiSettings = { provider: "builtin", key: "", baseUrl: OPENAI_BASES[0][0], model: "" };
const listeners = new Set<() => void>();
let cache: AiSettings | null = null;

function read(): AiSettings {
  if (cache) return cache;
  try {
    cache = { ...DEFAULTS, ...JSON.parse(localStorage.getItem(STORAGE) ?? "{}") };
  } catch {
    cache = DEFAULTS; // private mode or bad JSON: defaults still work
  }
  return cache!;
}

export function saveAiSettings(next: AiSettings) {
  cache = next;
  try {
    localStorage.setItem(STORAGE, JSON.stringify(next));
  } catch {
    // storage blocked: the choice lasts for this tab only
  }
  listeners.forEach((l) => l());
}

export function useAiSettings(): [AiSettings, (s: AiSettings) => void] {
  const subscribe = useCallback((l: () => void) => (listeners.add(l), () => listeners.delete(l)), []);
  return [useSyncExternalStore(subscribe, read, read), saveAiSettings];
}

/** Who receives the data, in words shown before every AI action. */
export function providerName(s: AiSettings): string {
  if (s.provider === "builtin") return "Offerbase free AI (an open model run by Cloudflare Workers AI)";
  if (s.provider === "anthropic") return "Anthropic, using your key";
  if (s.provider === "openai") return `${OPENAI_BASES.find(([u]) => u === s.baseUrl)?.[1] ?? s.baseUrl}, using your key`;
  return "nobody (AI is off)";
}

export function aiHeaders(s: AiSettings): Record<string, string> {
  const h: Record<string, string> = { "X-AI-Provider": s.provider };
  if (s.provider !== "builtin") h["X-AI-Key"] = s.key;
  if (s.provider === "openai") h["X-AI-Base-URL"] = s.baseUrl;
  if (s.model && s.provider !== "builtin") h["X-AI-Model"] = s.model;
  return h;
}
