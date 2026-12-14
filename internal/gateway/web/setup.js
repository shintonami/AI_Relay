"use strict";

const guide = byId("setup-guide");
const guideButtons = [...guide.querySelectorAll("[data-guide-section]")];
let guideIndex = 0;
const guideModel = byId("guide-model");
const guideClient = byId("guide-client");
const guideURL = byId("guide-url");
const guideCopyStatus = byId("guide-copy-status");
guideURL.value = apiURL.value;

async function checkSetup() {
  const button = byId("guide-check");
  if (button.disabled) return;
  button.disabled = true;
  byId("guide-ollama-help").hidden = true;
  say(byId("guide-ollama-status"), "Checking the local model server…");
  try {
    const [setup, local] = await Promise.all([
      fetch("/api/setup", { headers: controls, signal: AbortSignal.timeout(6000) })
        .then((response) => response.ok ? response.json() : {}).catch(() => ({})),
      fetch("/v1/models?scope=local", { cache: "no-store", signal: AbortSignal.timeout(6500) })
        .then((response) => response.ok ? response.json() : null).catch(() => null),
    ]);
    if (["linux", "darwin", "windows"].includes(setup.os) && !clientOS.dataset.changed) {
      clientOS.value = setup.os;
      updateDeviceGuide();
    }
    const count = local?.data?.length ?? 0;
    const remoteCount = inventoryModels.filter(({ id }) => id.includes("::")).length;
    const command = byId("guide-ollama-command");
    if (setup.engine === "lmstudio") {
      say(byId("guide-ollama-status"), count ? "LM Studio is running · {count} local models" :
        local ? "LM Studio is running. Download your first model in LM Studio." :
        "LM Studio did not respond. Start its local server, then check again.", { count });
      return;
    }
    byId("guide-ollama-help").hidden = count > 0;
    command.hidden = count > 0;
    command.textContent = local ? "ollama pull gemma4:e2b" : "ollama serve";
    byId("guide-ollama-download").hidden = Boolean(local || setup.ollama_found);
    say(byId("guide-ollama-status"), count ? "Ollama is running · {count} local models" :
      local ? "Ollama is running. Download your first model." :
      setup.ollama_found ? "Ollama is installed. Start it, then check again." :
      "Local Ollama did not respond. Install it if needed.", { count });
    say(byId("guide-ollama-instruction"), local ?
      "Run this in Terminal, wait for the model to download, then check again." :
      setup.os === "darwin" ? "Open Ollama from Applications, then check again." :
      setup.os === "windows" ? "Open Ollama from the Start menu, then check again." :
      "Start Ollama in a terminal, leave it running, then check again.");
    if (!count && remoteCount) {
      say(byId("guide-ollama-status"), "You can continue with {count} models on connected devices.", { count: remoteCount });
    }
  } finally {
    button.disabled = false;
  }
}

function updateGuideModels() {
  const available = inventoryModels.length > 0;
  const previous = guideModel.value;
  guideModel.replaceChildren(localizedOption("Select a model", ""),
    ...inventoryModels.map(({ id }) => new Option(id, id)));
  guideModel.value = inventoryModels.some(({ id }) => id === previous) ?
    previous : (model.value || inventoryModels[0]?.id || "");
  guideModel.disabled = !available;
  byId("guide-copy-model").disabled = !guideModel.value;
  byId("guide-try").disabled = !available;
  byId("guide-export").disabled = !available;
  say(byId("guide-client-status"), available ? "{count} available" :
    "Start a model server or connect another device to see models here.", { count: inventoryModels.length });
}
function guideSection(section) {
  guideIndex = guideButtons.findIndex((button) => button.dataset.guideSection === section);
  byId("guide-back").disabled = guideIndex === 0;
  say(byId("guide-next"), section === "clients" ? "For now, use Relay" : "Next");
  if (section === "start") checkSetup();
  if (section === "clients") {
    updateGuideModels();
    if (!byId("refresh").disabled) refresh();
  }
  guide.scrollTop = 0;
  for (const button of guideButtons) {
    const current = button.dataset.guideSection === section;
    button.setAttribute("aria-pressed", String(current));
    byId(`guide-${button.dataset.guideSection}`).hidden = !current;
  }
}
function openGuide(section) {
  guideSection(section);
  if (!guide.open) guide.showModal();
}
byId("guide-back").addEventListener("click", () => guideSection(guideButtons[guideIndex - 1].dataset.guideSection));
byId("guide-next").addEventListener("click", () => {
  if (guideIndex === guideButtons.length - 1) guide.close();
  else guideSection(guideButtons[guideIndex + 1].dataset.guideSection);
});
for (const button of guideButtons) button.addEventListener("click", () => guideSection(button.dataset.guideSection));
for (const button of document.querySelectorAll(".open-guide")) {
  button.addEventListener("click", () => openGuide(button.dataset.guide));
}
byId("guide-close").addEventListener("click", () => guide.close());
guide.addEventListener("close", () => storePreference("setupGuideV4Seen", "true"));
function showFirstRunGuide() {
  if (loadPreference("setupGuideV4Seen", "false") !== "true") openGuide("start");
}
byId("guide-check").addEventListener("click", async () => {
  if (!byId("refresh").disabled) await refresh();
  await checkSetup();
});
byId("guide-try").addEventListener("click", () => {
  if (guideModel.value) model.value = guideModel.value;
  updateControls();
  guide.close();
  selectTab(byId("tab-requests"));
  byId("prompt").focus();
});
const clientPanels = guide.querySelectorAll("[data-client-panel]");
guideClient.addEventListener("change", () => {
  for (const panel of clientPanels) panel.hidden = panel.dataset.clientPanel !== guideClient.value;
  byId("guide-client-key").hidden = guideClient.value === "opencode" || guideClient.value === "aider";
  say(guideCopyStatus, "");
});
guideModel.addEventListener("change", () => {
  byId("guide-copy-model").disabled = !guideModel.value;
  say(guideCopyStatus, "");
});
for (const [id, field] of [["guide-copy-url", guideURL], ["guide-copy-model", guideModel]]) {
  byId(id).addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(field.value);
      say(guideCopyStatus, "Copied");
    } catch {
      say(guideCopyStatus, field === guideModel ? "Model ID: {id}" : "API base URL: {id}", { id: field.value });
    }
  });
}
document.addEventListener("relay-models-updated", updateGuideModels);
const hostOS = byId("guide-source-os");
const clientOS = byId("guide-client-os");
const guideHost = byId("guide-host");
const relayCommand = {
  linux: '"$HOME/.local/lib/ai-relay/relay"',
  darwin: '"/Applications/AI Relay.app/Contents/MacOS/relay"',
  windows: '& "$env:LOCALAPPDATA\\Programs\\AI Relay\\relay.exe"',
};
function updateDeviceGuide() {
  const match = /^https:\/\/[a-z0-9][a-z0-9.-]*\.ts\.net\/?$/i.exec(guideHost.value.trim());
  guideHost.setAttribute("aria-invalid", String(Boolean(guideHost.value && !match)));
  const address = match ? match[0].replace(/\/$/, "") : "https://DEVICE.TAILNET.ts.net";
  const host = hostOS.value;
  const client = clientOS.value;
  const hostRestart = host === "linux" ? "\nsystemctl --user restart ai-relay.service" : "";
  const clientRestart = client === "linux" ? " && systemctl --user restart ai-relay.service" : "";
  const keyFromDownloads = client === "windows" ? '"$HOME\\Downloads\\device.key"' : '"$HOME/Downloads/device.key"';
  byId("guide-linux").textContent = relayCommand[host] + " share" + hostRestart;
  say(byId("guide-host-restart"), host === "linux" ? "The Relay service runs in the background. You can close the terminal." : "Restart AI Relay and keep it open on this computer.");
  byId("guide-serve-admin").hidden = host !== "windows";
  byId("guide-serve").textContent =
    (host === "windows" ? "tailscale.exe" : "sudo tailscale") + " serve --bg --https=443 http://127.0.0.1:8788\n" +
    (host === "windows" ? "tailscale.exe" : "tailscale") + " serve status";
  const connect = relayCommand[client] + " connect home " + address;
  byId("guide-mac").textContent = client === "windows"
    ? 'if (Test-Path ' + keyFromDownloads + ') { ' + connect + ' ' + keyFromDownloads + ' } else { ' + connect + ' }'
    : '(if test -f ' + keyFromDownloads + '; then ' + connect + ' ' + keyFromDownloads +
      '; else ' + connect + '; fi)' + clientRestart;
}
hostOS.addEventListener("change", updateDeviceGuide);
clientOS.addEventListener("change", () => { clientOS.dataset.changed = "true"; updateDeviceGuide(); });
guideHost.addEventListener("input", updateDeviceGuide);
updateDeviceGuide();

const languageChooser = byId("welcome");
if (languageChooser.open) languageChooser.addEventListener("close", showFirstRunGuide, { once: true });
else showFirstRunGuide();

const exportDialog = byId("opencode-export");
const exportJSON = byId("opencode-json");
function showOpenCodeExport() {
  const models = Object.fromEntries(inventoryModels.map(({ id }) => [id, { name: id }]));
  exportJSON.value = JSON.stringify({ providers: { relay: {
    name: "AI Relay",
    package: "@opencode/ai/providers/openai-compatible",
    settings: { baseURL: apiURL.value },
    headers: { "X-Relay-Client": "interactive" },
    models,
  } } }, null, 2);
  say(byId("opencode-copy-status"), "");
  exportDialog.showModal();
}
byId("export-opencode").addEventListener("click", showOpenCodeExport);
byId("guide-export").addEventListener("click", showOpenCodeExport);
byId("copy-opencode-json").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(exportJSON.value);
    say(byId("opencode-copy-status"), "Copied");
  } catch {
    exportJSON.select();
    say(byId("opencode-copy-status"), "Press Command+C or Ctrl+C to copy.");
  }
});
byId("close-opencode-export").addEventListener("click", () => exportDialog.close());

const queueForm = byId("queue-form");
for (const select of queueForm.querySelectorAll("select")) {
  select.replaceChildren(...["Low", "Normal", "High"].map((label, index) => localizedOption(label, String(index + 1))));
}
let queueState;
let queuePending = false;
function showQueue(state, fillForm) {
  queueState = state;
  if (fillForm) {
    for (const field of queueForm.elements) {
      if (field.name) field.value = state[field.name];
    }
  }
  byId("queue-panel").hidden = false;
  byId("queue-counts").hidden = false;
  say(byId("queue-counts"), "{running} running · {waiting} queued", state);
}
async function refreshQueue() {
  if (queuePending) return;
  queuePending = true;
  try {
    const response = await fetch("/api/queue", { headers: controls, signal: AbortSignal.timeout(3000) });
    if (!response.ok) throw new Error();
    showQueue(await response.json(), !queueState);
  } catch {
    byId("queue-counts").hidden = true;
  } finally {
    queuePending = false;
  }
}
queueForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const button = event.submitter;
  button.disabled = true;
  try {
    const settings = Object.fromEntries([...new FormData(queueForm)].map(([key, value]) => [key, Number(value)]));
    const response = await fetch("/api/queue", {
      method: "PUT",
      headers: { ...controls, "Content-Type": "application/json" },
      body: JSON.stringify(settings),
      signal: AbortSignal.timeout(3000),
    });
    if (!response.ok) throw new Error();
    showQueue(await response.json(), true);
    say(byId("queue-message"), "Priorities saved.");
  } catch {
    say(byId("queue-message"), "Could not save priorities.");
  } finally {
    button.disabled = false;
  }
});
refreshQueue();
setInterval(refreshQueue, 2000);
