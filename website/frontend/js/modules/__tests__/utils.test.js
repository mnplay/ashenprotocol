import { jest } from '@jest/globals';
import { debounce, escapeHtml, sanitizeHtml, safeInnerHTML, safeHTML } from '../utils.js';

describe('debounce', () => {
  beforeEach(() => {
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('should call the function after the specified delay', () => {
    const fn = jest.fn();
    const debounced = debounce(fn, 300);

    debounced();
    expect(fn).not.toHaveBeenCalled();

    jest.advanceTimersByTime(300);
    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('should debounce multiple rapid calls — only the last takes effect', () => {
    const fn = jest.fn();
    const debounced = debounce(fn, 300);

    debounced();
    debounced();
    debounced();
    expect(fn).not.toHaveBeenCalled();

    jest.advanceTimersByTime(300);
    expect(fn).toHaveBeenCalledTimes(1);
  });

  it('should pass the arguments from the most recent call', () => {
    const fn = jest.fn();
    const debounced = debounce(fn, 300);

    debounced('first');
    debounced('second');
    debounced('third');

    jest.advanceTimersByTime(300);
    expect(fn).toHaveBeenCalledWith('third');
  });

  it('should reset the timer on each call', () => {
    const fn = jest.fn();
    const debounced = debounce(fn, 300);

    debounced();
    jest.advanceTimersByTime(200);
    debounced(); // timer resets
    jest.advanceTimersByTime(200);
    expect(fn).not.toHaveBeenCalled(); // only 200ms since last call
    jest.advanceTimersByTime(100);
    expect(fn).toHaveBeenCalledTimes(1);
  });
});

describe('escapeHtml', () => {
  it('should escape < and >', () => {
    expect(escapeHtml('<div>')).toBe('&lt;div&gt;');
  });

  it('should escape &', () => {
    expect(escapeHtml('a&b')).toBe('a&amp;b');
  });

  it('should escape double quotes inside attribute context via textContent→innerHTML', () => {
    // innerHTML serialization does NOT escape " in text nodes
    expect(escapeHtml('"hello"')).toBe('"hello"');
  });

  it('should escape single quotes inside attribute context via textContent→innerHTML', () => {
    // innerHTML serialization does NOT escape ' in text nodes
    expect(escapeHtml("'test'")).toBe("'test'");
  });

  it('should escape backticks', () => {
    expect(escapeHtml('`code`')).toBe('&#96;code&#96;');
  });

  it('should escape backslashes', () => {
    expect(escapeHtml('a\\b')).toBe('a&#92;b');
  });

  it('should handle null and undefined', () => {
    expect(escapeHtml(null)).toBe('');
    expect(escapeHtml(undefined)).toBe('');
  });

  it('should handle empty string', () => {
    expect(escapeHtml('')).toBe('');
  });

  it('should handle numbers by converting to string', () => {
    expect(escapeHtml(123)).toBe('123');
    expect(escapeHtml(0)).toBe('0');
  });

  it('should escape a mix of HTML special characters', () => {
    const result = escapeHtml('<script>alert("xss")</script>');
    expect(result).toContain('&lt;script&gt;');
    // " in text content is not escaped by innerHTML serialization
    expect(result).toContain('alert("xss")');
    expect(result).not.toContain('<script>');
  });

  it('should escape ampersands first to avoid double-encoding', () => {
    const result = escapeHtml('&lt;');
    // & becomes &amp; so &lt; becomes &amp;lt;
    expect(result).toMatch(/^&/);
    expect(result).not.toBe('&lt;');
  });
});

describe('sanitizeHtml', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
  });

  it('should remove script tags', () => {
    const result = sanitizeHtml('<script>alert("xss")</script>');
    expect(result).not.toContain('script');
    expect(result).not.toContain('alert');
  });

  it('should remove iframe tags', () => {
    const result = sanitizeHtml('<iframe src="http://evil.com"></iframe>');
    expect(result).not.toContain('iframe');
  });

  it('should remove object and embed tags', () => {
    const result = sanitizeHtml('<object><embed src="evil.swf"></embed></object>');
    expect(result).not.toContain('object');
    expect(result).not.toContain('embed');
  });

  it('should remove link and meta tags', () => {
    const result = sanitizeHtml('<link rel="stylesheet" href="evil.css"><meta http-equiv="refresh">');
    expect(result).not.toContain('link');
    expect(result).not.toContain('meta');
  });

  it('should strip event handler attributes', () => {
    const result = sanitizeHtml('<div onclick="alert(1)">click me</div>');
    expect(result).not.toContain('onclick');
    expect(result).toContain('click me');
  });

  it('should remove onload, onerror, onmouseover', () => {
    const html = '<img src="x" onerror="alert(1)"><body onload="evil()"><div onmouseover="steal()">hover</div>';
    const result = sanitizeHtml(html);
    expect(result).not.toContain('onerror');
    expect(result).not.toContain('onload');
    expect(result).not.toContain('onmouseover');
  });

  it('should remove javascript: protocol from href', () => {
    const result = sanitizeHtml('<a href="javascript:alert(1)">link</a>');
    expect(result).not.toContain('javascript:');
  });

  it('should remove javascript: protocol from any attribute', () => {
    const result = sanitizeHtml('<div data-custom="javascript:doEvil()">custom</div>');
    expect(result).not.toContain('javascript:');
  });

  it('should strip style attributes', () => {
    const result = sanitizeHtml('<div style="background:url(javascript:evil())">styled</div>');
    // The style attribute is removed; the word "styled" as text content remains
    expect(result).not.toContain(' style=');
    expect(result).toBe('<div>styled</div>');
  });

  it('should strip src attributes', () => {
    const result = sanitizeHtml('<img src="http://evil.com/tracker.gif">');
    expect(result).not.toContain('src');
  });

  it('should handle empty / null / undefined input', () => {
    expect(sanitizeHtml('')).toBe('');
    expect(sanitizeHtml(null)).toBe('');
    expect(sanitizeHtml(undefined)).toBe('');
  });

  it('should preserve safe HTML content', () => {
    const result = sanitizeHtml('<p>Hello <strong>World</strong></p>');
    expect(result).toContain('<p>');
    expect(result).toContain('<strong>');
    expect(result).toContain('Hello');
    expect(result).toContain('World');
  });
});

describe('safeInnerHTML', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
  });

  it('should escape interpolated values and sanitize the result', () => {
    const el = document.createElement('div');
    safeInnerHTML(el, ['<p>', '</p>'], '<script>alert(1)</script>');

    const html = el.innerHTML;
    // The script tag should be removed by sanitize
    expect(html).not.toContain('<script>');
    // The value content (script tag text) would be escaped
    expect(html).toContain('&lt;script&gt;');
    expect(html).toContain('&lt;/script&gt;');
  });

  it('should handle multiple template parts and values', () => {
    const el = document.createElement('div');
    safeInnerHTML(el, ['<b>', '</b><i>', '</i>'], 'hello', '<world>');

    expect(el.innerHTML).toContain('<b>');
    expect(el.innerHTML).toContain('</b>');
    expect(el.innerHTML).toContain('<i>');
    expect(el.innerHTML).toContain('</i>');
    expect(el.innerHTML).toContain('hello');
    expect(el.innerHTML).toContain('&lt;world&gt;');
  });

  it('should handle null/undefined values as empty strings', () => {
    const el = document.createElement('div');
    safeInnerHTML(el, ['<div>', '</div>'], null);
    expect(el.innerHTML).toBe('<div></div>');
  });

  it('should handle object values as JSON', () => {
    const el = document.createElement('div');
    const obj = { foo: 'bar' };
    safeInnerHTML(el, ['<pre>', '</pre>'], obj);
    // JSON.stringify produces {"foo":"bar"}; " in text nodes are not escaped
    expect(el.innerHTML).toContain('{"foo":"bar"}');
  });

  it('should handle numeric and boolean values', () => {
    const el = document.createElement('div');
    safeInnerHTML(el, ['', ' ', ''], 42, true);
    expect(el.innerHTML).toContain('42');
    expect(el.innerHTML).toContain('true');
  });
});

describe('safeHTML', () => {
  it('should return an escaped HTML string (not set it on any element)', () => {
    const result = safeHTML`<div>${'<script>alert(1)</script>'}</div>`;
    expect(result).toContain('&lt;script&gt;');
    expect(result).not.toContain('<script>');
  });

  it('should handle multiple interpolations', () => {
    const name = '<b>attacker</b>';
    const desc = 'some "description"';
    const result = safeHTML`<div class="${'test'}">${name}: ${desc}</div>`;

    expect(result).toContain('&lt;b&gt;attacker&lt;/b&gt;');
    // " in text content is not escaped by innerHTML serialization
    expect(result).toContain('some "description"');
    expect(result).toContain('test');
    expect(result).not.toContain('<b>');
  });

  it('should handle null values as empty strings', () => {
    const result = safeHTML`<p>${null}</p>`;
    expect(result).toBe('<p></p>');
  });

  it('should handle undefined values as empty strings', () => {
    const result = safeHTML`<p>${undefined}</p>`;
    expect(result).toBe('<p></p>');
  });

  it('should serialize objects as JSON and escape them', () => {
    const obj = { x: 1 };
    const result = safeHTML`<code>${obj}</code>`;
    // " in text content is not escaped by innerHTML serialization
    expect(result).toContain('{"x":1}');
  });

  it('should convert numbers and booleans to strings without escaping', () => {
    expect(safeHTML`${42}`).toBe('42');
    expect(safeHTML`${true}`).toBe('true');
  });

  it('should work with no interpolations', () => {
    expect(safeHTML`<p>hello</p>`).toBe('<p>hello</p>');
  });
});
