"use strict";

const startupTemplate = byId("startup-template");
for (const id of ["system-startup", "guide-startup-options"]) {
  byId(id).append(startupTemplate.content.cloneNode(true));
}
translate();

const startupSwitches = [...document.querySelectorAll("[data-startup]")];
const startupMessages = [...document.querySelectorAll("[data-startup-status]")];
const startupBridge = window.webkit?.messageHandlers?.relayStartup;
const provider = byId("engine-select");
const scaleControl = byId("interface-scale");
let desktopSettings;
let desktopPending = false;
let startupPending = false;
let providerPending = false;

function selectSettings(system) {
  byId("general-settings").hidden = system;
  byId("system-settings").hidden = !system;
  byId("settings-main").setAttribute("aria-pressed", String(!system));
  byId("settings-system").setAttribute("aria-pressed", String(system));
  if (system) refreshDesktopSettings();
}
byId("settings-main").addEventListener("click", () => selectSettings(false));
byId("settings-system").addEventListener("click", () => selectSettings(true));
for (const button of document.querySelectorAll(".open-system")) {
  button.addEventListener("click", () => {
    if (guide.open) guide.close();
    selectTab(byId("tab-settings"));
    selectSettings(true);
    byId("settings-system").focus();
  });
}

function updateScale() {
  const scale = Number(scaleControl.value);
  document.documentElement.style.setProperty("--interface-scale", scale / 100);
  byId("scale-value").textContent = `${scale}%`;
  renderTrend(metricsNode.value);
}
const savedScale = Number(loadPreference("interfaceScale", "100"));
if (savedScale >= 75 && savedScale <= 140) scaleControl.value = savedScale;
updateScale();
scaleControl.addEventListener("input", updateScale);
scaleControl.addEventListener("change", () => storePreference("interfaceScale", scaleControl.value));
byId("scale-reset").addEventListener("click", () => {
  scaleControl.value = "100";
  storePreference("interfaceScale", scaleControl.value);
  updateScale();
});

function renderServices() {
  if (!desktopSettings) return;
  const local = knownNodes.find(({ name }) => name === "local");
  const remoteAvailable = knownNodes.some(({ name, secure, reachable }) => name !== "local" && secure && reachable);
  const { engine, share_port: sharePort, services } = desktopSettings;
  const tailscale = services?.tailscale;
  let tailscaleStatus = "Check the Tailscale app";
  if (desktopSettings.os === "linux" && tailscale) tailscaleStatus = "No active system service detected";
  if (tailscale === "active") tailscaleStatus = "System service running";
  if (tailscale === "disconnected") tailscaleStatus = "Tailscale disconnected";
  if (tailscale === "connected") tailscaleStatus = "Tailscale connected";
  if (remoteAvailable) tailscaleStatus = "Secure peer reachable";
  const rows = [
    ["AI Relay", apiURL.value, t("Running"), true],
    [engine === "lmstudio" ? "LM Studio" : "Ollama", local?.endpoint || t("Local model server"),
      local ? t(local.reachable ? "Running" : "Endpoint unavailable") : t("Checking…"), local?.reachable],
    ["Tailscale", t("Private network"), t(tailscaleStatus), remoteAvailable || tailscale === "connected" || tailscale === "active"],
  ];
  if (sharePort) rows.push([t("Device sharing"), `127.0.0.1:${sharePort}`, t("Private listener running"), true]);
  byId("connection-services").replaceChildren(...rows.map(([name, description, status, online]) => {
    const row = document.createElement("div");
    row.className = "metric device-row";
    const identity = document.createElement("div");
    identity.className = "connection-identity";
    const title = document.createElement("strong");
    title.textContent = name;
    const hint = document.createElement("small");
    hint.className = "muted";
    hint.textContent = description;
    const state = document.createElement("strong");
    state.className = "device-state";
    state.dataset.online = String(Boolean(online));
    state.textContent = status;
    identity.append(title, hint);
    row.append(identity, state);
    return row;
  }));
}

function applyDesktopSettings() {
  const { engine, engine_editable: editable, login_state: login, os, companions } = desktopSettings;
  if (!providerPending) provider.value = engine;
  provider.disabled = providerPending || !editable;
  say(byId("engine-status"), editable ? "Changes apply to new requests on this device." : "The engine is set by the launch command.");
  for (const element of document.querySelectorAll("[data-startup-mac]")) element.hidden = !startupBridge;
  for (const element of document.querySelectorAll("[data-startup-linux]")) element.hidden = os !== "linux";
  for (const element of document.querySelectorAll("[data-startup-lmstudio]")) element.hidden = engine !== "lmstudio";
  for (const element of document.querySelectorAll("[data-dependency-command]")) {
    element.textContent = `sudo systemctl enable --now ${engine}.service tailscaled.service`;
  }
  for (const control of startupSwitches) {
    const isRelay = control.dataset.startup === "relay";
    control.checked = isRelay ? login === "enabled" || login === "approval" : Boolean(companions);
    control.disabled = startupPending || (isRelay ? !["enabled", "disabled", "approval"].includes(login) : !startupBridge);
  }
  if (!startupPending) {
    for (const message of startupMessages) say(message, login === "approval" ?
      "Allow AI Relay in System Settings → General → Login Items." : login === "unavailable" ?
        "Startup control is available in the installed desktop app." : "");
  }
  renderServices();
}

async function desktopRequest(path, body) {
  const response = await fetch(path, {
    method: "PUT", headers: { ...controls, "Content-Type": "application/json" },
    body: JSON.stringify(body), signal: AbortSignal.timeout(8000),
  });
  if (!response.ok) throw new Error();
}

async function refreshDesktopSettings() {
  if (desktopPending || providerPending || startupPending) return;
  desktopPending = true;
  try {
    const response = await fetch("/api/setup", { headers: controls, signal: AbortSignal.timeout(7000) });
    if (!response.ok) throw new Error();
    const state = await response.json();
    if (startupBridge) {
      try { Object.assign(state, await startupBridge.postMessage("status")); }
      catch { /* The controls show the unavailable state when the native bridge fails. */ }
    }
    if (!providerPending && !startupPending) {
      desktopSettings = state;
      applyDesktopSettings();
    }
  } catch {
    if (!desktopSettings) say(byId("engine-status"), "Service settings unavailable.");
  } finally {
    desktopPending = false;
  }
}
provider.addEventListener("change", async () => {
  providerPending = true;
  provider.disabled = true;
  let failed = false;
  try {
    await desktopRequest("/api/engine", { engine: provider.value });
    desktopSettings.engine = provider.value;
  } catch {
    failed = true;
  } finally {
    providerPending = false;
    applyDesktopSettings();
    if (failed) say(byId("engine-status"), "Could not change the model engine.");
    else {
      knownNodes = knownNodes.filter(({ name }) => name !== "local");
      renderServices();
      refresh();
      refreshNodes();
    }
  }
});
for (const control of startupSwitches) {
  control.addEventListener("change", async () => {
    const enable = control.checked;
    const relay = control.dataset.startup === "relay";
    startupPending = true;
    for (const input of startupSwitches) input.disabled = true;
    let failed = false;
    try {
      if (startupBridge) {
        const command = relay ? (enable ? "enable" : "disable") : (enable ? "companions-on" : "companions-off");
        Object.assign(desktopSettings, await startupBridge.postMessage(command));
      } else {
        await desktopRequest("/api/startup", { enabled: enable });
        desktopSettings.login_state = enable ? "enabled" : "disabled";
      }
    } catch {
      failed = true;
    } finally {
      startupPending = false;
      applyDesktopSettings();
      if (failed) for (const message of startupMessages) say(message, "Could not change startup settings.");
    }
  });
}
document.addEventListener("relay-nodes-updated", renderServices);
byId("tab-connection").addEventListener("click", refreshDesktopSettings);
byId("setup-guide").addEventListener("click", (event) => {
  if (event.target.closest("[data-guide-section], #guide-next, #guide-back")) refreshDesktopSettings();
});
refreshDesktopSettings();

setInterval(() => {
  if (!byId("connection").hidden) refreshDesktopSettings();
}, 10000);

const updateButton = byId("check-update");
const updateStatus = byId("update-status");
fetch("/api/version", { headers: controls }).then(response => response.json()).then(({ version }) => {
  byId("installed-version").textContent = "AI Relay " + version;
}).catch(() => {});

updateButton.addEventListener("click", async () => {
  updateButton.disabled = true;
  byId("open-release").hidden = true;
  say(updateStatus, "Checking for updates…");
  try {
    const response = await fetch("/api/update-check", { method: "POST", headers: controls, signal: AbortSignal.timeout(9000) });
    if (!response.ok) throw new Error();
    const update = await response.json();
    say(updateStatus, update.available ? "Version {version} is available." : "You have the latest version.", { version: update.latest });
    byId("open-release").href = update.url;
    byId("open-release").hidden = !update.available;
  } catch {
    say(updateStatus, "Could not check for updates. Try again later.");
  } finally {
    updateButton.disabled = false;
  }
});
