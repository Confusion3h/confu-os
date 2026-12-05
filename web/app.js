"use strict";

const byId = (id) => document.getElementById(id);
const ui = Object.fromEntries([
  "wake", "pc-status", "pc-state", "wake-note", "wake-feedback", "job-form", "job-feedback", "prompt",
  "send", "pair-title", "pair-form", "pair-connected", "pair-feedback", "token", "connect", "disconnect",
  "activity-note", "refresh", "jobs", "install", "install-note"
].map((id) => [id, byId(id)]));
const storageKey = "confu.phone.token";
const statusNames = {
  pending: "Da approvare", running: "In corso", done: "Completato",
  failed: "Non riuscito", rejected: "Rifiutato"
};
const requestErrors = {
  401: "Token telefono non valido. Associa di nuovo l’app.",
  403: "Richiesta non autorizzata.",
  429: "Troppe richieste. Riprova tra poco.",
  503: "Servizio temporaneamente non disponibile."
};
let token = "";
try { token = sessionStorage.getItem(storageKey) || ""; } catch { /* browser blocks storage */ }
let connected = false;
let snapshot = null;
let generation = 0;
let activeRefresh = null;
let actionWake = false;
let actionSend = false;
let pairing = false;
let lastJobsKey = "";
let installPrompt;

function el(tag, className, value) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (value !== undefined) node.textContent = value;
  return node;
}

function feedback(node, message = "", error = false) {
  node.textContent = message;
  node.classList.toggle("error", error);
}

function saveToken(value) {
  token = value;
  generation += 1;
  try {
    if (value) sessionStorage.setItem(storageKey, value);
    else sessionStorage.removeItem(storageKey);
  } catch { /* token remains in memory */ }
}

async function api(path, key, options = {}) {
  const headers = { Authorization: "Bearer " + key, Accept: "application/json" };
  if (options.body) headers["Content-Type"] = "application/json";
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 9000);
  try {
    const response = await fetch(path, {
      method: options.method || "GET", headers, body: options.body, cache: "no-store",
      credentials: "omit", redirect: "error", signal: controller.signal
    });
    let content;
    try { content = await response.json(); } catch { /* some successful actions have no response body */ }
    if (!response.ok) {
      const provided = typeof content?.error === "string" && content.error.slice(0, 240);
      const err = new Error(requestErrors[response.status] || provided || "Richiesta non riuscita.");
      err.status = response.status;
      throw err;
    }
    return content;
  } catch (error) {
    if (error.name === "AbortError") throw new Error("L’hub non ha risposto in tempo.");
    if (error instanceof TypeError) throw new Error("Hub non raggiungibile. Controlla la rete privata.");
    throw error;
  } finally { clearTimeout(timeout); }
}

function getState(key) {
  return api("/api/state", key).then((packet) => {
    if (typeof packet?.online !== "boolean" || typeof packet.wakeAvailable !== "boolean") {
      throw new Error("Risposta dell’hub non riconosciuta.");
    }
    return { ...packet, jobs: Array.isArray(packet.jobs) ? packet.jobs : [] };
  });
}

function controls() {
  ui["pair-form"].hidden = connected;
  ui["pair-connected"].hidden = !connected;
  ui["pair-title"].textContent = connected ? "Telefono associato" : "Associa il telefono";
  ui.connect.disabled = pairing || !isSecureContext;
  ui.connect.textContent = pairing ? "Verifica…" : "Associa";
  ui.send.disabled = !connected || !snapshot || actionSend;
  ui.send.setAttribute("aria-busy", String(actionSend));
  ui.wake.disabled = !connected || !snapshot?.wakeAvailable || snapshot.online || actionWake;
  ui.wake.setAttribute("aria-busy", String(actionWake));
  ui.refresh.disabled = !connected || activeRefresh === generation;
}

function renderJobs(jobs) {
  const entries = jobs.slice().sort((a, b) => Date.parse(b?.created) - Date.parse(a?.created)).slice(0, 20);
  const key = JSON.stringify(entries);
  if (key === lastJobsKey) return;
  lastJobsKey = key;
  const opened = new Set(Array.from(ui.jobs.querySelectorAll("details[open]")).map((e) => e.dataset.id));
  const fragment = document.createDocumentFragment();
  for (const job of entries) {
    if (!job || typeof job.prompt !== "string") continue;
    const item = el("li");
    const header = el("div", "job-top");
    const agent = job.agent === "codex" ? "Codex" : job.agent === "cursor" ? "Cursor" : "Agente";
    const state = Object.hasOwn(statusNames, job.state) ? job.state : "unknown";
    const badge = el("span", "status " + state);
    badge.append(el("i"), el("span", "", agent + " · " + (statusNames[state] || "Stato non noto")));
    header.append(badge);
    const date = new Date(job.created);
    if (job.created && !Number.isNaN(date.valueOf())) {
      const time = el("time", "", date.toLocaleString("it-IT", { dateStyle: "short", timeStyle: "short" }));
      time.dateTime = date.toISOString();
      header.append(time);
    }
    item.append(header, el("p", "prompt", job.prompt));
    if (typeof job.output === "string" && job.output) {
      const details = el("details");
      details.dataset.id = String(job.id || "");
      details.open = opened.has(details.dataset.id);
      details.append(el("summary", "", "Risultato"), el("pre", "", job.output));
      item.append(details);
    }
    fragment.append(item);
  }
  ui.jobs.replaceChildren(fragment);
}

function render() {
  controls();
  const badge = ui["pc-status"];
  const stateLabel = ui["pc-state"];
  const note = ui["wake-note"];
  const historyNote = ui["activity-note"];
  badge.className = "status " + (snapshot ? (snapshot.online ? "online" : "offline") : "unknown");
  stateLabel.textContent = snapshot ? (snapshot.online ? "PC online" : "PC non raggiungibile") :
    (connected ? "Stato non disponibile" : "Non associato");
  note.textContent = !connected ? "Associa il telefono per controllare lo stato del PC." :
    !snapshot ? "Controlla la connessione con l’hub." :
    snapshot.online ? "Il PC sta comunicando con l’hub." :
    snapshot.wakeAvailable ? "L’hub può inviare il segnale Wake-on-LAN al PC." :
    "Per risvegliare il PC senza relay, usa l’app Android sul Wi-Fi di casa.";
  historyNote.textContent = !connected ? "Associa il telefono per vedere i lavori." :
    !snapshot ? "Cronologia non disponibile. Riprova ad aggiornare." :
    snapshot.jobs.length ? "" : "Nessun lavoro inviato.";
  historyNote.hidden = !historyNote.textContent;
  renderJobs(snapshot?.jobs || []);
}

function disconnect(message = "", error = false) {
  saveToken("");
  snapshot = null;
  connected = false;
  actionSend = actionWake = pairing = false;
  ui.token.value = "";
  ui.prompt.value = "";
  feedback(ui["job-feedback"]);
  feedback(ui["wake-feedback"]);
  feedback(ui["pair-feedback"], message, error);
  render();
}

async function refresh(announce = false) {
  if (!token || activeRefresh === generation) return;
  const revision = generation;
  activeRefresh = revision;
  controls();
  try {
    const data = await getState(token);
    if (generation !== revision) return;
    if (!connected || ui["pair-feedback"].classList.contains("error")) feedback(ui["pair-feedback"]);
    connected = true;
    snapshot = data;
    if (snapshot.online && ui["wake-feedback"].textContent.startsWith("Segnale")) feedback(ui["wake-feedback"], "Il PC è online.");
  } catch (error) {
    if (generation !== revision) return;
    if (error.status === 401) {
      disconnect(error.message, true);
      return;
    }
    snapshot = null;
    if (announce || !connected) feedback(ui["pair-feedback"], error.message, true);
  } finally {
    if (activeRefresh === revision) activeRefresh = null;
    render();
  }
}

ui["pair-form"].addEventListener("submit", async (event) => {
  event.preventDefault();
  if (connected || pairing) return;
  const candidate = ui.token.value.trim();
  if (!candidate || !/^[\x21-\x7e]+$/.test(candidate)) {
    feedback(ui["pair-feedback"], "Inserisci il token fornito dall’hub, senza spazi.", true);
    return;
  }
  if (!isSecureContext) {
    feedback(ui["pair-feedback"], "Usa l’indirizzo HTTPS dell’hub prima di inserire il token.", true);
    return;
  }
  pairing = true;
  feedback(ui["pair-feedback"]);
  controls();
  try {
    const data = await getState(candidate);
    saveToken(candidate);
    connected = true;
    snapshot = data;
    ui.token.value = "";
    feedback(ui["pair-feedback"], "Associazione riuscita.");
  } catch (error) { feedback(ui["pair-feedback"], error.message, true); }
  finally { pairing = false; render(); }
});

ui.disconnect.addEventListener("click", () => {
  disconnect("Telefono disassociato in questo browser.");
  ui.token.focus();
});

ui.refresh.addEventListener("click", () => {
  feedback(ui["pair-feedback"]);
  void refresh(true);
});

ui.wake.addEventListener("click", async () => {
  if (ui.wake.disabled) return;
  const revision = generation;
  actionWake = true;
  feedback(ui["wake-feedback"], "Invio del segnale…");
  controls();
  try {
    await api("/api/wake", token, { method: "POST" });
    if (generation !== revision) return;
    feedback(ui["wake-feedback"], "Segnale inviato. Ti mostro quando il PC è online.");
    void refresh();
  } catch (error) {
    if (generation !== revision) return;
    if (error.status === 401) disconnect(error.message, true);
    else feedback(ui["wake-feedback"], error.message, true);
  } finally {
    if (generation === revision) {
      actionWake = false;
      controls();
    }
  }
});

ui["job-form"].addEventListener("submit", async (event) => {
  event.preventDefault();
  if (ui.send.disabled) return;
  const prompt = ui.prompt.value.trim();
  if (!prompt) {
    feedback(ui["job-feedback"], "Scrivi prima una richiesta.", true);
    ui.prompt.focus();
    return;
  }
  const revision = generation;
  const agent = new FormData(ui["job-form"]).get("agent");
  if (agent !== "codex" && agent !== "cursor") return;
  actionSend = true;
  feedback(ui["job-feedback"], "Invio della richiesta…");
  controls();
  try {
    await api("/api/jobs", token, { method: "POST", body: JSON.stringify({ prompt, agent }) });
    if (generation !== revision) return;
    if (ui.prompt.value.trim() === prompt) ui.prompt.value = "";
    feedback(ui["job-feedback"], "Richiesta inviata. Approvala sul PC per avviare il lavoro.");
    void refresh();
  } catch (error) {
    if (generation !== revision) return;
    if (error.status === 401) disconnect(error.message, true);
    else feedback(ui["job-feedback"], error.message, true);
  } finally {
    if (generation === revision) {
      actionSend = false;
      controls();
    }
  }
});

window.addEventListener("beforeinstallprompt", (event) => {
  event.preventDefault();
  installPrompt = event;
  ui.install.hidden = false;
});
window.addEventListener("appinstalled", () => {
  installPrompt = null;
  ui.install.hidden = true;
  ui["install-note"].textContent = "App installata.";
});
ui.install.addEventListener("click", async () => {
  if (!installPrompt) return;
  const prompt = installPrompt;
  installPrompt = null;
  ui.install.hidden = true;
  try { await prompt.prompt(); } catch { /* the browser menu is the fallback */ }
});
if (matchMedia("(display-mode: standalone)").matches) ui["install-note"].hidden = true;
if ("serviceWorker" in navigator && isSecureContext) navigator.serviceWorker.register("/sw.js").catch(() => {});

document.addEventListener("visibilitychange", () => { if (!document.hidden) void refresh(); });
window.addEventListener("online", () => { void refresh(); });
setInterval(() => { if (!document.hidden) void refresh(); }, 6500);
if (!isSecureContext) {
  disconnect("Apri l’indirizzo HTTPS del tuo hub. Il token non viene inviato su HTTP.", true);
  ui.token.disabled = true;
} else {
  render();
  if (token) void refresh();
}
