// The listeners belong to this dialog, separate from the global LogID history.
(() => {
  const dialog = $("#discovery");
  const entries = new Map();
  const chosen = new Set();
  let target,
    capturing = false,
    frame,
    reason = "";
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
    !domains.length || domains.some((d) => host.includes(d));
  const covers = (entry) =>
    coversHost(entry.host) &&
    paths.some((p) => (entry.host + entry.path).includes(p));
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
      ? "按完整路径添加，忽略查询参数和请求方法"
      : "勾选接口，批量加入 URL 路径";
  }
  function card(entry) {
    const label = element("label", "", "candidate");
    const input = document.createElement("input");
    input.type = "checkbox";
    input.onchange = () => {
      if (input.checked) chosen.add(entry.key);
      else chosen.delete(entry.key);
      $("#allowHosts").checked = false;
      refreshActions();
    };
    const body = element("div", "");
    const title = element("strong", entry.path);
    const host = element("small", entry.host);
    const meta = element("div", "", "facts");
    body.append(title, host, meta);
    label.append(input, body);
    $("#results").append(label);
    return { label, input, meta };
  }
  function draw() {
    frame = null;
    const query = $("#search").value.trim().toLowerCase();
    const dataOnly = $("#dataOnly").checked;
    const hasId = $("#hasId").checked;
    const newOnly = $("#newOnly").checked;
    let visible = 0;
    for (const entry of entries.values()) {
      const { label, input, meta } = entry.ui;
      const covered = covers(entry);
      const exact =
        paths.includes(entry.path) &&
        coversHost(entry.host) &&
        !excluded.includes(entry.path);
      input.checked = chosen.has(entry.key);
      input.disabled = exact && !input.checked;
      label.hidden =
        (dataOnly && entry.asset) ||
        (!entry.ids && hasId) ||
        (covered && newOnly) ||
        !entry.key.toLowerCase().includes(query);
      if (label.hidden) continue;
      visible++;
      const info =
        entry.ids === entry.count
          ? "有 LogID"
          : entry.ids
            ? entry.ids + "/" + entry.count + " 有 LogID"
            : entry.failed
              ? "请求失败"
              : "无 LogID";
      const flag = covered
        ? "已监听"
        : !coversHost(entry.host)
          ? "域名未匹配"
          : entry.asset
            ? "静态资源"
            : "";
      const value = [
        entry.method,
        entry.status,
        info,
        "×" + entry.count,
        flag,
      ].join(" ");
      if (meta.title !== value) {
        meta.title = value;
        meta.replaceChildren(
          element("b", entry.method, entry.method === "GET" ? "get" : ""),
          element("span", entry.status),
          element("span", info, entry.ids ? "available" : ""),
          element("span", "×" + entry.count),
          element("span", flag),
        );
      }
    }
    $("#captureState").textContent =
      (capturing ? "抓取中" : reason) + " · " + visible + "/" + entries.size;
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
        method: details.method,
        count: 0,
        ids: 0,
      };
      entry.ui = card(entry);
      entries.set(key, entry);
    }
    const entry = entries.get(key);
    entry.count++;
    entry.failed = Boolean(details.error);
    entry.status = details.statusCode || "—";
    if (
      details.responseHeaders?.some(
        (h) => h.name.toLowerCase() === "x-tt-logid" && h.value,
      )
    )
      entry.ids++;
    if (entries.size >= limit) stop("已达上限");
    schedule();
  }
  function stop(message = "已暂停") {
    capturing = false;
    reason = message;
    chrome.webRequest.onCompleted.removeListener(observe);
    chrome.webRequest.onErrorOccurred.removeListener(observe);
    $("#pause").textContent = "继续";
    $("#pause").disabled = entries.size >= limit;
    schedule();
  }
  function clear() {
    for (const e of entries.values()) e.ui.label.remove();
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
    if (!reset && tab.id !== target) return stop("请返回原页或重新抓取");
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
      (changes.keywords || changes.urlRules || changes.excluded)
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
