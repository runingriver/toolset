// The listeners belong to this dialog, separate from the global LogID history.
(() => {
  const dialog = $("#discovery");
  const entries = new Map();
  const chosen = new Set();
  let target,
    capturing = false,
    frame;
  const limit = 300;
  const filters = dialog.querySelectorAll(".discovery-filters input");
  // Fetch/XHR can also load static assets. Prefer explicit response types over
  // file extensions so an API returning JSON for a path like /info.js survives.
  function isStaticAsset(path, headers) {
    const type =
      headers
        ?.find((h) => h.name.toLowerCase() === "content-type")
        ?.value?.split(";")[0]
        .trim()
        .toLowerCase() || "";
    if (/^(image|audio|video|font)\//.test(type)) return true;
    if (
      /^(text\/css|(?:text|application)\/(?:x-)?(?:java|ecma)script|application\/(?:wasm|font-woff|vnd\.ms-fontobject))$/.test(
        type,
      )
    )
      return true;
    if (/(?:\/|\+)(?:json|xml)$/.test(type)) return false;
    return /\.(?:[cm]?js|css|(?:js|css)\.map|png|jpe?g|gif|svgz?|webp|avif|bmp|ico|tiff?|woff2?|ttf|otf|eot|mp[34]|webm|wav|ogg|m4[av]|mov|wasm)$/i.test(
      path,
    );
  }
  const coversHost = (host) =>
    !domains.length || domains.some((d) => host.includes(d.trim()));
  // Empty path rules capture all requests, but still allow adding a path.
  function ruleState(entry) {
    if (!coversHost(entry.host)) return { label: "域名未匹配" };
    const group = currentGroup();
    if (group && !group.paths.includes(entry.path) && paths.includes(entry.path))
      return { label: "已监听，未加入当前组", covered: true };
    if (!paths.length) return { label: "全部捕获", covered: true };
    const key = entry.host + entry.path;
    const matches = paths.filter((path) => key.includes(path.trim()));
    if (!matches.length) return { label: "未监听" };
    const active = matches.filter((path) => !excluded.includes(path));
    if (!active.length) return { label: "已隐藏", covered: true };
    const exact = active.includes(entry.path);
    return { label: exact ? "已监听" : "规则覆盖", covered: true, exact };
  }

  const selected = () => [...chosen].map((key) => entries.get(key));
  const outsideHosts = () => [
    ...new Set(
      selected()
        .map((e) => e.host)
        .filter((host) => !coversHost(host)),
    ),
  ];

  function refreshActions() {
    const extra = outsideHosts();
    const count = new Set(selected().map((e) => e.path)).size;
    $("#extra").hidden = !extra.length;
    $("#extra span").textContent =
      "同时添加域名 " + extra.join("、") + "（适用于所有路径）";
    $("#importPaths").disabled =
      !count || (extra.length > 0 && !$("#allowHosts").checked);
    $("#importPaths").textContent = count ? "加入监听 · " + count : "加入监听";
    $("#resetChoice").disabled = !count;
    $("#summary").textContent = count
      ? currentGroup() ? "加入分组「" + grouping.current + "」" : "按完整路径添加，忽略查询参数和请求方法"
      : "勾选接口，批量加入 URL 路径";
  }
  function createRow(entry) {
    const row = $("#candidate").content.firstElementChild.cloneNode(true);
    const input = row.querySelector("input");
    const inspect = row.querySelector(".inspect");
    const detail = row.querySelector(".request-detail");
    const copy = row.querySelector(".copy-id");
    const meta = row.querySelector(".facts span");
    const endpoint = entry.origin + entry.path;
    input.setAttribute("aria-label", "选择 " + entry.method + " " + endpoint);
    input.onchange = () => {
      if (input.checked) chosen.add(entry.key);
      else chosen.delete(entry.key);
      $("#allowHosts").checked = false;
      refreshActions();
    };
    row.querySelector("strong").textContent = entry.path;
    detail.querySelector("span").textContent = endpoint;
    row.querySelector("small").textContent = entry.host;
    inspect.onclick = () => {
      detail.hidden = !detail.hidden;
      inspect.setAttribute("aria-expanded", String(!detail.hidden));
    };
    let timer;
    copy.onclick = async () => {
      const id = entry.logId;
      if (!id) return;
      try {
        await navigator.clipboard.writeText(id);
        if (entry.logId !== id) return;
        copy.textContent = "已复制";
      } catch {
        if (entry.logId !== id) return;
        copy.textContent = "复制失败";
      }
      clearTimeout(timer);
      timer = setTimeout(() => {
        if (entry.logId === id) copy.textContent = "复制 LogID";
      }, 1600);
    };
    $("#results").append(row);
    return { row, input, inspect, meta, copy };
  }

  function updateCopyTarget(entry) {
    const { copy } = entry.ui;
    copy.disabled = !entry.logId;
    copy.textContent = entry.logId ? "复制 LogID" : "无 LogID";
  }

  function updateRow(entry, state) {
    const { meta, inspect } = entry.ui;
    inspect.title = entry.method + " " + entry.origin + entry.path + "\n" + state;
    const status = entry.failed ? "失败" : entry.status;
    const text = status + " · ×" + entry.count;
    if (meta.textContent !== text) meta.textContent = text;
  }

  function draw() {
    frame = null;
    const query = $("#search").value.trim().toLowerCase();
    const dataOnly = $("#dataOnly").checked;
    const hasId = $("#hasId").checked;
    const newOnly = $("#newOnly").checked;
    let visible = 0;
    for (const entry of entries.values()) {
      const { row, input } = entry.ui;
      const state = ruleState(entry);
      input.checked = chosen.has(entry.key);
      input.disabled = state.exact && !input.checked;
      row.hidden =
        (dataOnly && entry.asset) ||
        (!entry.ids && hasId) ||
        (newOnly && state.covered) ||
        !entry.key.toLowerCase().includes(query);
      if (row.hidden) continue;
      visible++;
      updateRow(entry, state.label);
    }
    $("#captureCount").textContent = "显示 " + visible +
      (visible < entries.size ? "，隐藏 " + (entries.size - visible) : "");
    $("#empty").hidden = visible > 0;
    $("#empty").textContent = entries.size
      ? "没有匹配的接口，试试调整筛选"
      : "在网页上操作或刷新页面，新的 Fetch/XHR 请求会出现在这里。";
    refreshActions();
  }
  function schedule() {
    if (!frame) frame = requestAnimationFrame(draw);
  }
  function observe(details) {
    if (!capturing || details.tabId !== target) return;
    const url = new URL(details.url);
    const asset = isStaticAsset(url.pathname, details.responseHeaders);
    const key =
      details.method +
      " " +
      url.origin +
      url.pathname +
      (asset ? " 静态资源" : "");
    if (!entries.has(key)) {
      const entry = {
        key,
        asset,
        path: url.pathname,
        host: url.hostname,
        origin: url.origin,
        method: details.method,
        count: 0,
        ids: 0,
      };
      entry.ui = createRow(entry);
      entries.set(key, entry);
    }
    const entry = entries.get(key);
    entry.count++;
    entry.failed = Boolean(details.error);
    entry.status = details.error || details.statusCode || "—";
    entry.logId = entry.failed
      ? undefined
      : details.responseHeaders?.find(
          (h) => h.name.toLowerCase() === "x-tt-logid",
        )?.value;
    if (entry.logId) entry.ids++;
    updateCopyTarget(entry);
    if (entries.size >= limit) stop("已达上限");
    schedule();
  }
  function stop(message = "已暂停") {
    capturing = false;
    $("#captureState").textContent = message;
    $("#captureState").classList.add("paused");
    chrome.webRequest.onCompleted.removeListener(observe);
    chrome.webRequest.onErrorOccurred.removeListener(observe);
    $("#pause").textContent = "继续";
    $("#pause").disabled = entries.size >= limit;
    schedule();
  }
  function clear() {
    for (const e of entries.values()) e.ui.row.remove();
    entries.clear();
    chosen.clear();
    $("#allowHosts").checked = false;
    $("#search").value = "";
  }
  async function start(reset) {
    const [tab] = await chrome.tabs.query({
      active: true,
      currentWindow: true,
    });
    if (!dialog.open || !tab) return;
    if (!reset && tab.id !== target) return stop("请返回原页或点击清空");
    if (reset) {
      stop();
      clear();
      target = tab.id;
    }
    const filter = {
      tabId: target,
      types: ["xmlhttprequest"],
      urls: ["http://*/*", "https://*/*"],
    };
    chrome.webRequest.onCompleted.addListener(observe, filter, [
      "responseHeaders",
    ]);
    chrome.webRequest.onErrorOccurred.addListener(observe, filter);
    capturing = true;
    $("#captureState").textContent = "抓取中";
    $("#captureState").classList.remove("paused");
    $("#pause").disabled = false;
    $("#pause").textContent = "暂停";
    schedule();
  }
  chrome.tabs.onActivated.addListener(async ({ tabId, windowId }) => {
    if (!capturing || tabId === target) return;
    if ((await chrome.windows.getCurrent()).id === windowId && capturing)
      stop("切页已暂停");
  });
  $("#discover").onclick = () => {
    for (const filter of filters) filter.checked = filter.defaultChecked;
    dialog.showModal();
    start(true);
  };
  $("#back").onclick = () => dialog.close();
  dialog.onclose = () => {
    stop();
    clear();
    target = null;
  };
  $("#restart").onclick = () => start(true);
  $("#pause").onclick = () => (capturing ? stop() : start(false));
  $("#search").oninput = schedule;
  for (const filter of filters) filter.oninput = schedule;
  $("#allowHosts").onchange = refreshActions;
  $("#resetChoice").onclick = () => {
    chosen.clear();
    $("#allowHosts").checked = false;
    schedule();
  };
  chrome.storage.onChanged.addListener((changes, area) => {
    if (
      dialog.open &&
      area === "local" &&
      (changes.keywords || changes.urlRules || changes.excluded || changes.grouping)
    ) {
      $("#allowHosts").checked = false;
      schedule();
    }
  });
  $("#importPaths").onclick = async () => {
    const extra = outsideHosts();
    if (!chosen.size || (extra.length && !$("#allowHosts").checked)) return;
    const added = new Set(selected().map((e) => e.path));
    const values = {
      keywords: [...new Set([...paths, ...added])],
      grouping: withMembers(added),
      excluded: excluded.filter((p) => !added.has(p)),
    };
    if (extra.length) values.urlRules = [...domains, ...extra];
    $("#importPaths").disabled = true;
    try {
      await local.set(values);
      dialog.close();
      fold(false);
      await persist({ rulesCollapsed: false });
      notify("已启用 " + added.size + " 条路径，后续请求将自动记录");
    } catch {
      $("#summary").textContent = "保存失败，请重试";
      $("#importPaths").disabled = false;
    }
  };
})();
