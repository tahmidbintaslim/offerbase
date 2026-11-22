// Settings → AI: free built-in model by default, any user can bring their own key (ADR-0008).
import { useQuery } from "@tanstack/react-query";
import { api, unwrap } from "../api/client";
import { Field, Select } from "../components/Field";
import { OPENAI_BASES, useAiSettings, type AiProvider } from "../lib/ai";

const CHOICES: [AiProvider, string, string][] = [
  ["builtin", "Offerbase free AI", "An open model on Cloudflare Workers AI. Free, with a daily limit."],
  ["anthropic", "Your Anthropic key", "Claude models, billed to your Anthropic account."],
  ["openai", "Your OpenAI-compatible key", "OpenAI, OpenRouter, Groq, Together or Mistral."],
  ["off", "Off", "Hide AI features."],
];

export function AiSettings() {
  const [ai, save] = useAiSettings();
  const status = useQuery({ queryKey: ["ai-status"], queryFn: () => unwrap(api.GET("/api/ai/status")), retry: false });
  const set = (patch: Partial<typeof ai>) => save({ ...ai, ...patch });
  const s = status.data;

  return (
    <section className="card flex flex-col gap-4 p-5" aria-labelledby="ai-h">
      <div>
        <h2 id="ai-h" className="text-lg font-extrabold">AI</h2>
        <p className="text-muted">AI only uses evidence you've verified, and every AI action tells you who receives your data before you click.</p>
      </div>
      <fieldset className="flex flex-col gap-2">
        <legend className="label mb-1">Provider</legend>
        {CHOICES.map(([value, label, hint]) => (
          <label key={value} className="flex cursor-pointer items-start gap-3 rounded-xl border border-line p-3 has-[:checked]:border-brand has-[:checked]:bg-brand-soft">
            <input type="radio" name="ai-provider" className="mt-1 size-4 accent-(--color-brand)" checked={ai.provider === value} onChange={() => set({ provider: value })} />
            <span>
              <span className="font-semibold">{label}</span>
              <span className="block text-sm text-muted">
                {value === "builtin" && s
                  ? s.builtin_available
                    ? `${hint}${s.builtin_gemini ? " When that is at capacity, Google Gemini answers instead; Google's free service may use what you send to improve its products." : ""} Used ${s.used_today} of ${s.daily_limit} today.`
                    : "Not set up on this server. Use your own key instead."
                  : hint}
              </span>
            </span>
          </label>
        ))}
      </fieldset>

      {(ai.provider === "anthropic" || ai.provider === "openai") && (
        <div className="grid gap-4 sm:grid-cols-2 [&>*]:min-w-0">
          {ai.provider === "openai" && (
            <Select label="Service" value={OPENAI_BASES.some(([u]) => u === ai.baseUrl) ? ai.baseUrl : "custom"} onChange={(e) => set({ baseUrl: e.target.value === "custom" ? "" : e.target.value })}>
              {OPENAI_BASES.map(([url, name]) => (
                <option key={url} value={url}>
                  {name}
                </option>
              ))}
              {s?.custom_base_url_allowed && <option value="custom">Custom URL (self-hosted)</option>}
            </Select>
          )}
          {ai.provider === "openai" && s?.custom_base_url_allowed && !OPENAI_BASES.some(([u]) => u === ai.baseUrl) && (
            <Field label="Base URL" type="url" placeholder="http://localhost:11434/v1" value={ai.baseUrl} onChange={(e) => set({ baseUrl: e.target.value })} />
          )}
          <Field
            label="API key"
            type="password"
            autoComplete="off"
            value={ai.key}
            onChange={(e) => set({ key: e.target.value.trim() })}
            hint="Stored only in this browser. Offerbase passes it to the provider for each request and never saves it."
          />
          <Field label="Model (optional)" placeholder={ai.provider === "anthropic" ? "claude-haiku-4-5" : "gpt-4o-mini"} value={ai.model} onChange={(e) => set({ model: e.target.value.trim() })} />
        </div>
      )}
    </section>
  );
}
