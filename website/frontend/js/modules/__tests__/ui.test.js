import { jest } from '@jest/globals';
import { showStatus, showError, renderParamInput } from '../ui.js';
import { safeHTML } from '../utils.js';

describe('showStatus', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
    const statusBar = document.createElement('div');
    statusBar.id = 'status-bar';
    document.body.appendChild(statusBar);
  });

  it('should set the status bar text', () => {
    showStatus('操作成功');
    const status = document.getElementById('status-bar');
    expect(status.textContent).toBe('操作成功');
  });

  it('should remove the "error" class from the status bar', () => {
    const status = document.getElementById('status-bar');
    status.classList.add('error');

    showStatus('已重置');
    expect(status.classList.contains('error')).toBe(false);
  });

  it('should overwrite previous text', () => {
    const status = document.getElementById('status-bar');
    status.textContent = '旧消息';

    showStatus('新消息');
    expect(status.textContent).toBe('新消息');
  });
});

describe('showError', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    document.body.innerHTML = '';
    const statusBar = document.createElement('div');
    statusBar.id = 'status-bar';
    document.body.appendChild(statusBar);
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('should display error message with prefix', () => {
    showError('网络错误');
    const status = document.getElementById('status-bar');
    expect(status.textContent).toContain('网络错误');
  });

  it('should add the "error" class to the status bar', () => {
    showError('出错了');
    const status = document.getElementById('status-bar');
    expect(status.classList.contains('error')).toBe(true);
  });

  it('should store the error message in dataset.error', () => {
    showError('严重错误');
    const status = document.getElementById('status-bar');
    expect(status.dataset.error).toBe('严重错误');
  });

  it('should auto-clear the error after 5 seconds', () => {
    showError('临时错误');
    const status = document.getElementById('status-bar');

    // Before 5s, error should still be visible
    jest.advanceTimersByTime(4000);
    expect(status.textContent).not.toBe('');

    // At exactly 5s, it should clear
    jest.advanceTimersByTime(1000);
    expect(status.textContent).toBe('');
    expect(status.classList.contains('error')).toBe(false);
  });

  it('should remove dataset.error after clearing', () => {
    showError('临时错误');
    jest.advanceTimersByTime(5000);
    const status = document.getElementById('status-bar');
    expect(status.dataset.error).toBeUndefined();
  });

  it('should set an onclick handler that alerts the error', () => {
    // Mock alert
    const alertSpy = jest.spyOn(window, 'alert').mockImplementation(() => {});

    showError('点击查看详情');
    const status = document.getElementById('status-bar');

    // Simulate click
    status.onclick();
    expect(alertSpy).toHaveBeenCalledWith('点击查看详情');

    alertSpy.mockRestore();
  });
});

describe('renderParamInput', () => {
  it('should render a text input by default', () => {
    const param = { Key: 'name', Label: '名称' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('<input');
    expect(html).toContain('name="name"');
    expect(html).toContain('type="text"');
  });

  it('should render a text input with placeholder', () => {
    const param = { Key: 'email', Label: '邮箱', Placeholder: '请输入邮箱' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('placeholder="请输入邮箱"');
  });

  it('should render a textarea for type "textarea"', () => {
    const param = { Key: 'description', Type: 'textarea', Label: '描述' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('<textarea');
    expect(html).toContain('name="description"');
    expect(html).not.toContain('<input');
  });

  it('should add required attribute when param is required', () => {
    const param = { Key: 'name', Label: '名称', Required: true };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('required');
  });

  it('should omit required attribute when not required', () => {
    const param = { Key: 'name', Label: '名称', Required: false };
    const html = renderParamInput(param, safeHTML);
    expect(html).not.toContain('required');
  });

  it('should render radio inputs for type "select" with string options', () => {
    const param = {
      Key: 'mode',
      Type: 'select',
      Label: '模式',
      Options: ['fast', 'slow'],
    };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('radio-group');
    expect(html).toContain('type="radio"');
    expect(html).toContain('value="fast"');
    expect(html).toContain('value="slow"');
  });

  it('should render radio inputs for type "select" with object options', () => {
    const param = {
      Key: 'mode',
      Type: 'select',
      Label: '模式',
      Options: [
        { value: 'fast', label: '快速' },
        { value: 'slow', label: '慢速' },
      ],
    };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('value="fast"');
    expect(html).toContain('快速');
    expect(html).toContain('value="slow"');
    expect(html).toContain('慢速');
  });

  it('should handle "value:label" string option format', () => {
    const param = {
      Key: 'mode',
      Type: 'select',
      Label: '模式',
      Options: ['fast:快速', 'slow:慢速'],
    };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('value="fast"');
    expect(html).toContain('快速');
    expect(html).toContain('value="slow"');
    expect(html).toContain('慢速');
  });

  it('should render an input with a custom type (e.g., number, email)', () => {
    const param = { Key: 'count', Type: 'number', Label: '数量' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('type="number"');
  });

  it('should escape param key and placeholder to prevent XSS', () => {
    const param = {
      Key: '<script>',
      Label: '恶意',
      Placeholder: '"><script>alert(1)',
    };
    const html = renderParamInput(param, safeHTML);
    expect(html).not.toContain('<script>');
    expect(html).toContain('&lt;script&gt;');
  });

  it('should handle empty Options gracefully for select type (falls through to default input)', () => {
    const param = {
      Key: 'mode',
      Type: 'select',
      Label: '模式',
      Options: [],
    };
    const html = renderParamInput(param, safeHTML);
    // When Options is empty, the select branch is skipped → renders regular input
    expect(html).toContain('<input');
    expect(html).not.toContain('radio-group');
  });

  it('should handle missing Key by using empty string', () => {
    const param = { Label: '无名' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('name=""');
  });

  it('should treat type "select" without Options as regular text input', () => {
    const param = { Key: 'mode', Type: 'select', Label: '模式' };
    const html = renderParamInput(param, safeHTML);
    expect(html).toContain('<input');
    expect(html).not.toContain('radio-group');
  });
});
