/** FAQ content shared by the landing teaser and /faq. Keep answers true to what ships today. */
export const FAQS: [string, string][] = [
  ["Is Offerbase really free?", "Yes. Tracking, notes, evidence, export, self-hosting and a daily allowance of free AI are free, with no job limit. Bringing your own AI key is free for everyone too. A paid plan may come later for higher AI limits; the free features stay free."],
  ["Does Offerbase apply to jobs for me?", "No, on purpose. Auto-apply bots spam employers, break job-site rules and get accounts banned. Offerbase helps you prepare each application well; you stay the one who clicks submit."],
  ["Who can see my data?", "Only you. We don't sell data, show ads, or give recruiters or employers any access. You can download everything or delete your account at any time."],
  ["How does the AI work?", "Offerbase includes a free AI (an open model run on Cloudflare Workers AI) with a daily limit. When that is at capacity, Google Gemini's free service answers instead, and Google may use what is sent to improve its products; the app says so before each action. Anyone can switch to their own Anthropic or OpenAI-compatible key in Settings, or connect Claude through our MCP server. It only uses facts you've marked as verified, and before each AI action it tells you who will receive your data."],
  ["Can I use it on my phone?", "Yes. The web app works on any phone and can be installed to your home screen. Native iOS, Android and desktop apps are on the roadmap."],
  ["Can I run it myself?", "Yes. Offerbase is open source under Apache-2.0 and runs with one Docker command on your own computer or server."],
  ["How do I sign in?", "On our hosted version you can sign in with Google or with email and password. Self-hosted installs use simple local accounts."],
  ["What is OfferbaseBot?", "OfferbaseBot is how Offerbase reads a job posting when a user pastes its link. It fetches only that one public page, once, when the user asks, and never crawls or follows other links. It skips sites whose terms forbid automated reading, such as LinkedIn and Indeed."],
  ["What happens if Offerbase shuts down?", "Your data is exportable at any time, and because the code is open source you can keep running it yourself."],
];
