"use strict";

const updateButton = byId("check-update");
const updateStatus = byId("update-status");
const releaseLink = byId("open-release");
const updateNotice = byId("update-notice");
const updateDownload = byId("update-download");
const installUpdate = byId("install-update");
const installNotice = byId("update-notice-install");
const noticeProgress = byId("update-notice-progress");
const updateInstaller = window.webkit?.messageHandlers?.relayInstallUpdate;
const autoUpdate = byId("auto-check-updates");
const day = 24 * 60 * 60 * 1000;
const updateRetry = 60 * 60 * 1000;
let lastUpdateCheck = 0;
let nextUpdateAttempt = 0;
let updateSnooze = loadPreference("updateSnooze", "");
let latestUpdate;
let updatePending = false;
let showUpdateResult = false;
let installing = false;

autoUpdate.checked = loadPreference("autoCheckUpdates", "true") !== "false";
autoUpdate.addEventListener("change", () => {
  storePreference("autoCheckUpdates", String(autoUpdate.checked));
  renderUpdateNotice();
  if (autoUpdate.checked) checkUpdates();
});

function renderUpdateNotice() {
  const [snoozedVersion, until] = updateSnooze.split(" ");
  const snoozed = snoozedVersion === latestUpdate?.latest && Number(until) > Date.now();
  const show = autoUpdate.checked && latestUpdate?.available && !snoozed;
  if (show) {
    updateDownload.href = latestUpdate.url;
    updateDownload.hidden = Boolean(updateInstaller && latestUpdate.installable);
    installNotice.hidden = !updateDownload.hidden;
    say(byId("update-notice-message"), "Version {version} is available.", { version: latestUpdate.latest });
  }
  updateNotice.hidden = !show;
}

function validUpdate(update) {
  return /^v\d+\.\d+\.\d+$/.test(update?.latest) &&
    /^https:\/\/github\.com\/shintonami\/AI_Relay\/releases\/(tag\/v\d+\.\d+\.\d+|download\/v\d+\.\d+\.\d+\/[A-Za-z0-9.-]+)$/.test(update.url);
}

function renderUpdateSettings() {
  if (!latestUpdate) return;
  let message = "You have the latest version.";
  if (latestUpdate.available) message = "Version {version} is available.";
  else if (latestUpdate.ahead) message = "Your version is newer than the latest published release.";
  say(updateStatus, message, { version: latestUpdate.latest });
  releaseLink.href = latestUpdate.url;
  releaseLink.hidden = !latestUpdate.available;
  installUpdate.hidden = !latestUpdate.available || !latestUpdate.installable || !updateInstaller;
}

for (const button of [installUpdate, installNotice]) {
  button.addEventListener("click", () => {
    if (!installing && latestUpdate?.available && latestUpdate.installable) {
      updateInstaller?.postMessage(`${document.documentElement.lang === "ru" ? "ru" : "en"} ${latestUpdate.latest}`);
    }
  });
}

if (updateInstaller) {
  window.relayUpdateProgress = (phase) => {
    const message = {
      downloading: "Downloading and verifying the update…",
      installing: "Installing the update. Relay will reopen shortly…",
      failed: "Could not install the update. Check again or open the release downloads.",
    }[phase];
    if (!message) return;
    installing = phase !== "failed";
    installUpdate.disabled = installNotice.disabled = installing;
    updateButton.disabled = installing || updatePending;
    say(updateStatus, message);
    say(noticeProgress, message);
    noticeProgress.hidden = false;
    if (!installing) updateDownload.hidden = false;
  };
}

byId("update-later").addEventListener("click", () => {
  if (!latestUpdate?.available) return;
  updateSnooze = `${latestUpdate.latest} ${Date.now() + day}`;
  storePreference("updateSnooze", updateSnooze);
  renderUpdateNotice();
});

async function checkUpdates(manual = false) {
  if (installing) return;
  if (manual) {
    showUpdateResult = true;
    updateButton.disabled = true;
    releaseLink.hidden = true;
    say(updateStatus, "Checking for updates…");
  }
  if (updatePending) return;
  if (!manual) {
    const now = Date.now();
    const checkedRecently = lastUpdateCheck <= now && now - lastUpdateCheck < day;
    if (!autoUpdate.checked || document.hidden || checkedRecently || now < nextUpdateAttempt) return;
  }

  updatePending = true;
  try {
    const response = await fetch("/api/update-check", { method: "POST", headers: controls, signal: AbortSignal.timeout(9000) });
    if (!response.ok) throw new Error();
    const update = await response.json();
    if (!validUpdate(update)) throw new Error();
    latestUpdate = update;
    lastUpdateCheck = Date.now();
    storePreference("cachedUpdate", JSON.stringify({ update, checkedAt: lastUpdateCheck }));
    nextUpdateAttempt = 0;
    renderUpdateNotice();
    if (!installing) renderUpdateSettings();
  } catch {
    nextUpdateAttempt = Date.now() + updateRetry;
    if (showUpdateResult && !installing) say(updateStatus, "Could not check for updates. Try again later.");
  } finally {
    updatePending = false;
    showUpdateResult = false;
    updateButton.disabled = installing;
  }
}

fetch("/api/version", { headers: controls })
  .then((response) => response.ok ? response.json() : null)
  .then((data) => {
    if (!data) return;
    byId("installed-version").textContent = "AI Relay " + data.version;
    if (latestUpdate) return;
    const cache = JSON.parse(loadPreference("cachedUpdate", "null"));
    if (cache?.update?.installed !== data.version || !validUpdate(cache.update) ||
        !Number.isFinite(cache.checkedAt) || cache.checkedAt > Date.now()) return;
    latestUpdate = cache.update;
    lastUpdateCheck = cache.checkedAt;
    renderUpdateNotice();
    renderUpdateSettings();
  })
  .catch(() => {});

updateButton.addEventListener("click", () => checkUpdates(true));
setTimeout(checkUpdates, 3000);
setInterval(() => {
  renderUpdateNotice();
  checkUpdates();
}, 15 * 60 * 1000);
document.addEventListener("visibilitychange", () => checkUpdates());
