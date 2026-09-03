document.addEventListener('DOMContentLoaded', function() {
  const urlRulesContainer = document.getElementById('urlRulesContainer');
  const keywordsContainer = document.getElementById('keywordsContainer');
  const requestsList = document.getElementById('requestsList');

  // 从URL中提取域名和路径
  function getDomainAndPathFromUrl(urlString) {
    try {
      const { hostname, pathname } = new URL(urlString);
      return hostname + pathname;
    } catch (e) {
      console.error('Error parsing URL:', e);
      return urlString;
    }
  }

  // URL规则相关函数
  function addRuleRow(value = '') {
    const ruleRow = document.createElement('div');
    ruleRow.className = 'rule-row';
    
    const input = document.createElement('input');
    input.type = 'text';
    input.className = 'url-rule';
    input.placeholder = '输入URL规则';
    input.value = value;
    
    const deleteBtn = document.createElement('button');
    deleteBtn.className = 'delete-rule';
    deleteBtn.textContent = '删除';
    deleteBtn.onclick = function() {
      ruleRow.remove();
    };
    
    ruleRow.appendChild(input);
    ruleRow.appendChild(deleteBtn);
    urlRulesContainer.appendChild(ruleRow);
  }

  // 关键字相关函数
  function addKeywordRow(value = '') {
    const keywordRow = document.createElement('div');
    keywordRow.className = 'keyword-row';
    
    const input = document.createElement('input');
    input.type = 'text';
    input.className = 'keyword-rule';
    input.placeholder = '输入关键字';
    input.value = value;
    
    const deleteBtn = document.createElement('button');
    deleteBtn.className = 'delete-keyword';
    deleteBtn.textContent = '删除';
    deleteBtn.onclick = function() {
      keywordRow.remove();
    };
    
    keywordRow.appendChild(input);
    keywordRow.appendChild(deleteBtn);
    keywordsContainer.appendChild(keywordRow);
  }

  // 保存URL规则
  function saveUrlRules() {
    const urlRules = Array.from(document.getElementsByClassName('url-rule'))
      .map(input => input.value.trim())
      .filter(rule => rule);
      
    chrome.storage.local.set({ urlRules: urlRules });
  }

  // 保存关键字规则
  function saveKeywords() {
    const keywords = Array.from(document.getElementsByClassName('keyword-rule'))
      .map(input => input.value.trim())
      .filter(keyword => keyword);
      
    chrome.storage.local.set({ keywords: keywords });
  }

  // 清空请求列表和存储
  function clearRequestsAndStorage() {
    chrome.storage.local.set({ requests: [] }, () => {
      if (chrome.runtime.lastError) {
        console.error('Error clearing requests storage:', chrome.runtime.lastError);
      } else {
        updateRequestsList();
      }
    });
  }

  // 更新请求列表
  function updateRequestsList() {
    chrome.storage.local.get(['requests'], function(result) {
      if (chrome.runtime.lastError) {
        console.error('Error fetching requests:', chrome.runtime.lastError);
        return;
      }

      const requests = result.requests || [];
      requestsList.innerHTML = '';
      
      requests.forEach(request => {
        const div = document.createElement('div');
        div.className = 'request-item';
        
        const uri = document.createElement('div');
        uri.className = 'uri';
        uri.textContent = getDomainAndPathFromUrl(request.uri);
        
        const buttonContainer = document.createElement('div');
        buttonContainer.className = 'button-container';
        
        const simpleLogButton = document.createElement('button');
        simpleLogButton.className = 'logid-btn';
        simpleLogButton.textContent = 'SimpleLog查询LogId';
        simpleLogButton.onclick = () => {
          const simpleLogUrl = `https://simplelog.byted.org/?region=cn&log_id=${request.logId}`;
          window.open(simpleLogUrl, '_blank');
        };
        
        const argosButton = document.createElement('button');
        argosButton.className = 'logid-btn argos-btn';
        argosButton.textContent = 'Argos查询LogId';
        argosButton.onclick = () => {
          const argosUrl = `https://cloud.bytedance.net/argos/streamlog/info_overview/log_id_search?region=cn&logId=${request.logId}`;
          window.open(argosUrl, '_blank');
        };
        
        buttonContainer.appendChild(simpleLogButton);
        buttonContainer.appendChild(argosButton);
        
        div.appendChild(uri);
        div.appendChild(buttonContainer);
        requestsList.appendChild(div);
      });
    });
  }

  // 添加事件监听器
  document.getElementById('addRule').addEventListener('click', function(e) {
    this.style.transform = 'scale(0.95)';
    setTimeout(() => {
      this.style.transform = 'scale(1)';
    }, 100);
    addRuleRow();
  });

  document.getElementById('saveRules').addEventListener('click', function(e) {
    this.style.transform = 'scale(0.95)';
    setTimeout(() => {
      this.style.transform = 'scale(1)';
    }, 100);
    saveUrlRules();
  });

  document.getElementById('addKeyword').addEventListener('click', function(e) {
    this.style.transform = 'scale(0.95)';
    setTimeout(() => {
      this.style.transform = 'scale(1)';
    }, 100);
    addKeywordRow();
  });

  document.getElementById('saveKeywords').addEventListener('click', function(e) {
    this.style.transform = 'scale(0.95)';
    setTimeout(() => {
      this.style.transform = 'scale(1)';
    }, 100);
    saveKeywords();
  });

  document.getElementById('clearRequests').addEventListener('click', function(e) {
    this.style.transform = 'scale(0.95)';
    setTimeout(() => {
      this.style.transform = 'scale(1)';
    }, 100);
    clearRequestsAndStorage();
  });

  // 监听存储变化
  chrome.storage.onChanged.addListener((changes, namespace) => {
    if (changes.requests) {
      updateRequestsList();
    }
  });

  // 初始化加载
  chrome.storage.local.get(['urlRules', 'keywords'], function(result) {
    urlRulesContainer.innerHTML = '';
    (result.urlRules || ['']).forEach(rule => {
      addRuleRow(rule);
    });

    keywordsContainer.innerHTML = '';
    (result.keywords || ['']).forEach(keyword => {
      addKeywordRow(keyword);
    });
  });

  // 初始加载请求列表
  updateRequestsList();
}); 