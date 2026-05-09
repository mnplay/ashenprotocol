import { safeInnerHTML } from './utils.js';
import { showError } from './ui.js';

const API_BASE = window.__ENV__?.API_BASE || 'http://127.0.0.1:6622';

export async function loadConfig(renderCategories, renderToolList, showError) {
  try {
    const res = await fetch(`${API_BASE}/api/config`);
    const json = await res.json();
    
    if (json.code === 0) {
      return json.data;
    } else {
      showError("配置加载失败: " + json.message);
      return null;
    }
  } catch (e) {
    showError("配置加载失败: " + e.message);
    return null;
  }
}

export async function executeTool(currentTool, params) {
  if (!currentTool) return null;

  const resultArea = document.getElementById("result-area");
  const safeInnerHTML = (await import('./utils.js')).safeInnerHTML;
  safeInnerHTML(resultArea, `
    <div class="result-header">
      <h3>执行结果</h3>
      <div class="result-actions">
        <button onclick="copyResult()" class="btn btn-sm">复制结果</button>
      </div>
    </div>
    <div class="result-content">
      <div class="loading">执行中...</div>
    </div>
  `);
  resultArea.style.display = "block";

  try {
    const res = await fetch(`${API_BASE}/api/execute`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        toolId: currentTool.Id,
        params,
      }),
    });

    const json = await res.json();
    return json;
  } catch (e) {
    showError("执行失败: " + e.message);
    return null;
  }
}

export async function executeAISkill(instruction, showError) {
  const instructionInput = document.getElementById('ai-instruction-input');
  const executeBtn = document.getElementById('ai-execute-btn');
  const resultArea = document.getElementById('ai-result-area');
  
  if (!instructionInput || !executeBtn || !resultArea) return { success: false };
  
  if (!instruction) {
    showError('请输入指令');
    return { success: false };
  }
  
  if (instruction.length < 5) {
    showError('指令太短，请输入至少5个字符');
    return { success: false };
  }
  
  if (instruction.length > 1000) {
    showError('指令太长，最多允许1000个字符');
    return { success: false };
  }
  
  const dangerousPatterns = [
    /<script\b[^>]*>/i,
    /<\/script>/i,
    /on\w+\s*=/i,
    /javascript:/i,
    /data:/i,
    /vbscript:/i,
    /expression\s*\(/i,
    /eval\s*\(/i
  ];
  
  for (const pattern of dangerousPatterns) {
    if (pattern.test(instruction)) {
      showError('指令包含潜在的危险内容，请修改后重试');
      return { success: false };
    }
  }
  
  const dangerousChars = [';', '|', '&', '`', '$', '(', ')', '<', '>', '\n', '\r'];
  for (const char of dangerousChars) {
    if (instruction.includes(char)) {
      showError(`指令包含特殊字符 "${char}"，请移除后重试`);
      return { success: false };
    }
  }
  
  executeBtn.disabled = true;
  executeBtn.textContent = '执行中...';
  
  resultArea.innerHTML = `
    <div class="ai-loading">
      <div class="ai-loading-spinner"></div>
      <div class="ai-loading-text">AI正在分析指令并匹配技能...</div>
    </div>
  `;
  
  try {
    const res = await fetch(`${API_BASE}/api/ai/skill`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        instruction: instruction
      })
    });
    
    const json = await res.json();
    
    if (json.code === 0) {
      return { success: true, data: json.data };
    } else {
      return { success: false, message: json.message };
    }
  } catch (e) {
    return { success: false, error: e.message };
  } finally {
    executeBtn.disabled = false;
    executeBtn.textContent = '执行';
  }
}

export async function loadAISkills() {
  try {
    const res = await fetch(`${API_BASE}/api/ai/skills`);
    const json = await res.json();
    
    if (json.code === 0) {
      return json.data || [];
    } else {
      console.error('AI技能加载失败:', json.message);
      return [];
    }
  } catch (e) {
    console.error('AI技能加载失败:', e.message);
    return [];
  }
}

export { API_BASE };
