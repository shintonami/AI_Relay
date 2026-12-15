"use strict";

const byId = (id) => document.getElementById(id);
const model = byId("model");
const send = byId("send");
const stop = byId("stop");
const answer = byId("answer");
const chatStatus = byId("chat-status");
const apiURL = byId("api-url");
let active;
const historyList = byId("history");
const clearHistory = byId("clear-history");
const history = [];
const tokenUsage = byId("token-usage");
let latestUsage;
function usageText(usage) {
  const count = (value) => Number.isSafeInteger(value) && value >= 0 ? value : t("Unavailable");
  const tokens = t("Input: {input} tokens · Output: {output} tokens", {
    input: count(usage.prompt_tokens), output: count(usage.completion_tokens),
  });
  const output = usage.completion_tokens;
  const seconds = usage.elapsedSeconds;
  const rate = Number.isSafeInteger(output) && output >= 0 && seconds > 0 ? output / seconds : NaN;
  const speed = Number.isFinite(rate)
    ? t("Average request speed: {rate} tok/s", { rate: new Intl.NumberFormat(language, { maximumFractionDigits: 1 }).format(rate) })
    : t("Average request speed unavailable");
  return `${tokens} · ${speed}`;
}

function showUsage(usage) {
  latestUsage = usage;
  tokenUsage.hidden = !usage;
  tokenUsage.textContent = usage ? usageText(usage) : "";
}

function renderHistory() {
  clearHistory.disabled = Boolean(active) || history.length === 0;
  byId("history-empty").hidden = history.length > 0;
  historyList.replaceChildren(...history.map((entry) => {
    const item = document.createElement("details");
    const title = document.createElement("summary");
    title.textContent = [entry.model, entry.started.toLocaleTimeString(language),
      t(entry.status, entry.values)].join(" · ");
    const prompt = document.createElement("pre");
    prompt.textContent = entry.prompt;
    item.append(title, prompt);
    if (entry.answer) {
      const response = document.createElement("pre");
      response.textContent = entry.answer;
      item.append(response);
    }
    if (entry.usage) {
      const stats = document.createElement("p");
      stats.textContent = usageText(entry.usage);
      item.append(stats);
    }
    return item;
  }));
}

clearHistory.addEventListener("click", () => {
  if (!history.length || !window.confirm(t("Clear this session history?"))) return;
  history.length = 0;
  answer.textContent = "";
  answer.hidden = true;
  showUsage(undefined);
  say(chatStatus, "");
  say(byId("routing-target"), "");
  renderHistory();
});

apiURL.value = new URL("/v1", location.href).href;

async function responseError(response) {
  const body = await response.json().catch(() => null);
  const known = {
    queue_busy: "The generation queue is busy. Try again shortly.",
    upstream_error: "The model server is unavailable. Check the Relay connection.",
    upstream_timeout: "The model server timed out.",
    engine_busy: "The model engine is unloading models. Try again shortly.",
    model_not_found: "The selected model or device was not found.",
    request_canceled: "Generation was stopped in Relay.",
  };
  const error = new Error();
  error.messageKey = known[body?.error?.type] ||
    (response.status === 404 ? "The selected model or device was not found." : "Request failed (HTTP {status}).");
  error.values = { status: response.status };
  return error;
}

async function refresh() {
  const health = byId("health");
  const inventory = byId("inventory");
  const list = byId("models");
  const refreshButton = byId("refresh");
  const previous = model.value;
  refreshButton.disabled = true;
  say(inventory, "Loading models…");
  const healthCheck = fetch("/healthz", { cache: "no-store", signal: AbortSignal.timeout(8000) })
    .then((response) => response.ok)
    .catch(() => false)
    .then((online) => {
      health.dataset.online = String(online);
      say(health, online ? "Relay online" : "Relay unavailable");
    });
  try {
    const response = await fetch("/v1/models", { cache: "no-store", signal: AbortSignal.timeout(8000) });
    if (!response.ok) throw await responseError(response);
    const { data } = await response.json();
    inventoryModels = data;
    updateMetricNodes(data);
    updateRoutingOptions(data);
    model.replaceChildren(localizedOption("Select a model", ""));
    list.replaceChildren();
    for (const item of data) {
      model.add(new Option(item.id, item.id));
      const card = document.createElement("button");
      card.type = "button";
      card.className = "model";
      const label = document.createElement("strong");
      label.textContent = item.id;
      const node = document.createElement("small");
      if (item.id.includes("::")) {
        node.dataset.deviceId = item.id.split("::")[0];
        node.textContent = deviceTitle(node.dataset.deviceId);
      }
      else { node.dataset.i18n = "Local"; node.textContent = t("Local"); }
      card.append(label, node);
      card.addEventListener("click", () => {
        if (active) return;
        model.value = item.id;
        updateControls();
        selectTab(byId("tab-requests"));
        byId("prompt").focus();
      });
      list.append(card);
    }
    if (data.some((item) => item.id === previous)) model.value = previous;
    else if (data.length === 1) model.value = data[0].id;
    updateClientModels(data);
    say(inventory, data.length ? "{count} available" : "No models available.", { count: data.length });
  } catch (error) {
    inventoryModels = [];
    list.replaceChildren();
    model.replaceChildren(localizedOption("Select a model", ""));
    updateClientModels([]);
    say(inventory, error.messageKey || "Could not load models.", error.values);
  } finally {
    await healthCheck;
    refreshButton.disabled = false;
    updateControls();
  }
}

function updateControls() {
  model.disabled = Boolean(active) || model.options.length < 2;
  send.disabled = Boolean(active) || !model.value;
  stop.hidden = !active;
}

async function readEvents(response) {
  const reader = response.body.pipeThrough(new TextDecoderStream()).getReader();
  let pending = "";
  let usage;
  try {
    while (true) {
      const { value, done } = await reader.read();
      if (done) throw messageError("The stream ended before generation finished.");
      pending += value;
      let boundary;
      while ((boundary = /\r?\n\r?\n/.exec(pending))) {
        const event = pending.slice(0, boundary.index);
        pending = pending.slice(boundary.index + boundary[0].length);
        const data = event.split(/\r?\n/).filter((line) => line.startsWith("data:"))
          .map((line) => line.slice(5).replace(/^ /, "")).join("\n");
        if (!data) continue;
        if (data === "[DONE]") return { usage, finishedAt: performance.now() };
        const chunk = JSON.parse(data);
        if (chunk.usage) usage = chunk.usage;
        if (chunk.error) throw messageError("The model returned an error.");
        const text = chunk.choices?.[0]?.delta?.content;
        if (typeof text === "string" && text) {
          if (answer.hidden) say(chatStatus, "Receiving answer…");
          answer.hidden = false;
          answer.textContent += text;
        }
      }
    }
  } finally {
    await reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}

byId("chat").addEventListener("submit", async (event) => {
  event.preventDefault();
  const prompt = byId("prompt").value.trim();
  if (!model.value || !prompt || active) return;
  active = new AbortController();
  const { signal } = active;
  const entry = { model: model.value, prompt, started: new Date() };
  showUsage(undefined);
  say(byId("routing-target"), "");
  answer.textContent = "";
  answer.hidden = true;
  say(chatStatus, "Waiting for the first text…");
  updateControls();
  clearHistory.disabled = true;
  try {
    const startedAt = performance.now();
    const response = await fetch("/v1/chat/completions", {
      method: "POST",
      headers: { "Content-Type": "application/json", "X-Relay-Client": "interactive" },
      body: JSON.stringify({ model: entry.model, messages: [{ role: "user", content: prompt }], stream: true, stream_options: { include_usage: true } }),
      signal,
    });
    const target = response.headers.get("X-Relay-Target");
    if (target) entry.target = target;
    if (!response.ok) throw await responseError(response);
    const { usage, finishedAt } = await readEvents(response);
    showUsage({
      prompt_tokens: usage?.prompt_tokens,
      completion_tokens: usage?.completion_tokens,
      elapsedSeconds: (finishedAt - startedAt) / 1000,
    });
    entry.status = answer.hidden ? "No text returned." : "Complete";
  } catch (error) {
    entry.status = signal.aborted ? "Stopped" : (error.messageKey || "Generation failed.");
    entry.values = error.values;
  } finally {
    entry.answer = answer.textContent;
    entry.usage = latestUsage;
    say(chatStatus, entry.status, entry.values);
    if (entry.target) say(byId("routing-target"), "Routed to {target}", { target: entry.target });
    history.unshift(entry);
    if (history.length > 10) history.pop();
    active = undefined;
    renderHistory();
    updateControls();
  }
});

stop.addEventListener("click", () => active?.abort());
model.addEventListener("change", updateControls);
byId("refresh").addEventListener("click", refresh);
byId("copy").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(apiURL.value);
    say(byId("copy-status"), "Copied");
  } catch {
    apiURL.focus();
    apiURL.select();
    say(byId("copy-status"), "URL selected. Copy it manually.");
  }
});

const controls = { "X-Relay-Control": "1" };
let taskRefreshPending = false;
async function refreshTasks() {
  if (taskRefreshPending) return;
  taskRefreshPending = true;
  const panel = byId("tasks-panel");
  const status = byId("tasks-status");
  try {
    const response = await fetch("/api/tasks", { headers: controls, signal: AbortSignal.timeout(3000) });
    if (response.status === 403) return;
    if (!response.ok) throw new Error("Could not load active generations.");
    const tasks = await response.json();
    panel.hidden = false;
    say(status, tasks.length ? "{count} running" : "No active generations.", { count: tasks.length });
    const list = byId("tasks");
    const ids = JSON.stringify([language, ...tasks.map((task) => task.id)]);
    if (list.dataset.ids === ids) return;
    list.dataset.ids = ids;
    list.replaceChildren(...tasks.map((task) => {
      const row = document.createElement("div");
      row.className = "task";
      const title = document.createElement("span");
      title.textContent = `${task.model} · ${new Date(task.started_at).toLocaleTimeString(language)}`;
      const cancel = document.createElement("button");
      cancel.dataset.i18n = "Stop";
      cancel.textContent = t("Stop");
      cancel.addEventListener("click", async () => {
        cancel.disabled = true;
        try {
          const response = await fetch(`/api/tasks/${encodeURIComponent(task.id)}`, { method: "DELETE", headers: controls, signal: AbortSignal.timeout(3000) });
          if (!response.ok && response.status !== 404) throw new Error("Could not stop generation.");
          await refreshTasks();
        } catch {
          say(status, "Could not stop generation.");
          cancel.disabled = false;
        }
      });
      row.append(title, cancel);
      return row;
    }));
    document.dispatchEvent(new Event("relay-nodes-updated"));
  } catch {
    say(status, "Could not load active generations.");
  } finally {
    taskRefreshPending = false;
  }
}
refreshTasks();
setInterval(refreshTasks, 1000);

const metricsNode = byId("metrics-node");
const unloadModels = byId("unload-models");
const unloadStatus = byId("unload-status");
const unloadDialog = byId("unload-dialog");
let unloadTarget;
let metricsPending = false;
let knownNodes = [];
let inventoryModels = [];
let nodeRequest;
let renderedNodes;
let metricNodeChosen = false;
const samples = new Map();

function deviceTitle(id) {
  return id === "local" ? t("Local") : knownNodes.find((node) => node.name === id)?.label || id;
}

unloadModels.addEventListener("click", () => {
  const node = metricsNode.value;
  if (!node) return;
  const device = node === "local" ? t("This device") : deviceTitle(node);
  unloadTarget = { node, device };
  say(byId("unload-detail"), "Unload all models from memory on {device}?", { device });
  unloadDialog.showModal();
});
byId("unload-cancel").addEventListener("click", () => unloadDialog.close());
byId("unload-confirm").addEventListener("click", async () => {
  const { node, device } = unloadTarget;
  unloadDialog.close();
  unloadModels.disabled = true;
  unloadStatus.hidden = false;
  say(unloadStatus, "Unloading models on {device}…", { device });
  try {
    const response = await fetch(`/api/nodes/${encodeURIComponent(node)}/unload`, {
      method: "POST", headers: controls, signal: AbortSignal.timeout(20000),
    });
    const failure = "Could not free model memory on {device}.";
    const result = await response.json().catch(() => null);
    const messages = {
      busy: "A request is running on {device}. Try again when it finishes.",
      unknown_node: "The selected device is no longer available.",
      unsupported: "Model unloading is unavailable on {device}. Update Relay or check your model engine.",
      still_loaded: "Some model memory on {device} may still be in use. Try again shortly.",
    };
    const message = response.ok && Number.isInteger(result?.unloaded)
      ? result.unloaded > 0 ? "Models unloaded on {device}." : "No models are loaded on {device}."
      : messages[result?.error] || failure;
    say(unloadStatus, message, { device });
  } catch {
    say(unloadStatus, "Could not free model memory on {device}.", { device });
  } finally {
    unloadModels.disabled = false;
    if (metricsNode.value === node) refreshMetrics();
  }
});

async function refreshNodes() {
  nodeRequest?.abort();
  const request = new AbortController();
  nodeRequest = request;
  const timeout = setTimeout(() => request.abort(new Error("Device status timed out")), 7000);
  try {
    const response = await fetch("/api/nodes", { cache: "no-store", signal: request.signal });
    if (!response.ok) throw new Error();
    const nodes = await response.json();
    if (nodeRequest !== request) return;
    knownNodes = nodes;
    for (const label of byId("models").querySelectorAll("[data-device-id]")) {
      label.textContent = deviceTitle(label.dataset.deviceId);
    }
    updateMetricNodes(inventoryModels);
    const signature = JSON.stringify([language, nodes]);
    if (signature === renderedNodes) return;
    renderedNodes = signature;
    byId("device-list").replaceChildren(...knownNodes.map((node) => {
      const card = document.createElement("button");
      card.type = "button";
      card.className = "model device-choice";
      card.dataset.node = node.name;
      card.setAttribute("aria-pressed", String(metricsNode.value === node.name));
      const name = document.createElement("strong");
      name.textContent = deviceTitle(node.name);
      const state = document.createElement("span");
      state.className = "device-state";
      state.dataset.online = String(node.reachable);
      state.textContent = node.reachable ? t("{count} available", { count: node.models }) : t("Endpoint unavailable");
      card.append(name, state);
      card.addEventListener("click", () => {
        metricsNode.value = node.name;
        metricsNode.dispatchEvent(new Event("change"));
      });
      return card;
    }));
    byId("connection-devices").replaceChildren(...knownNodes.map((node) => {
      const row = document.createElement("div");
      row.className = "metric device-row";
      const name = document.createElement("strong");
      name.textContent = deviceTitle(node.name);
      const mode = document.createElement("small");
      mode.className = "muted";
      mode.textContent = t(node.name === "local" ? "This device" : node.secure ? "HTTPS with device key" : "Trusted network endpoint");
      const state = document.createElement("strong");
      state.className = "device-state";
      state.dataset.online = String(node.reachable);
      state.textContent = node.reachable ? t("{count} available", { count: node.models }) : t("Endpoint unavailable");
      const identity = document.createElement("div");
      identity.className = "connection-identity";
      identity.append(name, mode);
      if (node.endpoint) {
        const endpoint = document.createElement("small");
        endpoint.className = "muted";
        endpoint.textContent = node.endpoint;
        identity.append(endpoint);
      }
      const actions = document.createElement("div");
      actions.className = "device-actions";
      actions.append(state);
      if (node.name !== "local" && node.secure) {
        const id = document.createElement("small");
        id.className = "muted";
        id.textContent = t("Client ID: {id}", { id: node.name });
        identity.append(id);
        const rename = document.createElement("button");
        rename.type = "button";
        rename.textContent = t("Rename");
        rename.addEventListener("click", () => document.dispatchEvent(new CustomEvent("relay-edit-device", { detail: node })));
        actions.append(rename);
      }
      row.append(identity, actions);
      return row;
    }));
    document.dispatchEvent(new Event("relay-nodes-updated"));
  } catch {
    if (nodeRequest !== request) return;
    renderedNodes = undefined;
    byId("device-list").textContent = t("Device status unavailable.");
    byId("connection-devices").textContent = t("Device status unavailable.");

  } finally {
    clearTimeout(timeout);
    if (nodeRequest === request) nodeRequest = undefined;
  }
}

const chart = byId("load-chart");
const chartRange = byId("chart-range");
const legend = byId("chart-legend");
const chartPoint = byId("chart-point");
const series = [
  { label: "CPU", color: "--chart-cpu", dash: [] },
  { label: "RAM", color: "--chart-ram", dash: [7, 4] },
  { label: "GPU activity", color: "--chart-gpu", dash: [2, 4] },
  { label: "GPU memory", color: "--chart-vram", dash: [10, 4, 2, 4] },
];
const hiddenSeries = new Set();
let chartFrame;
let metricsAvailable = false;

function renderLegend() {
  legend.replaceChildren(...series.map(({ label, color }, index) => {
    const button = document.createElement("button");
    button.type = "button";
    button.style.color = `var(${color})`;
    button.textContent = t(label);
    button.setAttribute("aria-pressed", String(!hiddenSeries.has(index)));
    button.addEventListener("click", () => {
      if (hiddenSeries.has(index)) hiddenSeries.delete(index);
      else hiddenSeries.add(index);
      button.setAttribute("aria-pressed", String(!hiddenSeries.has(index)));
      renderTrend(metricsNode.value);
    });
    return button;
  }));
}

function renderTrend(node) {
  const end = Date.now();
  const start = end - Number(chartRange.value) * 1000;
  const values = (samples.get(node) || []).filter(({ time }) => time >= start);
  byId("trend").hidden = !metricsAvailable || !values.length;
  if (byId("trend").hidden) {
    chartFrame = undefined;
    return;
  }
  const width = chart.clientWidth;
  const height = chart.clientHeight;
  if (width < 90 || height < 60) return;
  const scale = window.devicePixelRatio || 1;
  chart.width = Math.round(width * scale);
  chart.height = Math.round(height * scale);
  const ctx = chart.getContext("2d");
  if (!ctx) return;
  ctx.scale(scale, scale);
  const left = 39;
  const right = width - 12;
  const top = 10;
  const bottom = height - 23;
  const x = (time) => left + (time - start) / (end - start) * (right - left);
  const y = (value) => bottom - Math.max(0, Math.min(100, value)) / 100 * (bottom - top);
  chartFrame = { values, x };
  ctx.font = "11px system-ui";
  const colors = getComputedStyle(chart);
  ctx.fillStyle = colors.getPropertyValue("--muted").trim();
  ctx.strokeStyle = colors.getPropertyValue("--grid").trim();
  for (const tick of [0, 25, 50, 75, 100]) {
    const row = y(tick);
    ctx.fillText(`${tick}%`, 0, row + 4);
    ctx.beginPath();
    ctx.moveTo(left, row);
    ctx.lineTo(right, row);
    ctx.stroke();
  }
  ctx.fillText(t("{minutes} min ago", { minutes: Number(chartRange.value) / 60 }), left, height - 4);
  ctx.textAlign = "right";
  ctx.fillText(t("Now"), right, height - 4);

  series.forEach(({ color, dash }, index) => {
    if (hiddenSeries.has(index)) return;
    ctx.strokeStyle = ctx.fillStyle = colors.getPropertyValue(color).trim();
    ctx.lineWidth = 2;
    ctx.setLineDash(dash);
    ctx.beginPath();
    let previous;
    for (const sample of values) {
      const value = sample.metrics[index];
      if (!Number.isFinite(value)) {
        previous = undefined;
        continue;
      }
      const px = x(sample.time);
      const py = y(value);
      if (previous && sample.time - previous.time <= sample.step * 2.5) ctx.lineTo(px, py);
      else ctx.moveTo(px, py);
      previous = sample;
    }
    ctx.stroke();
    if (previous) {
      ctx.setLineDash([]);
      ctx.beginPath();
      ctx.arc(x(previous.time), y(previous.metrics[index]), 2.7, 0, Math.PI * 2);
      ctx.fill();
    }
  });
}

chart.addEventListener("pointermove", (event) => {
  if (!chartFrame?.values.length) return;
  const bounds = chart.getBoundingClientRect();
  const dx = (event.clientX - bounds.left) * chart.clientWidth / bounds.width;
  const { values, x } = chartFrame;
  const sample = values.reduce((best, row) => Math.abs(x(row.time) - dx) < Math.abs(x(best.time) - dx) ? row : best);
  if (Math.abs(x(sample.time) - dx) > 24) {
    chartPoint.hidden = true;
    return;
  }
  chartPoint.textContent = [new Date(sample.time).toLocaleTimeString(language), ...series.flatMap(({ label }, index) => {
    const value = sample.metrics[index];
    return !hiddenSeries.has(index) && Number.isFinite(value) ? [`${t(label)} ${Math.round(value)}%`] : [];
  })].join(" · ");
  chartPoint.hidden = false;
});
chart.addEventListener("pointerleave", () => { chartPoint.hidden = true; });
new ResizeObserver(() => renderTrend(metricsNode.value)).observe(chart);
function updateMetricNodes(models) {
  const selected = metricsNode.value;
  const nodes = new Set(["local", ...knownNodes.map((node) => node.name)]);
  for (const { id } of models) {
    if (id.includes("::")) nodes.add(id.split("::")[0]);
  }
  if (selected) nodes.add(selected);
  const options = [...nodes].map((node) => node === "local" ? localizedOption("Local", node) : new Option(deviceTitle(node), node));
  if (options.length !== metricsNode.options.length || options.some((option, index) => {
    const current = metricsNode.options[index];
    return option.value !== current.value || option.text !== current.text;
  })) metricsNode.replaceChildren(...options);
  if (metricNodeChosen || selected !== "local") metricsNode.value = selected;
  else if (!models.some(({ id }) => !id.includes("::")) && nodes.size > 1) metricsNode.selectedIndex = 1;
  markMetricNode();
}
function metric(title, text, percent) {
  const card = document.createElement("div");
  card.className = "metric";
  const label = document.createElement("strong");
  label.textContent = title;
  const value = document.createElement("span");
  value.textContent = text;
  card.append(label, value);
  if (Number.isFinite(percent)) {
    const bar = document.createElement("progress");
    bar.max = 100;
    bar.value = percent;
    bar.setAttribute("aria-label", title);
    card.append(bar);
  }
  return card;
}
async function refreshMetrics() {
  if (metricsPending) return;
  metricsPending = true;
  const node = metricsNode.value;
  const status = byId("metrics-status");
  const items = byId("metrics");
  try {
    const res = await fetch(`/api/metrics?node=${encodeURIComponent(node)}`, { cache: "no-store", signal: AbortSignal.timeout(4500) });
    if (!res.ok) throw new Error("Hardware readings unavailable.");
    const data = await res.json();
    if (metricsNode.value !== node) return;
    const percent = (value) => Number.isFinite(value) ? `${value.toFixed(0)}%` : t("Unavailable");
    const gib = (value) => (value / (1024 ** 3)).toFixed(1);
    const cards = [
      metric(t("CPU"), percent(data.cpu_percent), data.cpu_percent),
      metric(t("RAM"), data.memory_total_bytes ? `${gib(data.memory_used_bytes ?? 0)} / ${gib(data.memory_total_bytes)} ${t("GiB")}` : t("Unavailable"),
        data.memory_total_bytes ? 100 * (data.memory_used_bytes ?? 0) / data.memory_total_bytes : null),
    ];
    for (const gpu of data.gpus ?? []) {
      const details = [percent(gpu.utilization_percent)];
      if (gpu.temperature_c != null) details.push(`${gpu.temperature_c} °C`);
      cards.push(metric(gpu.name, details.join(" · "), gpu.utilization_percent));
      if (gpu.memory_used_mib != null && gpu.memory_total_mib > 0) {
        cards.push(metric(t("GPU memory"), `${gpu.memory_used_mib} / ${gpu.memory_total_mib} ${t("MiB VRAM")}`,
          100 * gpu.memory_used_mib / gpu.memory_total_mib));
      }
    }
    items.replaceChildren(...cards);
    const current = samples.get(node) || [];
    const now = Date.now();
    const gpu = data.gpus?.[0];
    current.push({ time: now, step: Number(samplePeriod.value), metrics: [data.cpu_percent,
      data.memory_total_bytes ? 100 * (data.memory_used_bytes ?? 0) / data.memory_total_bytes : null,
      gpu?.utilization_percent,
      gpu?.memory_total_mib > 0 && gpu.memory_used_mib != null ? 100 * gpu.memory_used_mib / gpu.memory_total_mib : null] });
    while (current.length && current[0].time < now - 900000) current.shift();
    samples.set(node, current);
    metricsAvailable = true;
    renderTrend(node);
    status.textContent = [data.os, t("Updated {time}", { time: new Date().toLocaleTimeString(language) }),
      ...(data.gpus?.length ? [] : [t("GPU readings unavailable")])].join(" · ");
  } catch {
    if (metricsNode.value === node) {
      items.replaceChildren();
      metricsAvailable = false;
      byId("trend").hidden = true;
      chartPoint.hidden = true;
      status.textContent = t("Hardware readings unavailable. Check the selected Relay node.");
    }
  } finally {
    metricsPending = false;
    if (metricsNode.value !== node) refreshMetrics();
  }
}
function markMetricNode() {
  for (const button of byId("device-list").querySelectorAll(".device-choice")) {
    button.setAttribute("aria-pressed", String(button.dataset.node === metricsNode.value));
  }
}
metricsNode.addEventListener("change", () => {
  metricNodeChosen = true;
  markMetricNode();
  metricsAvailable = false;
  byId("metrics").replaceChildren();
  byId("trend").hidden = true;
  chartPoint.hidden = true;
  byId("metrics-status").textContent = t("Reading hardware…");
  refreshMetrics();
});
const samplePeriod = byId("sample-period");
const glassLevel = byId("glass-level");
function loadPreference(key, fallback) {
  try { return localStorage.getItem(`relay.${key}`) ?? fallback; }
  catch { return fallback; }
}
function storePreference(key, value) {
  try { localStorage.setItem(`relay.${key}`, value); }
  catch { /* Changes remain active for this window. */ }
}
const theme = byId("interface-theme");
const nativeTheme = window.webkit?.messageHandlers?.relayTheme;
const windowTheme = window.webkit?.messageHandlers?.relayWindowTheme;
const systemTheme = matchMedia("(prefers-color-scheme: light)");
const savedTheme = nativeTheme ? window.relaySavedTheme : loadPreference("theme", "dark");
theme.value = ["dark", "graphite", "light", "system"].includes(savedTheme) ? savedTheme : "dark";
function applyTheme() {
  const resolvedTheme = theme.value === "system" ?
    (systemTheme.matches ? "light" : "dark") : theme.value;
  document.documentElement.dataset.theme = resolvedTheme;
  windowTheme?.postMessage(resolvedTheme);
  renderTrend(metricsNode.value);
}
theme.addEventListener("change", () => {
  if (nativeTheme) nativeTheme.postMessage(theme.value);
  else storePreference("theme", theme.value);
  applyTheme();
});
systemTheme.addEventListener("change", applyTheme);
const savedRange = loadPreference("chartRange", "60");
if (["60", "300", "900"].includes(savedRange)) chartRange.value = savedRange;
const savedPeriod = loadPreference("samplePeriod", "2000");
if (["1000", "2000", "5000"].includes(savedPeriod)) samplePeriod.value = savedPeriod;
const initialGlass = loadPreference("reduceGlass", "false") === "true" ? "0" : "24";
const savedGlass = Number(loadPreference("glassLevel", initialGlass));
if (Number.isInteger(savedGlass) && savedGlass >= 0 && savedGlass <= 60) glassLevel.value = savedGlass;
function applyGlass() {
  const transparency = Number(glassLevel.value);
  document.documentElement.style.setProperty("--glass-opacity", (100 - transparency) + "%");
  document.documentElement.toggleAttribute("data-solid-panels", transparency === 0);
  byId("glass-value").textContent = transparency + "%";
}
applyGlass();
glassLevel.addEventListener("input", applyGlass);
glassLevel.addEventListener("change", () => storePreference("glassLevel", glassLevel.value));
chartRange.addEventListener("change", () => {
  storePreference("chartRange", chartRange.value);
  chartPoint.hidden = true;
  renderTrend(metricsNode.value);
});
let metricsTimer;
function updateMetricsTimer() {
  clearInterval(metricsTimer);
  refreshMetrics();
  metricsTimer = setInterval(refreshMetrics, Number(samplePeriod.value));
}
samplePeriod.addEventListener("change", () => {
  storePreference("samplePeriod", samplePeriod.value);
  updateMetricsTimer();
});
applyTheme();
renderLegend();
updateMetricsTimer();


const tabs = [...document.querySelectorAll('[role="tab"]')];
const hardware = byId("hardware-panel");
const hardwareHome = document.createComment("hardware panel");
hardware.before(hardwareHome);
function selectTab(selected) {
  if (selected.id === "tab-requests") byId("request-hardware").append(hardware);
  else if (hardware.parentElement !== hardwareHome.parentElement) hardwareHome.after(hardware);
  for (const tab of tabs) {
    const current = tab === selected;
    tab.setAttribute("aria-selected", String(current));
    tab.tabIndex = current ? 0 : -1;
    byId(tab.getAttribute("aria-controls")).hidden = !current;
  }
  window.scrollTo(0, 0);
}
tabs.forEach((tab, index) => {
  tab.addEventListener("click", () => selectTab(tab));
  tab.addEventListener("keydown", (event) => {
    const target = {
      ArrowLeft: tabs[(index + tabs.length - 1) % tabs.length],
      ArrowRight: tabs[(index + 1) % tabs.length],
      ArrowUp: tabs[(index + tabs.length - 1) % tabs.length],
      ArrowDown: tabs[(index + 1) % tabs.length],
      Home: tabs[0],
      End: tabs[tabs.length - 1],
    }[event.key];
    if (!target) return;
    event.preventDefault();
    selectTab(target);
    target.focus();
  });
});

const clientModel = byId("client-model");
const copyModel = byId("copy-model");
const copyModelStatus = byId("copy-model-status");
function updateClientModels(models) {
  const previous = clientModel.value;
  clientModel.replaceChildren(localizedOption("Select a model", ""),
    ...models.map(({ id }) => new Option(id, id)));
  clientModel.value = models.some(({ id }) => id === previous) ? previous : model.value;
  clientModel.disabled = !models.length;
  byId("export-opencode").disabled = !models.length;
  document.dispatchEvent(new Event("relay-models-updated"));
  copyModel.disabled = !clientModel.value;
  say(copyModelStatus, "");
}
clientModel.addEventListener("change", () => {
  copyModel.disabled = !clientModel.value;
  say(copyModelStatus, "");
});
copyModel.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(clientModel.value);
    say(copyModelStatus, "Copied");
  } catch {
    say(copyModelStatus, "Model ID: {id}", { id: clientModel.value });
  }
});
setupLanguage(() => {
  renderHistory();
  renderLegend();
  renderTrend(metricsNode.value);
  showUsage(latestUsage);
  refreshNodes();
  refreshMetrics();
  refreshTasks();
});
refresh();

refreshNodes();
setInterval(refreshNodes, 10000);

const routingPrimary = byId("routing-primary");
const routingFallback = byId("routing-fallback");

function updateRoutingOptions(models) {
  for (const [select, empty] of [[routingPrimary, "Automatic routing disabled"], [routingFallback, "No fallback"]]) {
    const chosen = select.value;
    const ids = new Set(models.map(({ id }) => id).filter((id) => id !== "relay-auto"));
    if (chosen) ids.add(chosen);
    select.replaceChildren(localizedOption(empty, ""), ...[...ids].map((id) => new Option(id, id)));
    select.value = chosen;
  }
}

async function loadRouting() {
  try {
    const response = await fetch("/api/routing", { headers: controls });
    if (!response.ok) return;
    const profile = await response.json();
    for (const [select, value] of [[routingPrimary, profile.primary], [routingFallback, profile.fallback]]) {
      if (value && !Array.from(select.options).some((option) => option.value === value)) select.add(new Option(value, value));
      select.value = value || "";
    }
    byId("routing-panel").hidden = false;
  } catch {
    // Older servers can still use the dashboard without routing controls.
  }
}

byId("routing-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const button = event.submitter;
  button.disabled = true;
  try {
    const response = await fetch("/api/routing", {
      method: "PUT",
      headers: { ...controls, "Content-Type": "application/json" },
      body: JSON.stringify({ primary: routingPrimary.value, fallback: routingPrimary.value ? routingFallback.value : "" }),
    });
    if (!response.ok) throw new Error();
    if (!routingPrimary.value) routingFallback.value = "";
    say(byId("routing-status"), "Routing saved.");
    await refresh();
  } catch {
    say(byId("routing-status"), "Could not save routing. Choose two different models or leave the fallback empty.");
  } finally {
    button.disabled = false;
  }
});
updateRoutingOptions(inventoryModels);
loadRouting();
