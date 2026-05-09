export function validateForm(form, tool) {
  const errors = [];
  const formData = new FormData(form);
  const params = {};
  
  formData.forEach((value, key) => {
    params[key] = value;
  });
  
  if (tool.Params) {
    tool.Params.forEach(param => {
      if (param.Required && (!params[param.Key] || params[param.Key].trim() === '')) {
        errors.push(`"${param.Label || param.Key}" 是必填字段`);
      }
      
      if (params[param.Key] && param.validation) {
        const value = params[param.Key].trim();
        
        if (param.validation.pattern) {
          const regex = new RegExp(param.validation.pattern);
          if (!regex.test(value)) {
            errors.push(`"${param.Label || param.Key}" 格式无效: ${param.validation.message || '请输入有效的格式'}`);
          }
        }
        
        if (param.validation.minLength && value.length < param.validation.minLength) {
          errors.push(`"${param.Label || param.Key}" 长度不能少于 ${param.validation.minLength} 个字符`);
        }
        
        if (param.validation.maxLength && value.length > param.validation.maxLength) {
          errors.push(`"${param.Label || param.Key}" 长度不能超过 ${param.validation.maxLength} 个字符`);
        }
        
        if (param.validation.allowedValues && param.validation.allowedValues.length > 0) {
          if (!param.validation.allowedValues.includes(value)) {
            errors.push(`"${param.Label || param.Key}" 必须是以下值之一: ${param.validation.allowedValues.join(', ')}`);
          }
        }
      }
      
      if (params[param.Key]) {
        const value = params[param.Key];
        
        if (value.includes('<') || value.includes('>') || value.includes('&lt;') || value.includes('&gt;')) {
          errors.push(`"${param.Label || param.Key}" 包含潜在的危险字符`);
        }
        
        const dangerousChars = [';', '|', '&', '`', '$'];
        for (const char of dangerousChars) {
          if (value.includes(char)) {
            errors.push(`"${param.Label || param.Key}" 包含特殊字符 "${char}"，请移除`);
            break;
          }
        }
        
        if (value.length > 10240) {
          errors.push(`"${param.Label || param.Key}" 内容过长，最大允许10240个字符`);
        }
      }
    });
  }
  
  return { isValid: errors.length === 0, errors, params };
}

export function validateAIInstruction(instruction) {
  if (!instruction || instruction.trim() === '') {
    return { isValid: false, error: '请输入指令' };
  }
  
  if (instruction.length < 5) {
    return { isValid: false, error: '指令太短，请输入至少5个字符' };
  }
  
  if (instruction.length > 1000) {
    return { isValid: false, error: '指令太长，最多允许1000个字符' };
  }
  
  const dangerousPatterns = [
    { pattern: /<script\b[^>]*>/i, message: '指令包含script标签' },
    { pattern: /<\/script>/i, message: '指令包含script标签' },
    { pattern: /on\w+\s*=/i, message: '指令包含事件处理器' },
    { pattern: /javascript:/i, message: '指令包含javascript协议' },
    { pattern: /data:/i, message: '指令包含data协议' },
    { pattern: /vbscript:/i, message: '指令包含vbscript协议' },
    { pattern: /expression\s*\(/i, message: '指令包含expression' },
    { pattern: /eval\s*\(/i, message: '指令包含eval' }
  ];
  
  for (const { pattern, message } of dangerousPatterns) {
    if (pattern.test(instruction)) {
      return { isValid: false, error: `指令包含潜在的危险内容: ${message}` };
    }
  }
  
  const dangerousChars = [';', '|', '&', '`', '$', '(', ')', '<', '>', '\n', '\r'];
  for (const char of dangerousChars) {
    if (instruction.includes(char)) {
      return { isValid: false, error: `指令包含特殊字符 "${char}"，请移除后重试` };
    }
  }
  
  return { isValid: true };
}
