"use strict";

const hostPowerPanel = byId("host-power");
const hostPowerForm = byId("host-power-form");
const hostMode = byId("host-mode");
const hostSleep = byId("host-sleep");
const hostBlank = byId("host-blank");
const hostLock = byId("host-lock");
const hostDisplayBattery = byId("host-display-battery");
const hostSleepAC = byId("host-sleep-ac");
const hostSleepBattery = byId("host-sleep-battery");
const hostPowerSave = byId("host-power-save");
const hostPowerReset = byId("host-power-reset");
const hostPowerResult = byId("host-power-result");
let hostPowerState;
let hostPowerPending = false;
let hostPowerEditing = false;

const secondsPerMinute = 60;

function showHostTimer(input, visible, step, positive = false) {
  input.step = step;
  input.min = positive ? step : 0;
  input.required = visible;
  input.disabled = !visible || hostPowerPending;
}

function renderHostPower() {
  const { platform, display, sleep, active, awake_error: awakeError, sleep_mode: appliedSleep } = hostPowerState;
  const mode = hostMode.value;
  const sleepMode = hostSleep.value;
  const nativeDisplay = platform === "windows" || platform === "darwin";
  const timed = Boolean(display) && mode !== "system";
  const sleepTimed = Boolean(sleep) && sleepMode === "timer";
  const requiresUnblank = mode === "lit" && !display?.unblank_ready;
  const needsBlank = (mode === "blank" || mode === "locked") && display?.unblank_enabled;
  const step = platform === "darwin" ? 1 : 0.01;
  const displayBattery = timed && nativeDisplay && display.source !== "AC";
  const sleepBattery = sleepTimed && sleep.source !== "AC";

  hostPowerPanel.hidden = false;
  for (const option of hostMode.options) {
    if (option.value === "system") continue;
    option.hidden = nativeDisplay !== (option.value === "display-timer");
    option.disabled = option.hidden || (!display && option.value !== mode);
  }
  hostSleep.querySelector('[value="timer"]').disabled = !sleep && sleepMode !== "timer";
  byId("host-display-timers").hidden = !timed;
  byId("host-display-battery-field").hidden = !displayBattery;
  byId("host-lock-field").hidden = mode !== "locked";
  byId("host-unblank-link").hidden = !timed || !requiresUnblank;
  byId("host-sleep-timers").hidden = !sleepTimed;
  byId("host-sleep-battery-field").hidden = !sleepBattery;
  byId("host-power-caffeine").hidden = platform !== "linux";
  showHostTimer(hostBlank, timed, step, !nativeDisplay);
  showHostTimer(hostDisplayBattery, displayBattery, step);
  showHostTimer(hostLock, timed && mode === "locked", step);
  showHostTimer(hostSleepAC, sleepTimed, step);
  showHostTimer(hostSleepBattery, sleepBattery, step);
  hostMode.disabled = hostPowerPending;
  hostSleep.disabled = hostPowerPending;
  hostPowerSave.disabled = hostPowerPending || (mode !== "system" && (!display || requiresUnblank || needsBlank)) ||
    (sleepMode === "timer" && !sleep);
  hostPowerReset.disabled = hostPowerPending || (mode === "system" && sleepMode === "system" &&
    hostPowerState.mode === "system" && appliedSleep === "system");

  say(byId("host-blank-label"), mode === "lit" ? "Lock after inactivity (minutes)" :
    displayBattery ? "Turn off display on wall power (minutes)" : "Turn off display after inactivity (minutes)");
  say(byId("host-display-battery-label"), "Turn off display on battery (minutes)");
  say(byId("host-sleep-ac-label"), "Sleep on wall power (minutes)");
  say(byId("host-sleep-battery-label"), "Sleep on battery (minutes)");
  let hint = "";
  if (!display) hint = nativeDisplay ? "These timers need a supported local desktop session." :
    "Display and lock timers are available in a local GNOME session.";
  else if (requiresUnblank) hint = "Enable Unblank Lock Screen and set its display timeout to Never.";
  else if (needsBlank) hint = "Turn off Unblank Lock Screen so the monitor can turn off when locked.";
  else if (mode === "blank") hint = "This mode disables automatic locking. You can still lock the session manually.";
  else if (mode === "lit") hint = "The screen locks immediately when this timer expires.";
  else if (nativeDisplay && mode !== "system") hint = "Your system controls when a password is required. Zero keeps the display timer off.";
  else if (sleepMode === "system") hint = "Normal operation restores power settings changed by Relay.";
  say(byId("host-mode-hint"), hint);
  say(byId("host-sleep-hint"), !sleep ? "Sleep timers need a supported local desktop session." :
    (platform === "darwin" && (sleepMode === "timer" || mode === "display-timer")) ?
      sleepTimed ? "Zero means never. macOS asks for administrator approval to change system timers." :
        "macOS asks for administrator approval to change system timers." : sleepTimed ?
        "Zero means never. The timer starts when the computer is idle." : "");
  say(byId("host-awake-status"), active ? "Relay is keeping this host awake." :
    awakeError ? "The system did not grant the sleep inhibitor." : appliedSleep === "timer" ?
      "Relay sleep timers are configured." : "Sleep follows your system settings.");
}

// Two decimal places are sufficient to round-trip every whole second.
function timerMinutes(seconds) {
  return Number((seconds / secondsPerMinute).toFixed(2));
}

function timerSeconds(input) {
  return Math.round(Number(input.value) * secondsPerMinute);
}

async function readHostPower() {
  const response = await fetch("/api/host-power", {
    headers: controls, cache: "no-store", signal: AbortSignal.timeout(6000),
  });
  if (!response.ok || !response.headers.get("Content-Type")?.includes("application/json")) return false;
  hostPowerState = await response.json();
  if (!hostPowerEditing) {
    const { display, sleep } = hostPowerState;
    hostMode.value = hostPowerState.mode || "system";
    hostSleep.value = hostPowerState.sleep_mode || "system";
    hostBlank.value = timerMinutes(display?.blank_seconds ?? 300);
    if (hostMode.value === "system" && hostPowerState.platform === "linux" && !Number(hostBlank.value)) hostBlank.value = 5;
    hostDisplayBattery.value = timerMinutes(display?.battery_blank_seconds ?? 0);
    hostLock.value = timerMinutes(display?.lock_seconds ?? 0);
    hostSleepAC.value = timerMinutes(sleep?.ac_action === "nothing" ? 0 : sleep?.ac_seconds ?? 900);
    hostSleepBattery.value = timerMinutes(sleep?.battery_action === "nothing" ? 0 : sleep?.battery_seconds ?? 900);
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

async function saveHostPower(reset) {
  if (hostPowerPending) return;
  const mode = reset ? "system" : hostMode.value;
  const sleepMode = reset ? "system" : hostSleep.value;
  const request = {
    mode, sleep_mode: sleepMode,
    blank_seconds: mode === "system" ? 0 : timerSeconds(hostBlank),
    battery_blank_seconds: mode === "display-timer" ? timerSeconds(hostDisplayBattery) : 0,
    lock_seconds: mode === "locked" ? timerSeconds(hostLock) : 0,
    ac_seconds: sleepMode === "timer" ? timerSeconds(hostSleepAC) : 0,
    battery_seconds: sleepMode === "timer" ? timerSeconds(hostSleepBattery) : 0,
  };
  hostPowerPending = true;
  say(hostPowerResult, "");
  renderHostPower();
  try {
    const response = await fetch("/api/host-power", {
      method: "PUT", headers: { ...controls, "Content-Type": "application/json" },
      body: JSON.stringify(request), signal: AbortSignal.timeout(95000),
    });
    if (!response.ok) {
      const error = (await response.text()).trim();
      const hints = {
        power_plan_changed: "Switch back to the power plan Relay changed, then try again.",
        unsupported_desktop: "These timers need a supported local desktop session.",
        unblank_settings_required: "Could not apply the host mode.",
      };
      say(hostPowerResult, hints[error] || "Could not apply the host mode.");
      return;
    }
    hostPowerEditing = false;
    say(hostPowerResult, await readHostPower() ? "Host mode applied." : "Service settings unavailable.");
  } catch {
    say(hostPowerResult, "Could not apply the host mode.");
  } finally {
    hostPowerPending = false;
    renderHostPower();
  }
}

hostPowerForm.addEventListener("submit", (event) => {
  event.preventDefault();
  if (!hostPowerSave.disabled) saveHostPower(false);
});
hostPowerReset.addEventListener("click", () => saveHostPower(true));
byId("settings-system").addEventListener("click", refreshHostPower);
for (const button of document.querySelectorAll(".open-system")) button.addEventListener("click", refreshHostPower);
refreshHostPower();
