// The "what gets sent where" line shown before every AI action, plus what's left of today's free allowance.
import type { ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { api, unwrap } from "../api/client";
import { useAiSettings } from "../lib/ai";

export function AiNote({ children }: { children: ReactNode }) {
  const [ai] = useAiSettings();
  const status = useQuery({ queryKey: ["ai-status"], queryFn: () => unwrap(api.GET("/api/ai/status")), retry: false, enabled: ai.provider === "builtin" });
  const s = ai.provider === "builtin" ? status.data : undefined;
  return (
    <p className="mt-3 rounded-xl bg-sunk px-3 py-2 text-xs text-muted">
      {children}
      {s?.builtin_gemini && " If that is at capacity, Google Gemini answers instead; Google's free service may use what you send to improve its products."}
      {s && s.daily_limit > 0 && ` ${Math.max(0, s.daily_limit - s.used_today)} of ${s.daily_limit} free AI actions left today.`}
    </p>
  );
}
