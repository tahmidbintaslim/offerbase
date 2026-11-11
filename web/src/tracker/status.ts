import type { Status } from "../api/client";

export const statusLabel = (s: Status) => s[0].toUpperCase() + s.slice(1);
