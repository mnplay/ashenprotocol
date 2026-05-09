import { safeInnerHTML, debounce } from './utils.js';

export function showSearchDropdown(term, config, aiSkills, selectTool, selectAISkill, switchToTab, hideSearchDropdown, renderToolList) {
  const dropdown = document.getElementById("search-dropdown");
  const clearBtn = document.getElementById("search-clear");
  if (!dropdown) return;
  if (clearBtn) clearBtn.style.display = "block";

  const lterm = term.toLowerCase();
  let html = "";

  const matchedTools = (config && config.Tools)
    ? config.Tools.filter((t) => t.Name.toLowerCase().includes(lterm) || t.Description.toLowerCase().includes(lterm))
    : [];

  const matchedSkills = (aiSkills || []).filter((s) => s.name.toLowerCase().includes(lterm) || s.description.toLowerCase().includes(lterm));

  if (matchedTools.length === 0 && matchedSkills.length === 0) {
    html = '<div class="search-result-empty">未找到匹配结果</div>';
  } else {
    if (matchedTools.length > 0) {
      html += '<div class="search-result-group"><div class="search-result-group-title">工具</div>';
      matchedTools.forEach((t) => {
        html += `<div class="search-result-item" data-type="tool" data-id="${t.Id}">
          <span class="result-item-name">${t.Name}</span>
          <span class="result-item-desc">${t.Description}</span>
        </div>`;
      });
      html += '</div>';
    }
    if (matchedSkills.length > 0) {
      html += '<div class="search-result-group"><div class="search-result-group-title">AI技能</div>';
      matchedSkills.forEach((s) => {
        html += `<div class="search-result-item" data-type="skill" data-name="${s.name}">
          <span class="result-item-name">${s.name}</span>
          <span class="result-item-desc">${s.description}</span>
        </div>`;
      });
      html += '</div>';
    }
  }

  safeInnerHTML(dropdown, html);
  dropdown.classList.add("visible");

  dropdown.querySelectorAll(".search-result-item").forEach((item) => {
    item.addEventListener("click", () => {
      const type = item.dataset.type;
      if (type === "tool") {
        switchToTab("tools");
        selectTool(item.dataset.id);
      } else if (type === "skill") {
        const skill = aiSkills.find((s) => s.name === item.dataset.name);
        if (skill) {
          switchToTab("ai-skills");
          selectAISkill(skill);
        }
      }
      hideSearchDropdown();
      const searchInput = document.getElementById("search-input");
      if (searchInput) searchInput.value = "";
      const clearBtn = document.getElementById("search-clear");
      if (clearBtn) clearBtn.style.display = "none";
    });
  });
}

export function hideSearchDropdown() {
  const dropdown = document.getElementById("search-dropdown");
  if (dropdown) {
    dropdown.classList.remove("visible");
    dropdown.innerHTML = "";
  }
}

export function filterByCategory(catId, el, renderToolList) {
  document
    .querySelectorAll(".category-tab")
    .forEach((t) => t.classList.remove("active"));
  el.classList.add("active");
  return catId;
}

export function switchToTab(tab, currentSidebarTab) {
  const tabs = document.querySelectorAll('.sidebar-tab');
  tabs.forEach(t => t.classList.remove('active'));
  
  const activeTab = document.querySelector(`.sidebar-tab[data-tab="${tab}"]`);
  if (activeTab) {
    activeTab.classList.add('active');
  }
  
  const aiSkillsTab = document.querySelector('.sidebar-tab[data-tab="ai-skills"]');
  const toolsTab = document.querySelector('.sidebar-tab[data-tab="tools"]');
  
  if (tab === 'ai-skills') {
    if (aiSkillsTab) aiSkillsTab.classList.add('active');
    if (toolsTab) toolsTab.classList.remove('active');
  } else {
    if (toolsTab) toolsTab.classList.add('active');
    if (aiSkillsTab) aiSkillsTab.classList.remove('active');
  }
  
  return tab;
}

export function createDebouncedRenderToolList(DEBOUNCE_MS, showSearchDropdown, hideSearchDropdown, renderToolList) {
  let searchDebounceTimer = null;
  
  return function() {
    if (searchDebounceTimer) {
      clearTimeout(searchDebounceTimer);
    }
    searchDebounceTimer = setTimeout(() => {
      const searchInput = document.getElementById("search-input");
      const clearBtn = document.getElementById("search-clear");
      const term = searchInput ? searchInput.value.trim() : "";
      if (clearBtn) {
        clearBtn.style.display = term ? "block" : "none";
      }
      if (term) {
        showSearchDropdown(term);
      } else {
        hideSearchDropdown();
        renderToolList();
      }
    }, DEBOUNCE_MS);
  };
}
