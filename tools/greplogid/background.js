let keywords = [];
let urlRules = [];
let requests = [];
const MAX_REQUESTS = 100;

// 初始化加载配置
chrome.storage.local.get(['keywords', 'urlRules'], function(result) {
  keywords = result.keywords || [];
  urlRules = result.urlRules || [];
});

// 从URL中提取域名
function getDomainFromUrl(urlString) {
  try {
    const url = new URL(urlString);
    return url.hostname;
  } catch (e) {
    console.error('Error parsing URL for domain:', e);
    return urlString;
  }
}

// 从URL中提取域名+路径
function getDomainAndPathFromUrl(urlString) {
  try {
    const url = new URL(urlString);
    return url.hostname + url.pathname;
  } catch (e) {
    console.error('Error parsing URL for domain and path:', e);
    return urlString;
  }
}

// 检查URL是否匹配规则（仅匹配域名）
function isUrlMatched(url) {
  const domain = getDomainFromUrl(url);
  
  if (urlRules.length === 0) {
    return true;
  }
  
  return urlRules.some(rule => {
    const trimmedRule = rule.trim();
    return trimmedRule && domain.includes(trimmedRule);
  });
}

// 检查URL是否匹配关键字（匹配域名+路径）
function isKeywordMatched(url) {
  const domainAndPath = getDomainAndPathFromUrl(url);
  
  if (keywords.length === 0) {
    return true;
  }
  
  return keywords.some(keyword => {
    const trimmedKeyword = keyword.trim();
    return trimmedKeyword && domainAndPath.includes(trimmedKeyword);
  });
}

// 监听请求
chrome.webRequest.onCompleted.addListener(
  function(details) {
    try {
      if (isUrlMatched(details.url)) {
        if (isKeywordMatched(details.url)) {
          if (details.responseHeaders) {
            const logId = details.responseHeaders.find(
              header => header.name.toLowerCase() === 'x-tt-logid'
            );
            
            if (logId) {
              const newRequest = {
                uri: details.url,
                logId: logId.value,
                timestamp: Date.now()
              };
              
              requests.unshift(newRequest);
              
              if (requests.length > MAX_REQUESTS) {
                requests = requests.slice(0, MAX_REQUESTS);
              }
              
              chrome.storage.local.set({ requests: requests });
            }
          }
        }
      }
    } catch (error) {
      console.error('Error processing request:', error);
    }
  },
  { urls: ["<all_urls>"] },
  ["responseHeaders"]
);

// 监听存储变化
chrome.storage.onChanged.addListener(function(changes, namespace) {
  if (changes.keywords) {
    keywords = changes.keywords.newValue || [];
  }
  if (changes.urlRules) {
    urlRules = changes.urlRules.newValue || [];
  }
  if (changes.requests) {
    requests = changes.requests.newValue || [];
  }
});

// 添加侧边栏支持
chrome.sidePanel.setPanelBehavior({ openPanelOnActionClick: true });

chrome.action.onClicked.addListener((tab) => {
  chrome.sidePanel.open({ windowId: tab.windowId });
}); 