const $ = (selector) => document.querySelector(selector);
const local = chrome.storage.local;
let paths = [],
  excluded = [],
  aliases = new Map(),
  historyRows = [],
  domains = [];
let editing = null,
  timer;
function element(tag, text, className = "") {
  const node = document.createElement(tag);
  node.className = className;
  node.textContent = text;
  return node;
}
function button(text, action) {
  const node = element("button", text);
  node.onclick = action;
  return node;
}
function notify(message, undo) {
  clearTimeout(timer);
  $("aside span").textContent = message;
  $("aside button").hidden = !undo;
  $("aside button").onclick = () => {
    $("aside").hidden = true;
    undo();
  };
  $("aside").hidden = false;
  timer = setTimeout(() => ($("aside").hidden = true), undo ? 5000 : 2000);
}
async function persist(values) {
  try {
    await local.set(values);
  } catch {
    notify("保存失败，请重试");
    await init();
  }
}
function savePaths() {
  renderFilters();
  return persist({ keywords: paths, excluded, pathAliases: [...aliases], grouping });
}
function select(hidden) {
  excluded = hidden;
  const scope = new Set(scopedPaths());
  for (const [index, chip] of document.querySelectorAll(".chip").entries()) {
    chip.hidden = !scope.has(paths[index]);
    const active = !excluded.includes(paths[index]);
    chip.classList.toggle("active", active);
    chip.firstChild.setAttribute("aria-pressed", active);
  }
  const enabled = [...scope].filter((p) => !excluded.includes(p)).length;
  $("#selected").textContent = enabled + " / " + scope.size;
  updateFoldLabel();
  $("#all").disabled = enabled === scope.size;
  $("#none").disabled = enabled === 0;
  renderRows();
}
function remove(path) {
  const index = paths.indexOf(path),
    alias = aliases.get(path),
    off = excluded.includes(path);
  const memberships = grouping.groups.filter((g) => g.paths.includes(path));
  for (const group of memberships) group.paths = group.paths.filter((p) => p !== path);
  paths.splice(index, 1);
  excluded = excluded.filter((p) => p !== path);
  aliases.delete(path);
  if (editing === path) closeEditor();
  savePaths();
  notify("已删除路径", () => {
    if (paths.includes(path)) return;
    paths.splice(index, 0, path);
    for (const group of memberships) {
      const existing = grouping.groups.find((g) => g.name === group.name);
      if (existing) existing.paths.push(path);
    }
    if (off) excluded.push(path);
    if (alias) aliases.set(path, alias);
    savePaths();
  });
}
function renderFilters() {
  renderGroups();
  $("#hosts").textContent = domains.join(" · ") || "所有域名";
  $("#chips").replaceChildren();
  for (const path of paths) {
    const chip = element("div", "", "chip");
    const label =
      aliases.get(path) ||
      path.split("/").filter(Boolean).slice(-2).join("/") ||
      path;
    const toggle = button(label, (event) => {
      // The second click restores the original selection before editing.
      select(
        excluded.includes(path)
          ? excluded.filter((p) => p !== path)
          : [...excluded, path],
      );
      if (event.detail === 2) openEditor(path);
      persist({ excluded });
    });
    toggle.title = path + " · 双击或按 F2 修改别名";
    toggle.onkeydown = (event) => {
      if (event.key === "F2") openEditor(path);
    };
    const del = button("×", () => remove(path));
    del.title = "从所有分组删除路径";
    del.setAttribute("aria-label", del.title + " " + path);
    chip.append(toggle, del);
    $("#chips").append(chip);
  }
  const add = button("＋ 添加", () => openEditor(null));
  add.id = "add";
  $("#chips").append(add);
  $("#hint").hidden = paths.length > 0;
  $("#chips").title = paths.length
    ? "点亮显示，熄灭隐藏 · 悬停查命中 · 双击改别名"
    : "";
  select(excluded);
}
function closeEditor() {
  $("#editor").hidden = true;
  editing = null;
}
function openEditor(path) {
  editing = path;
  $("#editor").hidden = false;
  $("#prompt").textContent = path
    ? "别名（留空恢复默认） · " + path
    : "路径或完整 URL · 每行一条，回车添加";
  $("#save").textContent = path ? "保存" : "添加";
  $("#entry").value = aliases.get(path) || "";
  $("#entry").select();
}
$("#editor").onreset = closeEditor;
$("#entry").onkeydown = (event) => {
  if (event.isComposing) return;
  if (event.key === "Escape") closeEditor();
  if (event.key === "Enter" && !event.shiftKey) {
    event.preventDefault();
    $("#editor").requestSubmit();
  }
};
$("#editor").onsubmit = (event) => {
  event.preventDefault();
  const value = $("#entry").value.trim();
  if (editing) {
    if (value) aliases.set(editing, value);
    else aliases.delete(editing);
    closeEditor();
  } else {
    let items;
    try {
      items = value
        .split(/\r?\n/)
        .map((line) => line.trim())
        .map((line) =>
          /^https?:\/\//i.test(line)
            ? new URL(line).pathname
            : line.split(/[?#]/)[0],
        )
        .filter(Boolean);
    } catch {
      return notify("请检查 URL 格式");
    }
    if (!items.length) return notify("请输入路径");
    const next = [...new Set([...paths, ...items])];
    const target = currentGroup();
    if (target && items.some((p) => !target.paths.includes(p))) {
      grouping = withMembers(items);
    } else if (next.length === paths.length) {
      const chip = document.querySelectorAll(".chip")[paths.indexOf(items[0])];
      if (chip.hidden) return notify("路径已在其他分组，请在编辑分组中调整");
      chip.scrollIntoView({ block: "nearest" });
      chip.animate(
        [
          { background: "#ffe194" },
          { background: getComputedStyle(chip).backgroundColor },
        ],
        700,
      );
      return notify("路径已存在");
    }
    paths = next;
    $("#entry").value = "";
    $("#entry").focus();
  }
  savePaths();
};
$("#all").onclick = () => {
  const scope = new Set(scopedPaths());
  select(excluded.filter((p) => !scope.has(p)));
  persist({ excluded });
};
$("#none").onclick = () => {
  select([...new Set([...excluded, ...scopedPaths()])]);
  persist({ excluded });
};
$("#domains").onclick = () => {
  $("#domainForm").hidden = !$("#domainForm").hidden;
  $("#domainText").value = domains.join("\n");
  if (!$("#domainForm").hidden) {
    $("#domainText").focus();
    $("#domainForm").scrollIntoView({ block: "nearest" });
  }
};
$("#domainForm").onreset = () => ($("#domainForm").hidden = true);
$("#domainForm").onsubmit = (event) => {
  event.preventDefault();
  domains = [
    ...new Set(
      $("#domainText").value.toLowerCase().split(/\s+/).filter(Boolean),
    ),
  ];
  $("#domainForm").hidden = true;
  persist({ urlRules: domains });
  renderFilters();
};
function createRow(row, url, label) {
  const item = document.createElement("article");
  const meta = element("div", "", "meta");
  const address = url.host + url.pathname;
  const detail = element("div", address, "address");
  detail.hidden = true;
  const path = button(label, () => {
    detail.hidden = !detail.hidden;
    path.setAttribute("aria-expanded", String(!detail.hidden));
  });
  path.className = "path";
  path.title = address;
  path.setAttribute("aria-expanded", "false");
  path.setAttribute("aria-label", label + "，查看完整地址 " + address);
  const status = element(
    "span",
    row.statusCode || "",
    row.statusCode >= 400 ? "error" : "status",
  );
  const date = new Date(row.timestamp);
  const time = element(
    "time",
    date.toLocaleTimeString("zh-CN", { hour12: false }),
  );
  time.title = date.toLocaleString("zh-CN");
  meta.append(
    element("b", row.method || "历史", row.method === "GET" ? "get" : ""),
    path,
    status,
    time,
  );
  const footer = document.createElement("footer");
  if (Number.isFinite(row.durationMs)) {
    const elapsed = element("span", row.durationMs + " ms", "duration");
    elapsed.title = "从请求发起到响应接收完成";
    meta.insertBefore(elapsed, time);
  }
  const id = encodeURIComponent(row.logId);
  footer.append(
    button("复制 LogID", async () => {
      try {
        await navigator.clipboard.writeText(row.logId);
        notify("已复制 LogID");
      } catch {
        notify("复制失败，请重试");
      }
    }),
    button("SimpleLog ↗", () =>
      window.open(
        "https://simplelog.byted.org/?region=cn&log_id=" + id,
        "_blank",
        "noopener",
      ),
    ),
    button("Argos ↗", () =>
      window.open(
        "https://cloud.bytedance.net/argos/streamlog/info_overview/log_id_search?region=cn&logId=" +
          id,
        "_blank",
        "noopener",
      ),
    ),
  );
  if (domains.length !== 1 || domains[0] !== url.host) {
    const host = element("small", url.host);
    host.title = url.host;
    footer.prepend(host);
  }
  item.append(meta, detail, footer);
  return item;
}

// Reuse existing nodes on incoming requests so expanded rows and keyboard focus survive.
let rendered = new Map();
function describePaths() {
  const method = $("#method").value;
  const entries = historyRows.map((row) => {
    const url = new URL(row.uri);
    return { row, key: url.hostname + url.pathname, host: url.hostname };
  });
  document.querySelectorAll(".chip").forEach((chip, index) => {
    const path = paths[index];
    const matching = entries.filter(
      ({ key, host }) =>
        key.includes(path) &&
        (!domains.length || domains.some((d) => host.includes(d))),
    );
    const count = matching.filter(
      ({ row }) => !method || row.method === method,
    ).length;
    const missing = missingHeaders.filter(
      (r) => r.matches.includes(path) && (!method || method === r.method),
    ).length;
    const reason = count
      ? count + " 条匹配"
      : matching.length
        ? "被 HTTP 方法隐藏"
        : missing
          ? "响应缺少 x-tt-logid"
          : "历史中未捕获";
    chip.firstChild.title =
      path +
      " · " +
      reason +
      (missing ? " · " + missing + " 条无 LogID" : "") +
      " · 双击改别名";
    chip.firstChild.dataset.count = count;
    chip.firstChild.dataset.reason = reason;
  });
}
function renderRows(appendOnly = false) {
  describePaths();
  const list = $("main");
  const method = $("#method").value;
  const scope = scopedPaths();
  const active = scope
    .filter((p) => !excluded.includes(p))
    .sort((a, b) => b.length - a.length);
  const next = new Map();
  const anchor =
    appendOnly && list.scrollTop > 0
      ? [...list.children].find(
          (node) =>
            !node.hidden &&
            node.getBoundingClientRect().bottom >
              list.getBoundingClientRect().top,
        )
      : null;
  const top = anchor?.getBoundingClientRect().top;
  let cursor = list.firstChild;
  let group;
  const groups = [];
  for (const row of historyRows) {
    if (method && row.method !== method) continue;
    const url = new URL(row.uri);
    if (domains.length && !domains.some((d) => url.hostname.includes(d)))
      continue;
    const match = active.find((p) => (url.hostname + url.pathname).includes(p));
    if ((paths.length || currentGroup()) && !match) continue;
    const label =
      aliases.get(match) ||
      url.pathname.split("/").filter(Boolean).slice(-2).join("/") ||
      "/";
    let key = JSON.stringify([
      row.timestamp,
      row.logId,
      row.uri,
      row.method,
      row.statusCode,
    ]);
    while (next.has(key)) key += "+";
    const node =
      (appendOnly && rendered.get(key)) || createRow(row, url, label);
    const signature = JSON.stringify([
      row.method,
      url.origin,
      url.pathname,
      row.statusCode,
    ]);
    if (!group || group.signature !== signature) {
      group = { signature, nodes: [] };
      groups.push(group);
    }
    group.nodes.push(node);
    next.set(key, node);
    if (node === cursor) cursor = cursor.nextSibling;
    else list.insertBefore(node, cursor);
  }
  while (cursor) {
    const stale = cursor;
    cursor = cursor.nextSibling;
    stale.remove();
  }
  for (const { nodes } of groups) {
    const [head, ...rest] = nodes;
    let expanded = nodes.some((node) =>
      node.querySelector(".group[aria-expanded=true]"),
    );
    for (const node of nodes) {
      node.querySelector(".group")?.remove();
      node.classList.toggle("child", node !== head);
      node.hidden = false;
    }
    if (!rest.length) continue;
    const toggle = button("×" + nodes.length, () => {
      expanded = !expanded;
      syncGroup();
    });
    toggle.className = "group";
    function syncGroup() {
      toggle.setAttribute("aria-expanded", String(expanded));
      toggle.title =
        (expanded ? "收起" : "展开") +
        "连续 " +
        nodes.length +
        " 条请求，首条为最新记录";
      toggle.setAttribute("aria-label", toggle.title);
      for (const node of rest) node.hidden = !expanded;
    }
    head.querySelector(".path").after(toggle);
    syncGroup();
  }
  rendered = next;
  $("#count").textContent = next.size + " / " + historyRows.length;
  const onlyRule =
    active.length === 1
      ? document.querySelectorAll(".chip")[paths.indexOf(active[0])]?.firstChild
      : null;
  if (!next.size)
    list.append(
      element(
        "p",
        !scope.length && (paths.length || currentGroup())
          ? "本组暂无路径，可添加路径或编辑分组"
          : paths.length && !active.length
          ? "点亮路径即可显示记录"
          : onlyRule
            ? onlyRule.dataset.reason
            : historyRows.length
              ? "没有匹配记录，请检查路径和方法"
              : "等待带有 x-tt-logid 的 Fetch/XHR 请求",
      ),
    );
  if (!appendOnly) list.scrollTop = 0;
  else if (anchor?.isConnected && !anchor.hidden)
    list.scrollTop += anchor.getBoundingClientRect().top - top;
}
function updateHistory(rows) {
  historyRows = rows;
  const select = $("#method");
  for (const method of new Set([
    "GET",
    "POST",
    ...rows.map((r) => r.method).filter(Boolean),
  ])) {
    if (![...select.options].some((option) => option.value === method))
      select.add(new Option(method, method));
  }
  renderRows(true);
}
function updateFoldLabel() {
  const collapsed = $("#filters").hidden;
  const count = paths.length ? $("#selected").textContent.replaceAll(" ", "") : "全部";
  const label = grouping.current === ALL ? "规则" : grouping.current;
  $("#fold").textContent = collapsed ? label + " " + count : "规则";
  $("#fold").title = collapsed ? "展开规则" : "收起规则";
}
function fold(collapsed) {
  $("#filters").hidden = collapsed;
  $("#fold").setAttribute("aria-expanded", String(!collapsed));
  updateFoldLabel();
}
$("#fold").onclick = () => {
  fold(!$("#filters").hidden);
  persist({ rulesCollapsed: $("#filters").hidden });
};

let missingHeaders = [];
$("#method").onchange = () => renderRows();
$("#clear").onclick = async () => {
  if (await chrome.runtime.sendMessage({ action: "clear" }))
    notify("已清空全部记录");
};
$("#clear").title = "清空全部记录，包括隐藏项";
chrome.storage.onChanged.addListener((changes, area) => {
  if (area === "session" && changes.missingHeaders) {
    missingHeaders = changes.missingHeaders.newValue || [];
    if (rendered.size) describePaths();
    else renderRows(true);
  }
  if (area === "local") {
    if (changes.rulesCollapsed) fold(Boolean(changes.rulesCollapsed.newValue));
    if (
      changes.urlRules ||
      changes.keywords ||
      changes.excluded ||
      changes.pathAliases ||
      changes.grouping
    ) {
      const updated = {
        grouping: changes.grouping?.newValue ?? grouping,
        urlRules: changes.urlRules?.newValue ?? domains,
        keywords: changes.keywords?.newValue ?? paths,
        excluded: changes.excluded?.newValue ?? excluded,
        pathAliases: changes.pathAliases?.newValue ?? [...aliases],
      };
      if (
        JSON.stringify(updated) !==
        JSON.stringify({
          grouping,
          urlRules: domains,
          keywords: paths,
          excluded,
          pathAliases: [...aliases],
        })
      ) {
        grouping = updated.grouping;
        domains = updated.urlRules;
        paths = updated.keywords;
        excluded = updated.excluded;
        aliases = new Map(updated.pathAliases);
        if (editing && !paths.includes(editing)) closeEditor();
        renderFilters();
      }
    }
  }
  if (area === "local" && changes.requests)
    updateHistory(changes.requests.newValue || []);
});
async function init() {
  missingHeaders =
    (await chrome.storage.session.get("missingHeaders")).missingHeaders || [];
  const data = await local.get([
    "rulesCollapsed",
    "grouping",
    "urlRules",
    "keywords",
    "excluded",
    "pathAliases",
    "requests",
  ]);
  grouping = data.grouping ?? { current: ALL, groups: [] };
  fold(Boolean(data.rulesCollapsed));
  domains = data.urlRules || [];
  paths = [...new Set((data.keywords || []).filter(Boolean))];
  excluded = paths.filter((p) => data.excluded?.includes(p));
  aliases = new Map(data.pathAliases || []);
  renderFilters();
  updateHistory(data.requests || []);
}
setupGroups();
init();
