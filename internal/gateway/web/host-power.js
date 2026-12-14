"use strict";

const hostPowerPanel = byId("host-power");
const hostPowerForm = byId("host-power-form");
const hostMode = byId("host-mode");
const hostBlank = byId("host-blank");
const hostLock = byId("host-lock");
const hostPowerSave = byId("host-power-save");
const hostPowerResult = byId("host-power-result");
let hostPowerState;
let hostPowerPending = false;
let hostPowerEditing = false;

function renderHostPower() {
  const { display, active, awake_error: awakeError } = hostPowerState;
  const mode = hostMode.value;
  const timed = Boolean(display) && ["blank", "locked", "lit"].includes(mode);
  const requiresUnblank = mode === "lit" && !display?.unblank_ready;
  const needsBlank = (mode === "blank" || mode === "locked") && display?.unblank_enabled;
  hostPowerPanel.hidden = false;
  byId("host-display-timers").hidden = !timed;
  byId("host-lock-field").hidden = mode !== "locked";
  byId("host-unblank-link").hidden = !timed || !requiresUnblank;
  hostBlank.required = timed;
  hostBlank.disabled = !timed || hostPowerPending;
  hostLock.required = timed && mode === "locked";
  hostLock.disabled = !timed || mode !== "locked" || hostPowerPending;
  hostMode.disabled = hostPowerPending;
  hostPowerSave.disabled = hostPowerPending || mode === "awake" ||
    (mode !== "system" && (!display || requiresUnblank || needsBlank));
  say(byId("host-blank-label"), mode === "lit" ? "Lock after inactivity (seconds)" : "Turn off display after inactivity (seconds)");
  let hint = "";
  if (mode === "system") hint = "Normal mode restores the display settings changed by Relay.";
  else if (!display) hint = "Display and lock timers are available in a local GNOME session.";
  else if (requiresUnblank) hint = "Enable Unblank Lock Screen and set its display timeout to Never.";
  else if (needsBlank) hint = "Turn off Unblank Lock Screen so the monitor can turn off when locked.";
  else if (mode === "blank") hint = "This mode disables automatic locking. You can still lock the session manually.";
  else if (mode === "lit") hint = "The screen locks immediately when this timer expires.";
  say(byId("host-mode-hint"), hint);
  say(byId("host-awake-status"), active ? "Relay is keeping this host awake." :
    awakeError ? "The system did not grant the sleep inhibitor." : "Sleep follows your system settings.");
}

async function readHostPower() {
  const response = await fetch("/api/host-power", {
    headers: controls, cache: "no-store", signal: AbortSignal.timeout(6000),
  });
  if (!response.ok || !response.headers.get("Content-Type")?.includes("application/json")) return false;
  hostPowerState = await response.json();
  if (!hostPowerEditing) {
    hostMode.value = hostPowerState.mode || "system";
    hostBlank.value = hostPowerState.display?.blank_seconds || 300;
    hostLock.value = hostPowerState.display?.lock_seconds || 0;
  }
  return true;
}

async function refreshHostPower() {
  if (hostPowerPending) return;
  hostPowerPending = true;
  try {
    await readHostPower();
  } catch {
    if (hostPowerState) say(hostPowerResult, "Service settings unavailable.");
  } finally {
    hostPowerPending = false;
    if (hostPowerState) renderHostPower();
  }
}

hostPowerForm.addEventListener("input", () => {
  hostPowerEditing = true;
  say(hostPowerResult, "");
  renderHostPower();
});
hostPowerForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  if (hostPowerPending || hostPowerSave.disabled) return;
  const request = {
    mode: hostMode.value,
    blank_seconds: Number(hostBlank.value),
    lock_seconds: hostMode.value === "locked" ? Number(hostLock.value) : 0,
  };
  hostPowerPending = true;
  renderHostPower();
  try {
    await desktopRequest("/api/host-power", request);
    hostPowerEditing = false;
    say(hostPowerResult, await readHostPower() ? "Host mode applied." : "Service settings unavailable.");
  } catch {
    say(hostPowerResult, "Could not apply the host mode.");
  } finally {
    hostPowerPending = false;
    renderHostPower();
  }
});
byId("settings-system").addEventListener("click", refreshHostPower);
for (const button of document.querySelectorAll(".open-system")) {
  button.addEventListener("click", refreshHostPower);
}
refreshHostPower();
