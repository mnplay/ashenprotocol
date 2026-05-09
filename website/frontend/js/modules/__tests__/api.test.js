import { jest } from '@jest/globals';
import { loadConfig, executeAISkill } from '../api.js';

describe('loadConfig', () => {
  const mockData = {
    code: 0,
    data: {
      Tools: [{ Id: 'tool1', Name: 'Tool 1' }],
      Categories: [{ Id: 'cat1', Name: 'Cat 1' }],
    },
  };

  beforeEach(() => {
    window.__ENV__ = { API_BASE: 'http://127.0.0.1:6622' };
    global.fetch = jest.fn();
  });

  afterEach(() => {
    delete window.__ENV__;
    delete global.fetch;
  });

  it('should fetch config from the correct URL', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve(mockData),
    });

    await loadConfig(jest.fn(), jest.fn(), jest.fn());

    expect(global.fetch).toHaveBeenCalledWith(
      'http://127.0.0.1:6622/api/config'
    );
  });

  it('should return config data on success', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve(mockData),
    });

    const result = await loadConfig(jest.fn(), jest.fn(), jest.fn());
    expect(result).toEqual(mockData.data);
  });

  it('should call showError and return null when API returns error code', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({ code: 1, message: '加载失败' }),
    });

    const showError = jest.fn();
    const result = await loadConfig(jest.fn(), jest.fn(), showError);

    expect(result).toBeNull();
    expect(showError).toHaveBeenCalledWith(
      expect.stringContaining('加载失败')
    );
  });

  it('should call showError and return null on fetch failure', async () => {
    global.fetch.mockRejectedValue(new Error('Network error'));

    const showError = jest.fn();
    const result = await loadConfig(jest.fn(), jest.fn(), showError);

    expect(result).toBeNull();
    expect(showError).toHaveBeenCalledWith(
      expect.stringContaining('Network error')
    );
  });

  it('should not require any auth headers', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve(mockData),
    });

    await loadConfig(jest.fn(), jest.fn(), jest.fn());

    const call = global.fetch.mock.calls[0];
    // no Authorization header should be sent
    if (call[1] && call[1].headers) {
      expect(call[1].headers.Authorization).toBeUndefined();
    }
  });
});

describe('executeAISkill', () => {
  beforeEach(() => {
    document.body.innerHTML = `
      <textarea id="ai-instruction-input">test instruction</textarea>
      <button id="ai-execute-btn">执行</button>
      <div id="ai-result-area"></div>
    `;
    window.__ENV__ = { API_BASE: 'http://127.0.0.1:6622' };
    global.fetch = jest.fn();
  });

  afterEach(() => {
    document.body.innerHTML = '';
    delete window.__ENV__;
    delete global.fetch;
  });

  it('should return success false when DOM elements are missing', async () => {
    document.body.innerHTML = '';
    const result = await executeAISkill('test', jest.fn());
    expect(result).toEqual({ success: false });
  });

  it('should call showError and return when instruction is empty', async () => {
    const showError = jest.fn();
    const result = await executeAISkill('', showError);
    expect(result).toEqual({ success: false });
    expect(showError).toHaveBeenCalledWith('请输入指令');
  });

  it('should call showError when instruction is too short', async () => {
    const showError = jest.fn();
    const result = await executeAISkill('abc', showError);
    expect(result).toEqual({ success: false });
    expect(showError).toHaveBeenCalledWith('指令太短，请输入至少5个字符');
  });

  it('should call showError when instruction is too long', async () => {
    const showError = jest.fn();
    const result = await executeAISkill('a'.repeat(1001), showError);
    expect(result).toEqual({ success: false });
    expect(showError).toHaveBeenCalledWith('指令太长，最多允许1000个字符');
  });

  it('should call showError for dangerous script content', async () => {
    const showError = jest.fn();
    const result = await executeAISkill('<script>alert(1)</script>', showError);
    expect(result).toEqual({ success: false });
    expect(showError).toHaveBeenCalledWith(
      '指令包含潜在的危险内容，请修改后重试'
    );
  });

  it('should call showError for dangerous characters', async () => {
    const showError = jest.fn();
    const result = await executeAISkill('test;', showError);
    expect(result).toEqual({ success: false });
    expect(showError).toHaveBeenCalledWith(
      expect.stringContaining('特殊字符')
    );
  });

  it('should make a POST request with correct URL and body', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({ code: 0, data: { result: 'ok' } }),
    });

    await executeAISkill('sync tracking number SF123', jest.fn());

    expect(global.fetch).toHaveBeenCalledWith(
      'http://127.0.0.1:6622/api/ai/skill',
      expect.objectContaining({
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ instruction: 'sync tracking number SF123' }),
      })
    );
  });

  it('should not include Authorization header in API call', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({ code: 0, data: {} }),
    });

    await executeAISkill('sync tracking', jest.fn());

    const call = global.fetch.mock.calls[0];
    expect(call[1].headers.Authorization).toBeUndefined();
  });

  it('should return success data on API success', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({
        code: 0,
        data: { result: 'executed', summary: 'done' },
      }),
    });

    const result = await executeAISkill('sync tracking', jest.fn());
    expect(result).toEqual({
      success: true,
      data: { result: 'executed', summary: 'done' },
    });
  });

  it('should return error message on API error code', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({ code: 1, message: '技能未找到' }),
    });

    const result = await executeAISkill('sync tracking', jest.fn());
    expect(result).toEqual({
      success: false,
      message: '技能未找到',
    });
  });

  it('should return error on fetch exception', async () => {
    global.fetch.mockRejectedValue(new Error('Connection refused'));

    const result = await executeAISkill('sync tracking', jest.fn());
    expect(result).toEqual({
      success: false,
      error: 'Connection refused',
    });
  });

  it('should disable the execute button during API call and re-enable afterwards', async () => {
    global.fetch.mockResolvedValue({
      json: () => Promise.resolve({ code: 0, data: {} }),
    });

    const btn = document.getElementById('ai-execute-btn');
    const fetchPromise = executeAISkill('sync tracking', jest.fn());

    expect(btn.disabled).toBe(true);
    expect(btn.textContent).toBe('执行中...');

    await fetchPromise;

    expect(btn.disabled).toBe(false);
    expect(btn.textContent).toBe('执行');
  });

  it('should re-enable the button even when fetch fails', async () => {
    global.fetch.mockRejectedValue(new Error('fail'));

    const btn = document.getElementById('ai-execute-btn');
    await executeAISkill('sync tracking', jest.fn());

    expect(btn.disabled).toBe(false);
    expect(btn.textContent).toBe('执行');
  });
});
