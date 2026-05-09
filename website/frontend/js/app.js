import { escapeHtml, safeInnerHTML } from './modules/utils.js';
import { loadConfig, executeTool, executeAISkill, loadAISkills } from './modules/api.js';
import { validateForm } from './modules/validation.js';
import {
  showWelcome,
  showLoadingSequence,
  hideWelcome,
  showApp,
  hideLoadingScreen,
  showStatus,
  showError,
  renderCategories,
  renderToolList,
  renderEmptyState,
  renderToolDetail,
  renderAISkillsSidebarList,
  displayResult,
  copyResult,
  copyAIResult
} from './modules/ui.js';
import {
  showSearchDropdown,
  hideSearchDropdown,
  filterByCategory,
  switchToTab,
  createDebouncedRenderToolList
} from './modules/search.js';
import {
  initAISkill,
  selectAISkill
} from './modules/ai-skills.js';

const DEBOUNCE_MS = 300;

let config = null;
let currentTool = null;
let currentCategory = null;
let resultData = null;
let currentSidebarTab = "tools";
let aiSkills = [];
let aiResultData = null;

const loadingTexts = [
  "熵值收敛中...",
  "正在剥离冗余信息...",
  "火种熄灭，灰烬沉降。",
];

function selectToolHandler(toolId) {
  currentTool = config.Tools.find((t) => t.Id === toolId);
  if (!currentTool) return;

  document.querySelectorAll(".tool-item").forEach((el) => el.classList.remove("active"));
  const toolList = document.getElementById("tool-list");
  if (toolList) {
    const items = toolList.querySelectorAll(".tool-item");
    items.forEach((item) => {
      if (item.querySelector(".tool-name")?.textContent === currentTool.Name) {
        item.classList.add("active");
      }
    });
  }

  renderToolDetail(currentTool, handleToolSubmit, handleToolClear);
}

async function handleToolSubmit(params) {
  const validation = validateForm(document.getElementById("tool-form"), currentTool);
  if (!validation.isValid) {
    showError(`表单验证失败: ${validation.errors.join('; ')}`);
    return;
  }

  const result = await executeTool(currentTool, params);
  if (!result) return;

  const resultArea = document.getElementById("result-area");
  const json = result;

  if (json.code === 0) {
    resultData = displayResult(json.data, resultData);
    bindCopyButton('copy-result-btn', () => copyResult(resultData, showStatus, showError));
  } else {
    resultData = json.detail ? `${json.message}\n\n${json.detail}` : json.message;
    const detailHtml = json.detail ? `<pre class="result-text">${escapeHtml(json.detail)}</pre>` : "";
    safeInnerHTML(resultArea, `
      <div class="result-header">
        <h3>执行结果</h3>
        <div class="result-actions">
          <button id="copy-result-btn" class="btn btn-sm">复制结果</button>
        </div>
      </div>
      <div class="result-content error">
        <p>❌ 执行失败: ${json.message || "未知错误"}</p>
        ${detailHtml}
      </div>
    `);
    bindCopyButton('copy-result-btn', () => copyResult(resultData, showStatus, showError));
  }
}

function handleToolClear() {
  resultData = null;
}

function bindCopyButton(id, handler) {
  const btn = document.getElementById(id);
  if (btn) btn.addEventListener('click', handler);
}

function filterByCategoryHandler(catId, el) {
  currentCategory = filterByCategory(catId, el, () => {
    renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
  });
  renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
}

function switchToTabHandler(tab) {
  currentSidebarTab = switchToTab(tab, currentSidebarTab);
  renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
}

const debouncedRenderToolListHandler = createDebouncedRenderToolList(
  DEBOUNCE_MS,
  (term) => showSearchDropdown(term, config, aiSkills, selectToolHandler, selectAISkillHandler, switchToTabHandler, hideSearchDropdown, () => {
    renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
  }),
  hideSearchDropdown,
  () => {
    renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
  }
);

function selectAISkillHandler(skill) {
  selectAISkill(skill, safeInnerHTML, async (instruction, showErrorFn) => {
    return await executeAISkill(instruction, showErrorFn);
  }, showError);
}

async function init() {
  await showLoadingSequence(loadingTexts);
  hideLoadingScreen();
  await showWelcome();
  
  config = await loadConfig(renderCategories, () => {
    renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
  }, showError);
  
  if (config) {
    renderCategories(config, filterByCategoryHandler);
    renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
  }
  
  aiSkills = await initAISkill(aiSkills, loadAISkills, showError);
  
  hideWelcome();
  showApp();
  
  renderEmptyState();
  
  setTimeout(() => {
    const searchInput = document.getElementById("search-input");
    const searchClear = document.getElementById("search-clear");
    if (searchInput) {
      searchInput.addEventListener("input", debouncedRenderToolListHandler);
      searchInput.addEventListener("focus", () => {
        if (searchInput.value.trim()) {
          showSearchDropdown(searchInput.value.trim(), config, aiSkills, selectToolHandler, selectAISkillHandler, switchToTabHandler, hideSearchDropdown, () => {
            renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
          });
        }
      });
    }
    if (searchClear) {
      searchClear.addEventListener("click", () => {
        searchInput.value = "";
        searchClear.style.display = "none";
        hideSearchDropdown();
        renderToolList(config, currentTool, currentCategory, currentSidebarTab, selectToolHandler, renderAISkillsSidebarList, aiSkills);
      });
    }
    document.addEventListener("click", (e) => {
      const searchBox = document.querySelector(".search-box");
      if (searchBox && !searchBox.contains(e.target)) {
        hideSearchDropdown();
      }
    });
    
    const tabs = document.querySelectorAll('.sidebar-tab');
    tabs.forEach(tab => {
      tab.addEventListener('click', () => {
        const tabName = tab.dataset.tab;
        switchToTabHandler(tabName);
      });
    });
  }, 100);
}

window.copyResult = () => copyResult(resultData, showStatus, showError);
window.copyAIResult = () => copyAIResult(aiResultData, showStatus, showError);

init();
