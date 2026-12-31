// Suggestions for text and number fields: usual values a person can pick, while typing any other value still works.
// Used by the `choices` prop of components/ui/input.tsx, which joins them to the field as a native <datalist>.
//
// Security: a suggestion only fills the field. The page and the panel's API check it like typed text, so a list never
// widens what is accepted (CWE-20). No list is given to password or key fields, none runs or approves anything, and the
// "no limit" value of a safety limit is not suggested: turning a limit off stays a deliberate, typed choice.

/** A value to put in the field, and optional words shown beside it. */
export interface InputChoice {
  value: string;
  label?: string;
}

/** Turns strings into choices and drops empty and repeated values, so option keys stay unique. */
export function toInputChoices(list: readonly (string | InputChoice)[] | undefined): InputChoice[] {
  const seen = new Set<string>();
  const out: InputChoice[] = [];
  for (const item of list ?? []) {
    const choice = typeof item === "string" ? { value: item } : item;
    if (!choice.value || seen.has(choice.value)) continue;
    seen.add(choice.value);
    out.push(choice);
  }
  return out;
}

/** Seconds in the short form that every language of the panel reads ("90 s", "10 min", "2 h"). */
function duration(seconds: number): string {
  if (seconds % 3600 === 0) return `${seconds / 3600} h`;
  return seconds % 60 === 0 ? `${seconds / 60} min` : `${seconds} s`;
}
const inSeconds = (...list: number[]): InputChoice[] =>
  list.map((s) => ({ value: String(s), label: s < 60 ? undefined : duration(s) }));
const inMinutes = (...list: number[]): InputChoice[] =>
  list.map((m) => ({ value: String(m), label: m < 60 ? undefined : duration(m * 60) }));

/** Addresses a proxy on this machine usually has. Any other proxy, with or without a login, is typed. */
export const LOCAL_PROXIES: readonly InputChoice[] = [
  { value: "http://127.0.0.1:8080", label: "HTTP" },
  { value: "http://127.0.0.1:3128", label: "Squid" },
  { value: "socks5://127.0.0.1:1080", label: "SOCKS5" },
  { value: "socks5://127.0.0.1:9050", label: "Tor" },
];

/**
 * Usual base URLs of model servers on this computer, for the profile formats that speak to them. The second address of a
 * pair reaches the same server when the panel itself runs in Docker.
 *
 * Security: offering an address does not open it. The panel refuses loopback and private addresses unless the operator
 * lists the host and port in ARTEX_LLM_PRIVATE_ENDPOINTS (CWE-918).
 */
export function modelServerChoices(format: string): readonly InputChoice[] {
  const both = (port: number, name: string): InputChoice[] => [
    { value: `http://127.0.0.1:${port}/v1`, label: name },
    { value: `http://host.docker.internal:${port}/v1`, label: `${name} (Docker)` },
  ];
  if (format === "ollama") return both(11434, "Ollama");
  if (format !== "openai") return [];
  return [...both(11434, "Ollama"), ...both(1234, "LM Studio"), ...both(8000, "vLLM"), ...both(8080, "llama.cpp")];
}

/** Common sizes of a model's context window, in thousands of tokens. */
export const CONTEXT_WINDOWS_K = ["8", "32", "64", "128", "200", "256", "400", "1000"] as const;
/** Common caps on the length of one model answer, in tokens. */
export const ANSWER_TOKENS = ["4096", "8192", "16384", "32768", "64000"] as const;
/** Common request limits. */
export const PER_SECOND = ["1", "2", "5", "10"] as const;
export const PER_MINUTE = ["10", "20", "60", "300", "600"] as const;
/** Headers that model gateways commonly read to keep a session on one server. */
export const SESSION_HEADERS = ["x-session-id", "x-session-affinity"] as const;

/** Programs that start most local MCP servers. The arguments are not suggested: they decide what is installed. */
export const MCP_COMMANDS = ["npx", "uvx", "node", "python3", "docker", "podman"] as const;
export const MCP_TIMEOUTS = inSeconds(30, 60, 120, 300, 600);

export const HTTP_METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"] as const;
export const REQUEST_TIMEOUTS_MS: readonly InputChoice[] = [5, 15, 30, 60, 120].map((s) => ({
  value: String(s * 1000),
  label: duration(s),
}));

/** Where a Python interpreter usually is. */
export const PYTHON_PATHS = ["/usr/bin/python3", "/usr/local/bin/python3"] as const;

export const TASK_TIMEOUTS_MIN = inMinutes(30, 60, 120, 240, 480, 1440);
export const HEARTBEATS_MIN = inMinutes(10, 15, 30, 60);
export const PARALLEL = ["1", "2", "3", "5", "8", "10"] as const;
export const LOOP_TURNS = ["20", "50", "100", "200", "500"] as const;
export const WRAPUP_TURNS = ["3", "5", "10", "20"] as const;
export const RUN_SECONDS = inSeconds(300, 900, 1800, 3600, 7200, 14400);
export const INTERVAL_SECONDS = inSeconds(30, 60, 300, 900, 3600);
export const WAIT_SECONDS = inSeconds(30, 60, 120, 300, 600);

export const DIGEST_MINUTES = inMinutes(5, 15, 30, 60, 240, 1440);
export const SUMMARY_LENGTHS = ["80", "120", "200", "400"] as const;
export const ASSET_COUNTS = ["3", "5", "10", "20"] as const;
