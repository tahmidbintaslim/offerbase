// A stand-in OpenAI-compatible API for e2e: answers from the prompt it receives, so the real server's
// provider plumbing, grounding, storage and export all run. One invented line per answer must be dropped.
import { createServer, type Server } from "node:http";

const UUID = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/;

function answer(system: string, user: string): unknown {
  const ev = user.split("\n").filter((l) => UUID.test(l) && l.includes(" | ")).map((l) => l.split(" | "));
  const lines = user.split("\n").map((l) => l.trim()).filter((l) => l.length > 30);
  if (system.startsWith("You compare a job description"))
    return { requirements: [{ text: "Build APIs", must_have: true, evidence_ids: [ev[0][0]] }, { text: "Kubernetes", must_have: false, evidence_ids: ["00000000-0000-4000-8000-000000000000"] }] };
  if (system.startsWith("You check claimed"))
    return { verdicts: user.includes("1. Requirement: Build APIs\n   Evidence: Cut p95 latency 40%.") ? [{ pair: 1, supported: true }] : [] };
  if (system.startsWith("You tailor"))
    return { summary: "", experience: [{ role_evidence_id: "", bullets: [{ text: ev[0][2], evidence_ids: [ev[0][0]] }, { text: "Founded Stripe in 2010", evidence_ids: [ev[0][0]] }] }], skills: [], education_evidence_ids: [] };
  if (system.startsWith("You turn a candidate's resume"))
    return { items: [{ kind: "achievement", title: lines.find((l) => l.startsWith("Led the migration")), body: "" }, { kind: "achievement", title: "Founded SpaceX in 2002", body: "" }] };
  if (system.startsWith("You write a short"))
    return { paragraphs: [{ text: "I'd love to bring my backend work to this team.", evidence_ids: [] }, { text: ev[0][2], evidence_ids: [ev[0][0]] }, { text: "I tripled revenue at Initech in 2019.", evidence_ids: [ev[0][0]] }] };
  if (system.startsWith("You prepare a candidate"))
    return { questions: [{ question: "Tell us about a performance problem you fixed.", why: "The role owns latency.", evidence_ids: [ev[0][0]] }, { question: "How do you run on-call?", why: "They run production.", evidence_ids: [] }] };
  if (system.startsWith("You are an editor")) {
    const original = lines.find((l) => l.startsWith("Led the migration"));
    return { suggestions: [{ kind: "verb", original, suggestion: "Migrated 12 services from Python to Go with zero downtime, alongside four engineers.", reason: "Lead with the result." }, { kind: "quantify", original, suggestion: "Add that it saved 300 hours", reason: "Invented number" }] };
  }
  return {};
}

export function startFakeAi(port: number): Promise<Server> {
  const srv = createServer((req, res) => {
    let body = "";
    req.on("data", (c) => (body += c));
    req.on("end", () => {
      const { messages } = JSON.parse(body || "{}") as { messages: { role: string; content: string }[] };
      const content = JSON.stringify(answer(messages[0].content, messages[1].content));
      res.setHeader("Content-Type", "application/json");
      res.end(JSON.stringify({ choices: [{ message: { role: "assistant", content } }], model: "fake-e2e" }));
    });
  });
  return new Promise((ok) => srv.listen(port, () => ok(srv)));
}
