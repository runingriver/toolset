// Groups reference the existing path strings. Background capture stays global.
const ALL = "全部规则";
const UNGROUPED = "未分组";
let grouping = { current: ALL, groups: [] };

function currentGroup() {
  return grouping.groups.find((g) => g.name === grouping.current);
}

function scopedPaths() {
  if (grouping.current === ALL) return paths;
  if (grouping.current === UNGROUPED) {
    const assigned = new Set(grouping.groups.flatMap((g) => g.paths));
    return paths.filter((p) => !assigned.has(p));
  }
  const members = new Set(currentGroup()?.paths);
  return paths.filter((p) => members.has(p));
}

function withMembers(added) {
  const target = currentGroup();
  if (!target) return grouping;
  return {
    ...grouping,
    groups: grouping.groups.map((g) => g === target
      ? { ...g, paths: [...new Set([...g.paths, ...added])] }
      : g),
  };
}

function renderGroups() {
  const { current, groups } = grouping;
  const names = [ALL, ...groups.map((g) => g.name), UNGROUPED];
  const list = $("#scope");
  // Keep the same button between clicks so double-click and focus survive a switch.
  names.forEach((name, index) => {
    let tab = list.children[index];
    if (!tab) {
      tab = document.createElement("button");
      tab.id = "scope-" + index;
      tab.setAttribute("role", "tab");
      tab.setAttribute("aria-controls", "groupPanel");
      list.append(tab);
    }
    const custom = index > 0 && index < names.length - 1;
    tab.value = name;
    tab.textContent = name === ALL ? "全部" : name;
    tab.draggable = custom;
    tab.title = custom ? name + " · 双击或 F2 编辑 · 拖动排序" : name;
    tab.tabIndex = name === current ? 0 : -1;
    tab.setAttribute("aria-selected", String(name === current));
    if (name === current) $("#groupPanel").setAttribute("aria-labelledby", tab.id);
  });
  while (list.children.length > names.length) list.lastElementChild.remove();
}

function setupGroups() {
  const dialog = $("#groupDialog");
  const name = $("#groupName");
  let editingGroup;
  let originalGroups;

  function apply(current, groups = grouping.groups) {
    grouping = { current, groups };
    renderFilters();
    persist({ grouping });
  }

  function open(group) {
    editingGroup = group;
    originalGroups = grouping.groups;
    $("#groupTitle").textContent = group ? "编辑分组" : "新建分组";
    $("#removeGroup").hidden = !group;
    name.value = group?.name || "";
    name.setCustomValidity("");
    const members = $("#members");
    members.replaceChildren();
    if (!paths.length) members.textContent = "可先保存分组，再添加路径。";
    for (const path of paths) {
      const label = element("label", "");
      const check = document.createElement("input");
      check.type = "checkbox";
      check.value = path;
      check.checked = group?.paths.includes(path) || false;
      const text = element("span", aliases.get(path) || path);
      if (aliases.has(path)) text.append(element("small", path));
      label.append(check, text);
      members.append(label);
    }
    dialog.showModal();
    members.scrollTop = 0;
  }

  const list = $("#scope");
  $("#newGroup").onclick = () => open(null);
  list.onclick = ({ target }) => {
    if (target.value && target.value !== grouping.current) apply(target.value);
  };
  list.ondblclick = ({ target }) => {
    if (target.draggable && currentGroup()) open(currentGroup());
  };

  function move(from, to) {
    const groups = [...grouping.groups];
    if (from === to || !groups[from] || !groups[to]) return;
    const [moved] = groups.splice(from, 1);
    groups.splice(to, 0, moved);
    apply(grouping.current, groups);
    list.querySelector('[aria-selected="true"]').focus();
  }

  list.onkeydown = (event) => {
    const { key, target } = event;
    const tabs = [...list.children];
    const index = tabs.indexOf(target);
    if (key === "F2" && target.draggable) {
      event.preventDefault();
      open(grouping.groups[index - 1]);
      return;
    }
    const step = key === "ArrowLeft" ? -1 : key === "ArrowRight" ? 1 : 0;
    if (!step && key !== "Home" && key !== "End") return;
    event.preventDefault();
    if (event.altKey && step) return move(index - 1, index - 1 + step);
    const next = key === "Home" ? 0 : key === "End" ? tabs.length - 1
      : (index + step + tabs.length) % tabs.length;
    tabs[next].click();
    tabs[next].focus();
  };

  let dragged;
  list.ondragstart = (event) => {
    dragged = event.target.value;
    event.dataTransfer.effectAllowed = "move";
    event.dataTransfer.setData("text/plain", dragged);
  };
  list.ondragover = (event) => {
    if (!dragged || !event.target.draggable) return;
    event.preventDefault();
    event.target.classList.add("drop-target");
  };
  list.ondragleave = ({ target }) => target.classList.remove("drop-target");
  list.ondrop = (event) => {
    if (!dragged || !event.target.draggable) return;
    event.preventDefault();
    const index = (name) => grouping.groups.findIndex((g) => g.name === name);
    move(index(dragged), index(event.target.value));
  };
  list.ondragend = () => {
    dragged = null;
    list.querySelector(".drop-target")?.classList.remove("drop-target");
  };
  $("#cancelGroup").onclick = () => dialog.close();
  name.oninput = () => name.setCustomValidity("");
  function stale() {
    if (originalGroups === grouping.groups) return false;
    dialog.close();
    notify("分组已更新，请重新打开编辑");
    return true;
  }

  $("#groupForm").onsubmit = (event) => {
    event.preventDefault();
    if (stale()) return;
    const title = name.value.trim();
    const duplicate = grouping.groups.some((g) => g !== editingGroup && g.name === title);
    if (!title || duplicate || [ALL, "全部", UNGROUPED].includes(title)) {
      name.setCustomValidity(title ? "分组名称已被使用" : "请输入分组名称");
      return name.reportValidity();
    }
    const checked = $("#members").querySelectorAll("input:checked");
    const group = {
      name: title,
      paths: Array.from(checked, (c) => c.value).filter((p) => paths.includes(p)),
    };
    const groups = editingGroup
      ? grouping.groups.map((g) => g === editingGroup ? group : g)
      : [...grouping.groups, group];
    dialog.close();
    apply(title, groups);
  };
  $("#removeGroup").onclick = () => {
    if (stale()) return;
    const removed = editingGroup;
    const index = grouping.groups.indexOf(removed);
    dialog.close();
    apply(ALL, grouping.groups.filter((g) => g !== removed));
    notify("已删除分组，路径仍保留", () => {
      if (grouping.groups.some((g) => g.name === removed.name)) return;
      const groups = [...grouping.groups];
      groups.splice(index, 0, removed);
      apply(removed.name, groups);
    });
  };
}
