"use strict";

const deviceEditor = byId("device-editor");
const deviceForm = byId("device-form");
const deviceNameField = byId("device-name");
const deviceAddressField = byId("device-address");
const deviceKeyField = byId("device-key");
const deviceSave = byId("device-save");
const deviceCancel = byId("device-cancel");
const deviceSetupGuide = byId("device-setup-guide");
let editingDevice;

document.addEventListener("relay-edit-device", (event) => showDeviceEditor(event.detail));
for (const button of document.querySelectorAll(".add-device")) {
  button.addEventListener("click", () => showDeviceEditor(null));
}

function showDeviceEditor(node) {
  editingDevice = node;
  deviceForm.reset();
  deviceNameField.value = node?.label || node?.name || "";
  byId("device-new-fields").hidden = Boolean(node);
  deviceAddressField.disabled = Boolean(node);
  deviceKeyField.disabled = Boolean(node);
  byId("device-editor-id").hidden = !node;
  say(byId("device-editor-id"), node ? "Client ID stays {id}." : "", { id: node?.name });
  say(byId("device-editor-title"), node ? "Rename device" : "Add a device");
  say(deviceSave, node ? "Save name" : "Connect device");
  say(byId("device-editor-status"), "");
  deviceEditor.showModal();
}

deviceCancel.addEventListener("click", () => deviceEditor.close());
deviceEditor.addEventListener("cancel", (event) => {
  if (deviceSave.disabled) event.preventDefault();
});
deviceEditor.addEventListener("close", () => deviceForm.reset());
deviceSetupGuide.addEventListener("click", () => {
  deviceEditor.close();
  openGuide("devices");
});

const deviceErrors = {
  invalid_address: "Enter the HTTPS address shown by Tailscale Serve.",
  invalid_label: "Enter a device name of 1 to 64 characters.",
  invalid_key: "Choose a valid Relay device key file.",
  key_rejected: "The device rejected this key. Choose the key from that computer.",
  unreachable: "The device did not respond. Check Tailscale and AI Relay on that computer.",
  already_connected: "This device is already connected. Use Rename to change its name.",
  not_found: "This device is no longer available.",
};

deviceForm.addEventListener("submit", async (event) => {
  event.preventDefault();
  const status = byId("device-editor-status");
  const node = editingDevice;
  const label = deviceNameField.value.trim();
  if (!label || [...label].length > 64) {
    say(status, deviceErrors.invalid_label);
    return;
  }
  const file = deviceKeyField.files[0];
  if (!node && (!file || file.size >= 128)) {
    say(status, deviceErrors.invalid_key);
    return;
  }
  deviceSave.disabled = deviceCancel.disabled = deviceSetupGuide.disabled = true;
  say(status, node ? "Saving name…" : "Checking the connection…");
  try {
    const body = node ? { label } : { label, address: deviceAddressField.value.trim(), key: await file.text() };
    const response = await fetch(node ? `/api/devices/${encodeURIComponent(node.name)}` : "/api/devices", {
      method: node ? "PATCH" : "POST",
      headers: { ...controls, "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    if (!response.ok) {
      const result = await response.json().catch(() => null);
      say(status, deviceErrors[result?.error] || "Could not save this device.");
      return;
    }
    deviceEditor.close();
    if (guide.open) guide.close();
    selectTab(byId("tab-connection"));
    byId("tab-connection").focus();
    say(byId("device-result"), node ? "Device renamed." : "Device connected.");
    await refreshNodes();
    await refresh();
  } catch {
    say(status, "Could not save this device.");
  } finally {
    deviceSave.disabled = deviceCancel.disabled = deviceSetupGuide.disabled = false;
  }
});
