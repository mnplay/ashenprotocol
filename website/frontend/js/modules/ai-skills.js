import { safeInnerHTML } from './utils.js';
import { loadAISkills, executeAISkill } from './api.js';
import { validateAIInstruction } from './validation.js';
import { showStatus, showError, copyAIResult } from './ui.js';

export async function initAISkill(aiSkills, loadAISkillsFn, showErrorFn) {
  const skills = await loadAISkillsFn();
  return skills;
}

export function toggleAIMode(currentSidebarTab) {
  return currentSidebarTab === 'ai-skills' ? 'tools' : 'ai-skills';
}

export function selectAISkill(skill, safeInnerHTML, executeAISkillFn, showErrorFn) {
  const container = document.getElementById("main-content");
  
  safeInnerHTML(container, `
    <div class="ai-skill-container">
      <h2 class="ai-skill-title">🤖 ${skill.name}</h2>
      <p class="ai-skill-description">${skill.description}</p>
      
      <div class="ai-instruction-area">
        <textarea 
          id="ai-instruction-input" 
          class="ai-instruction-input" 
          placeholder="输入执行指令，例如：同步顺丰物流轨迹，单号：SF1234567890"
          rows="6"
        ></textarea>
        
        <div class="ai-skill-actions">
          <button id="ai-execute-btn" class="ai-skill-btn-primary">执行</button>
          <button id="ai-clear-btn" class="ai-skill-btn-secondary">清空</button>
        </div>
      </div>
      
      <div id="ai-result-area"></div>
    </div>
  `);

  const executeBtn = document.getElementById("ai-execute-btn");
  const clearBtn = document.getElementById("ai-clear-btn");
  const instructionInput = document.getElementById("ai-instruction-input");

  if (executeBtn) {
    executeBtn.addEventListener("click", async () => {
      const instruction = instructionInput.value.trim();
      const validation = validateAIInstruction(instruction);
      
      if (!validation.isValid) {
        showErrorFn(validation.error);
        return;
      }
      
      const result = await executeAISkillFn(instruction, showErrorFn);
      
      if (result.success) {
        const data = result.data;
        const resultArea = document.getElementById('ai-result-area');
        safeInnerHTML(resultArea, `
          <div class="ai-result-container">
            <div class="ai-result-header">
              <h3 class="ai-result-title">✅ 执行成功</h3>
              <button id="copy-ai-result-btn" class="ai-skill-btn-secondary">复制结果</button>
            </div>
            <div class="ai-result-meta">
              <div class="ai-result-meta-item">
                <span class="ai-result-meta-label">匹配技能:</span> ${data.skill}
              </div>
              <div class="ai-result-meta-item">
                <span class="ai-result-meta-label">参数:</span> ${JSON.stringify(data.params, null, 2)}
              </div>
            </div>
            <div class="ai-result-content">${data.result}</div>
          </div>
        `);
        
        window.aiResultData = data.result;
        
        const copyBtn = document.getElementById('copy-ai-result-btn');
        if (copyBtn) {
          copyBtn.addEventListener('click', () => {
            copyAIResult(window.aiResultData, showStatus, showError);
          });
        }
      } else {
        const resultArea = document.getElementById('ai-result-area');
        safeInnerHTML(resultArea, `
          <div class="ai-error">
            ❌ ${result.message || result.error || '执行失败'}
          </div>
        `);
      }
    });
  }

  if (clearBtn) {
    clearBtn.addEventListener("click", () => {
      instructionInput.value = "";
      const resultArea = document.getElementById("ai-result-area");
      if (resultArea) resultArea.innerHTML = "";
    });
  }
}

export function renderAISkillInterface() {
}

export function renderAISkillsList() {
}
