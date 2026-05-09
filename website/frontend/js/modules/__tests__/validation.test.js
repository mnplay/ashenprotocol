import { jest } from '@jest/globals';
import { validateForm, validateAIInstruction } from '../validation.js';

describe('validateForm', () => {
  function createForm(values) {
    const form = document.createElement('form');
    Object.entries(values).forEach(([key, value]) => {
      const input = document.createElement('input');
      input.name = key;
      input.value = value;
      form.appendChild(input);
    });
    return form;
  }

  it('should pass validation for valid form with all required fields filled', () => {
    const form = createForm({ name: 'test', email: 'a@b.com' });
    const tool = {
      Params: [
        { Key: 'name', Required: true, Label: '名称' },
        { Key: 'email', Required: true, Label: '邮箱' },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(true);
    expect(result.errors).toHaveLength(0);
    expect(result.params).toEqual({ name: 'test', email: 'a@b.com' });
  });

  it('should fail when a required field is missing', () => {
    const form = createForm({ name: '' });
    const tool = {
      Params: [
        { Key: 'name', Required: true, Label: '名称' },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"名称" 是必填字段');
  });

  it('should fail when a required field is whitespace-only', () => {
    const form = createForm({ name: '   ' });
    const tool = {
      Params: [
        { Key: 'name', Required: true, Label: '名称' },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"名称" 是必填字段');
  });

  it('should validate against a regex pattern', () => {
    const form = createForm({ code: 'abc' });
    const tool = {
      Params: [
        {
          Key: 'code',
          Label: '验证码',
          validation: {
            pattern: '^\\d{6}$',
            message: '请输入6位数字',
          },
        },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"验证码" 格式无效: 请输入6位数字');
  });

  it('should pass pattern validation when value matches', () => {
    const form = createForm({ code: '123456' });
    const tool = {
      Params: [
        {
          Key: 'code',
          Label: '验证码',
          validation: {
            pattern: '^\\d{6}$',
            message: '请输入6位数字',
          },
        },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(true);
  });

  it('should check minLength', () => {
    const form = createForm({ name: 'ab' });
    const tool = {
      Params: [
        {
          Key: 'name',
          Label: '名称',
          validation: { minLength: 3 },
        },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"名称" 长度不能少于 3 个字符');
  });

  it('should check maxLength', () => {
    const form = createForm({ name: 'a'.repeat(20) });
    const tool = {
      Params: [
        {
          Key: 'name',
          Label: '名称',
          validation: { maxLength: 10 },
        },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"名称" 长度不能超过 10 个字符');
  });

  it('should validate allowedValues', () => {
    const form = createForm({ mode: 'auto' });
    const tool = {
      Params: [
        {
          Key: 'mode',
          Label: '模式',
          validation: { allowedValues: ['fast', 'slow'] },
        },
      ],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"模式" 必须是以下值之一: fast, slow');
  });

  it('should detect dangerous HTML characters', () => {
    const form = createForm({ comment: '<script>evil()</script>' });
    const tool = {
      Params: [{ Key: 'comment', Label: '备注' }],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"备注" 包含潜在的危险字符');
  });

  it('should detect dangerous special characters (;, |, &, etc.)', () => {
    const form = createForm({ cmd: 'ls; rm -rf /' });
    const tool = {
      Params: [{ Key: 'cmd', Label: '命令' }],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toEqual(
      expect.arrayContaining([expect.stringMatching(/包含特殊字符.*";"/)])
    );
  });

  it('should reject values exceeding 10240 characters', () => {
    const form = createForm({ text: 'a'.repeat(10241) });
    const tool = {
      Params: [{ Key: 'text', Label: '文本' }],
    };

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(false);
    expect(result.errors).toContain('"文本" 内容过长，最大允许10240个字符');
  });

  it('should return empty params and no errors when tool has no Params', () => {
    const form = createForm({ name: 'test' });
    const tool = {};

    const result = validateForm(form, tool);
    expect(result.isValid).toBe(true);
    expect(result.errors).toHaveLength(0);
  });
});

describe('validateAIInstruction', () => {
  it('should return valid for a normal instruction', () => {
    const result = validateAIInstruction('同步顺丰物流轨迹');
    expect(result.isValid).toBe(true);
  });

  it('should fail for empty instruction', () => {
    const result = validateAIInstruction('');
    expect(result.isValid).toBe(false);
    expect(result.error).toBe('请输入指令');
  });

  it('should fail for whitespace-only instruction', () => {
    const result = validateAIInstruction('   ');
    expect(result.isValid).toBe(false);
    expect(result.error).toBe('请输入指令');
  });

  it('should fail for instruction shorter than 5 characters', () => {
    const result = validateAIInstruction('abc');
    expect(result.isValid).toBe(false);
    expect(result.error).toBe('指令太短，请输入至少5个字符');
  });

  it('should fail for instruction longer than 1000 characters', () => {
    const result = validateAIInstruction('a'.repeat(1001));
    expect(result.isValid).toBe(false);
    expect(result.error).toBe('指令太长，最多允许1000个字符');
  });

  it('should detect script tags', () => {
    const result = validateAIInstruction('<script>alert(1)</script>');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('script标签');
  });

  it('should detect event handler patterns', () => {
    const result = validateAIInstruction('click here onclick="evil()"');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('事件处理器');
  });

  it('should detect javascript: protocol', () => {
    const result = validateAIInstruction('click javascript:alert(1)');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('javascript协议');
  });

  it('should detect data: protocol', () => {
    // Use an instruction that contains data: but not <script> (script pattern is checked first)
    const result = validateAIInstruction('use data:image/svg+xml to load content');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('data协议');
  });

  it('should detect vbscript: protocol', () => {
    const result = validateAIInstruction('vbscript:msgbox("evil")');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('vbscript协议');
  });

  it('should detect CSS expression()', () => {
    const result = validateAIInstruction('expression(alert(1))');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('expression');
  });

  it('should detect eval()', () => {
    const result = validateAIInstruction('eval("alert(1)")');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('eval');
  });

  it('should detect dangerous characters like ;', () => {
    const result = validateAIInstruction('do something; bad');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('";"');
  });

  it('should detect dangerous characters like |', () => {
    const result = validateAIInstruction('ls | grep test');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('"|"');
  });

  it('should detect dangerous characters like $', () => {
    const result = validateAIInstruction('$HOME');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('"$"');
  });

  it('should detect dangerous characters like backtick', () => {
    const result = validateAIInstruction('ls `pwd`');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('"`"');
  });

  it('should detect newlines in instruction', () => {
    const result = validateAIInstruction('line1\nline2');
    expect(result.isValid).toBe(false);
    // The error message contains the actual newline character
    expect(result.error).toContain('特殊字符');
  });

  it('should prioritise dangerous pattern detection over character checks', () => {
    // script tag pattern should be caught before individual char checks
    const result = validateAIInstruction('<script>');
    expect(result.isValid).toBe(false);
    expect(result.error).toContain('script标签');
  });
});
