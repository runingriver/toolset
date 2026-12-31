// Serialize history updates, including clear, across concurrent responses.
let pending = Promise.resolve();
function enqueue(task) {
  const result = pending.then(task);
  pending = result.catch(() => console.error("LogID 记录更新失败"));
  return result;
}

const filter = {
  urls: ["http://*/*", "https://*/*"],
  types: ["xmlhttprequest"],
};
const timingKey = (id) => "start:" + id;
chrome.webRequest.onBeforeRequest.addListener(({ requestId, timeStamp }) => {
  const key = timingKey(requestId);
  enqueue(async () => {
    // A redirect can emit another start with the same request ID.
    const existing = await chrome.storage.session.get(key);
    if (existing[key] === undefined)
      await chrome.storage.session.set({ [key]: timeStamp });
  });
}, filter);
chrome.webRequest.onErrorOccurred.addListener(({ requestId }) => {
  enqueue(() => chrome.storage.session.remove(timingKey(requestId)));
}, filter);
chrome.webRequest.onCompleted.addListener(
  (details) => {
    const logId = details.responseHeaders?.find(
      (h) => h.name.toLowerCase() === "x-tt-logid",
    )?.value;
    const key = timingKey(details.requestId);
    const { hostname, pathname, origin } = new URL(details.url);
    const { method, statusCode, timeStamp } = details;
    enqueue(async () => {
      const start = (await chrome.storage.session.get(key))[key];
      await chrome.storage.session.remove(key);
      const { urlRules = [], keywords = [] } = await chrome.storage.local.get([
        "urlRules",
        "keywords",
      ]);
      if (
        urlRules.length &&
        !urlRules.some((rule) => hostname.includes(rule.trim()))
      )
        return;
      if (
        keywords.length &&
        !keywords.some((rule) => (hostname + pathname).includes(rule.trim()))
      )
        return;
      if (!logId) {
        // Store only configured rule names for diagnostics, never raw URLs or headers.
        const matches = keywords.filter((rule) =>
          (hostname + pathname).includes(rule.trim()),
        );
        if (matches.length) {
          const { missingHeaders = [] } =
            await chrome.storage.session.get("missingHeaders");
          await chrome.storage.session.set({
            missingHeaders: [
              { matches, method },
              ...missingHeaders.slice(0, 99),
            ],
          });
        }
        return;
      }
      const { requests = [] } = await chrome.storage.local.get("requests");
      requests.unshift({
        uri: origin + pathname,
        logId,
        timestamp: timeStamp,
        durationMs: Number.isFinite(start)
          ? Math.max(0, Math.round(timeStamp - start))
          : null,
        method,
        statusCode,
      });
      await chrome.storage.local.set({ requests: requests.slice(0, 100) });
    });
  },
  filter,
  ["responseHeaders"],
);

chrome.runtime.onMessage.addListener((message, sender, reply) => {
  if (message.action !== "clear") return;
  enqueue(() =>
    Promise.all([
      chrome.storage.session.remove("missingHeaders"),
      chrome.storage.local.set({ requests: [] }),
    ]),
  ).then(
    () => reply(true),
    () => reply(false),
  );
  return true;
});

chrome.sidePanel.setOptions({ enabled: true, path: "popup.html" });
chrome.sidePanel.setPanelBehavior({ openPanelOnActionClick: true });
