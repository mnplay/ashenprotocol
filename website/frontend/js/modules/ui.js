import { escapeHtml, safeInnerHTML, safeHTML } from './utils.js';

export function showWelcome() {
  return new Promise((resolve) => {
    const welcomeEl = document.getElementById("welcome-screen");
    welcomeEl.style.display = "flex";
    setTimeout(resolve, 500);
  });
}

export function showLoadingSequence(loadingTexts) {
  return new Promise((resolve) => {
    const textEl = document.getElementById("loading-text");
    let idx = 0;

    const tick = () => {
      if (idx >= loadingTexts.length) {
        clearInterval(interval);
        resolve();
        return;
      }
      textEl.textContent = loadingTexts[idx];
      idx++;
    };

    tick();
    const interval = setInterval(tick, 800);
  });
}

export function hideWelcome() {
  const welcomeEl = document.getElementById("welcome-screen");
  welcomeEl.style.opacity = "0";
  setTimeout(() => {
    welcomeEl.style.display = "none";
  }, 800);
}

export function showApp() {
  const appEl = document.getElementById("app-container");
  appEl.style.display = "grid";
}

export function hideLoadingScreen() {
  const loadingScreen = document.getElementById('loading-screen');
  if (loadingScreen) {
    loadingScreen.style.opacity = '0';
    setTimeout(() => {
      loadingScreen.style.display = 'none';
    }, 500);
  }
}

export function showStatus(msg) {
  const status = document.getElementById("status-bar");
  status.textContent = msg;
  status.classList.remove("error");
}

export function showError(msg) {
  const status = document.getElementById("status-bar");
  status.textContent = "❌ " + msg;
  status.classList.add("error");
  status.dataset.error = msg;
  status.onclick = () => {
    if (status.dataset.error) alert(status.dataset.error);
  };

  setTimeout(() => {
    status.textContent = "";
    status.classList.remove("error");
    delete status.dataset.error;
  }, 5000);
}

export function renderCategories(config, filterByCategory) {
  const container = document.getElementById("category-tabs");
  if (!container) return;
  container.innerHTML = "";

  if (!config || !config.Categories || config.Categories.length <= 1) {
    container.style.display = "none";
    return;
  }

  container.style.display = "";

  const allTab = document.createElement("div");
  allTab.className = "category-tab active";
  allTab.textContent = "全部";
  allTab.onclick = () => filterByCategory(null, allTab);
  container.appendChild(allTab);

  config.Categories.forEach((cat) => {
    const tab = document.createElement("div");
    tab.className = "category-tab";
    tab.textContent = cat.icon ? `${cat.icon} ${cat.name}` : cat.name;
    tab.onclick = () => filterByCategory(cat.id, tab);
    container.appendChild(tab);
  });
}

export function renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectTool, renderAISkillsSidebarList, aiSkills) {
  const container = document.getElementById("tool-list");
  if (!container) return;
  container.innerHTML = "";

  if (currentSidebarTab === "ai-skills") {
    renderAISkillsSidebarList(container, aiSkills);
    return;
  }

  if (!config || !config.Tools) return;

  let tools = config.Tools;
  if (currentCategory) {
    tools = tools.filter((t) => t.Category === currentCategory);
  }

  const grouped = {};
  tools.forEach((tool) => {
    let catName = "未分类";
    if (config.Categories) {
      const cat = config.Categories.find((c) => c.Id === tool.Category);
      if (cat) catName = cat.Name;
    }
    if (!grouped[catName]) grouped[catName] = [];
    grouped[catName].push(tool);
  });

  Object.keys(grouped).forEach((catName) => {
    const group = document.createElement("div");
    group.className = "tool-category";
    safeInnerHTML(group, `<h3 class="category-header">${catName}</h3>`);

    grouped[catName].forEach((tool) => {
      const toolEl = document.createElement("div");
      toolEl.className = "tool-item";
      if (currentTool && currentTool.Id === tool.Id) {
        toolEl.classList.add("active");
      }
      safeInnerHTML(toolEl, `
        <div class="tool-info">
          <div class="tool-name">${tool.Name}</div>
          <div class="tool-desc">${tool.Description}</div>
        </div>
      `);
      toolEl.onclick = () => selectTool(tool.Id);
      group.appendChild(toolEl);
    });

    container.appendChild(group);
  });
}

export function renderAISkillsSidebarList(container, aiSkills, selectAISkill) {
  if (!aiSkills || aiSkills.length === 0) {
    safeInnerHTML(container, '<div class="empty-state" style="margin-top:40px;font-size:13px;">暂无可用AI技能</div>');
    return;
  }

  const group = document.createElement("div");
  group.className = "tool-category";

  aiSkills.forEach((skill) => {
    const el = document.createElement("div");
    el.className = "tool-item show-desc";
    safeInnerHTML(el, `
      <div class="tool-info">
        <div class="tool-name">${skill.name}</div>
        <div class="tool-desc">${skill.description}</div>
      </div>
    `);
    el.onclick = () => selectAISkill(skill);
    group.appendChild(el);
  });

  container.appendChild(group);
}

export function renderEmptyState() {
  const container = document.getElementById('main-content');
  if (container) {
    safeInnerHTML(container, `
      <div class="empty-state">
        <div class="empty-icon">📋</div>
        <div class="empty-text">选择左侧工具开始</div>
      </div>
    `);
  }
}

export function renderParamInput(param) {
  const key = param.Key || '';
  const placeholder = param.Placeholder || '';
  const requiredAttr = param.Required ? 'required' : '';
  const type = param.Type || 'text';
  
  if (type === "textarea") {
    return safeHTML`<textarea 
        name="${key}" 
        placeholder="${placeholder}" 
        ${requiredAttr}
      ></textarea>`;
  }

  if (type === "select" && param.Options && param.Options.length > 0) {
    const options = (param.Options || []).map((option) => {
      if (typeof option === "string") {
        if (option.includes(":")) {
          const [value, label] = option.split(":").map((s) => s.trim());
          return { value, label };
        }
        return { value: option, label: option };
      }
      const value = option.value || option;
      const label = option.label || option.value || option;
      return { value, label };
    });

    const radioItems = options
      .map(
        (opt) => safeHTML`
        <label class="radio-option">
          <input type="radio" name="${key}" value="${opt.value}" ${requiredAttr}>
          <span>${opt.label}</span>
        </label>
      `
      )
      .join("");

    return '<div class="radio-group">' + radioItems + '</div>';
  }

  return safeHTML`<input 
      type="${type}" 
      name="${key}" 
      placeholder="${placeholder}" 
      ${requiredAttr}
    />`;
}

export function displayResult(data, currentResultData) {
  const resultArea = document.getElementById("result-area");
  currentResultData = data;

  if (typeof data === "object") {
    data = JSON.stringify(data, null, 2);
  }

  const container = document.createElement("pre");
  container.className = "result-text";
  container.textContent = data;

  safeInnerHTML(resultArea, `
    <div class="result-header">
      <h3>执行结果</h3>
      <div class="result-actions">
        <button onclick="copyResult()" class="btn btn-sm">复制结果</button>
      </div>
    </div>
    <div class="result-content"></div>
  `);
  resultArea.querySelector(".result-content").appendChild(container);
  return currentResultData;
}

export function copyResult(resultData, showStatus, showError) {
  if (resultData) {
    navigator.clipboard.writeText(resultData).then(() => {
      showStatus("已复制到剪贴板");
    }).catch(() => {
      showError("复制失败");
    });
  }
}

export function copyAIResult(aiResultData, showStatus, showError) {
  if (aiResultData) {
    navigator.clipboard.writeText(aiResultData).then(() => {
      showStatus('已复制到剪贴板');
    }).catch(() => {
      showError('复制失败');
    });
  }
}

/**
 * 渲染工具详情界面（含表单和事件绑定）
 * @param {Object} tool 当前工具
 * @param {Function} onSubmit 表单提交回调 (params) => void
 * @param {Function} onClear 清空回调
 */
export function renderToolDetail(tool, onSubmit, onClear) {
  const container = document.getElementById("main-content");

  const paramsHTML = (tool.Params || [])
    .map((param) => {
      const label = param.Label || '';
      const validationMessage = param.validation && param.validation.message ? param.validation.message : '';
      return `
        <div class="form-group">
          <label>${escapeHtml(label)}${param.Required ? " *" : ""}</label>
          ${renderParamInput(param)}
          ${validationMessage ? `<small>${escapeHtml(validationMessage)}</small>` : ""}
        </div>
      `;
    })
    .join("");

  safeInnerHTML(container, `
    <div class="tool-detail">
      <h2>${tool.Name}</h2>
      <p class="tool-description">${tool.Description}</p>
      <form id="tool-form">
        ${paramsHTML}
        <div class="form-actions">
          <button type="submit" class="btn">执行</button>
          <button type="button" class="btn-clear" id="clear-btn">清空</button>
        </div>
      </form>
      <div id="result-area" class="result-area" style="display: none;"></div>
    </div>
  `);

  document.getElementById("tool-form").onsubmit = (e) => {
    e.preventDefault();
    const form = document.getElementById("tool-form");
    const formData = new FormData(form);
    const params = {};
    formData.forEach((value, key) => { params[key] = value; });
    if (onSubmit) onSubmit(params);
  };

  document.getElementById("clear-btn").onclick = () => {
    const form = document.getElementById("tool-form");
    if (form) form.reset();
    const resultArea = document.getElementById("result-area");
    if (resultArea) {
      resultArea.style.display = "none";
      safeInnerHTML(resultArea, "");
    }
    document.querySelectorAll(".radio-option").forEach((opt) => opt.classList.remove("checked"));
    document.querySelectorAll(".radio-group input[type='radio']").forEach((r) => { r.checked = false; });
    if (onClear) onClear();
  };

  document.querySelectorAll(".radio-group input[type='radio']").forEach((radio) => {
    radio.addEventListener("change", () => {
      const group = radio.closest(".radio-group");
      group.querySelectorAll(".radio-option").forEach((opt) => opt.classList.remove("checked"));
      if (radio.checked) {
        radio.closest(".radio-option").classList.add("checked");
      }
    });
  });
}
