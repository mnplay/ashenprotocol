export function debounce(fn, ms) {
  let timer = null;
  return function(...args) {
    clearTimeout(timer);
    timer = setTimeout(() => fn.apply(this, args), ms);
  };
}

export function escapeHtml(text) {
  if (text === null || text === undefined) {
    return '';
  }
  
  const str = String(text);
  const div = document.createElement('div');
  div.textContent = str;
  
  let escaped = div.innerHTML;
  escaped = escaped.replace(/`/g, '&#96;');
  escaped = escaped.replace(/\\/g, '&#92;');
  
  return escaped;
}

export function sanitizeHtml(html) {
  if (!html) return '';
  
  const temp = document.createElement('div');
  temp.innerHTML = html;
  
  const dangerousTags = ['script', 'iframe', 'object', 'embed', 'link', 'meta'];
  const dangerousAttrs = ['onclick', 'onload', 'onerror', 'onmouseover', 'href', 'src', 'style'];
  
  dangerousTags.forEach(tag => {
    const elements = temp.querySelectorAll(tag);
    elements.forEach(el => el.remove());
  });
  
  const allElements = temp.querySelectorAll('*');
  allElements.forEach(el => {
    dangerousAttrs.forEach(attr => {
      if (el.hasAttribute(attr)) {
        el.removeAttribute(attr);
      }
    });
    
    const attrs = el.attributes;
    for (let i = attrs.length - 1; i >= 0; i--) {
      const attr = attrs[i];
      if (attr.value && attr.value.toLowerCase().startsWith('javascript:')) {
        el.removeAttribute(attr.name);
      }
    }
  });
  
  return temp.innerHTML;
}

export function safeInnerHTML(element, strings, ...values) {
  const escapedValues = values.map(value => {
    if (typeof value === 'string') {
      return escapeHtml(value);
    } else if (value === null || value === undefined) {
      return '';
    } else if (typeof value === 'number' || typeof value === 'boolean') {
      return String(value);
    } else if (typeof value === 'object') {
      try {
        return escapeHtml(JSON.stringify(value));
      } catch {
        return '[Object]';
      }
    }
    return escapeHtml(String(value));
  });
  
  let result = '';
  for (let i = 0; i < strings.length; i++) {
    result += strings[i];
    if (i < escapedValues.length) {
      result += escapedValues[i];
    }
  }
  
  const sanitized = sanitizeHtml(result);
  element.innerHTML = sanitized;
}

export function safeHTML(strings, ...values) {
  const escapedValues = values.map(value => {
    if (typeof value === 'string') {
      return escapeHtml(value);
    } else if (value === null || value === undefined) {
      return '';
    } else if (typeof value === 'number' || typeof value === 'boolean') {
      return String(value);
    } else if (typeof value === 'object') {
      try {
        return escapeHtml(JSON.stringify(value));
      } catch {
        return '[Object]';
      }
    }
    return escapeHtml(String(value));
  });
  
  let result = '';
  for (let i = 0; i < strings.length; i++) {
    result += strings[i];
    if (i < escapedValues.length) {
      result += escapedValues[i];
    }
  }
  
  return result;
}
