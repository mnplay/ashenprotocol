import { jest } from '@jest/globals';
import {
  hideSearchDropdown,
  filterByCategory,
  switchToTab,
  createDebouncedRenderToolList,
} from '../search.js';

describe('hideSearchDropdown', () => {
  beforeEach(() => {
    document.body.innerHTML = '';
  });

  it('should remove the "visible" class and clear innerHTML', () => {
    const dropdown = document.createElement('div');
    dropdown.id = 'search-dropdown';
    dropdown.className = 'visible';
    dropdown.innerHTML = '<div>results</div>';
    document.body.appendChild(dropdown);

    hideSearchDropdown();

    expect(dropdown.classList.contains('visible')).toBe(false);
    expect(dropdown.innerHTML).toBe('');
  });

  it('should do nothing if the dropdown element does not exist', () => {
    expect(() => hideSearchDropdown()).not.toThrow();
  });
});

describe('filterByCategory', () => {
  beforeEach(() => {
    document.body.innerHTML = `
      <div class="category-tab active">全部</div>
      <div class="category-tab">物流</div>
      <div class="category-tab">订单</div>
    `;
  });

  it('should remove "active" from all category tabs', () => {
    const target = document.querySelectorAll('.category-tab')[1];
    filterByCategory('logistics', target);

    document.querySelectorAll('.category-tab').forEach((tab) => {
      if (tab === target) {
        expect(tab.classList.contains('active')).toBe(true);
      } else {
        expect(tab.classList.contains('active')).toBe(false);
      }
    });
  });

  it('should add "active" to the clicked tab element', () => {
    const target = document.querySelectorAll('.category-tab')[2];
    const result = filterByCategory('orders', target);

    expect(target.classList.contains('active')).toBe(true);
    expect(result).toBe('orders');
  });

  it('should return the category id', () => {
    const target = document.querySelectorAll('.category-tab')[0];
    const result = filterByCategory(null, target);
    expect(result).toBeNull();
  });

  it('should work with a single tab', () => {
    document.body.innerHTML = '<div class="category-tab active">全部</div>';
    const tab = document.querySelector('.category-tab');
    const result = filterByCategory('single', tab);

    expect(tab.classList.contains('active')).toBe(true);
    expect(result).toBe('single');
  });
});

describe('switchToTab', () => {
  beforeEach(() => {
    document.body.innerHTML = `
      <div class="sidebar-tab active" data-tab="tools">工具</div>
      <div class="sidebar-tab" data-tab="ai-skills">AI技能</div>
      <div class="sidebar-tab" data-tab="settings">设置</div>
    `;
  });

  it('should set the correct tab as active', () => {
    switchToTab('ai-skills');
    const aiTab = document.querySelector('.sidebar-tab[data-tab="ai-skills"]');
    expect(aiTab.classList.contains('active')).toBe(true);
  });

  it('should remove active from the previously active tab', () => {
    switchToTab('ai-skills');
    const toolsTab = document.querySelector('.sidebar-tab[data-tab="tools"]');
    expect(toolsTab.classList.contains('active')).toBe(false);
  });

  it('should return the tab name', () => {
    const result = switchToTab('settings');
    expect(result).toBe('settings');
  });

  it('should handle switching to "tools" tab — activates tools, deactivates ai-skills', () => {
    // First switch to ai-skills
    switchToTab('ai-skills');
    // Then switch back to tools
    const result = switchToTab('tools');

    const toolsTab = document.querySelector('.sidebar-tab[data-tab="tools"]');
    const aiTab = document.querySelector('.sidebar-tab[data-tab="ai-skills"]');

    expect(toolsTab.classList.contains('active')).toBe(true);
    expect(aiTab.classList.contains('active')).toBe(false);
    expect(result).toBe('tools');
  });

  it('should handle missing sidebar tabs gracefully', () => {
    document.body.innerHTML = '';
    expect(() => switchToTab('tools')).not.toThrow();
  });
});

describe('createDebouncedRenderToolList', () => {
  beforeEach(() => {
    jest.useFakeTimers();
    document.body.innerHTML = `
      <input id="search-input" value="" />
      <button id="search-clear" style="display:none"></button>
    `;
  });

  afterEach(() => {
    jest.useRealTimers();
    document.body.innerHTML = '';
  });

  it('should return a function', () => {
    const debouncedFn = createDebouncedRenderToolList(
      300,
      jest.fn(),
      jest.fn(),
      jest.fn()
    );
    expect(typeof debouncedFn).toBe('function');
  });

  it('should call showSearchDropdown when search term is non-empty', () => {
    document.getElementById('search-input').value = 'test';

    const showSearchDropdown = jest.fn();
    const hideSearchDropdown = jest.fn();
    const renderToolList = jest.fn();

    const debouncedFn = createDebouncedRenderToolList(
      300,
      showSearchDropdown,
      hideSearchDropdown,
      renderToolList
    );

    debouncedFn();
    jest.advanceTimersByTime(300);

    expect(showSearchDropdown).toHaveBeenCalledWith('test');
    expect(hideSearchDropdown).not.toHaveBeenCalled();
    expect(renderToolList).not.toHaveBeenCalled();
  });

  it('should call hideSearchDropdown and renderToolList when term is empty', () => {
    document.getElementById('search-input').value = '';

    const showSearchDropdown = jest.fn();
    const hideSearchDropdown = jest.fn();
    const renderToolList = jest.fn();

    const debouncedFn = createDebouncedRenderToolList(
      300,
      showSearchDropdown,
      hideSearchDropdown,
      renderToolList
    );

    debouncedFn();
    jest.advanceTimersByTime(300);

    expect(hideSearchDropdown).toHaveBeenCalled();
    expect(renderToolList).toHaveBeenCalled();
    expect(showSearchDropdown).not.toHaveBeenCalled();
  });

  it('should show the clear button when term is non-empty', () => {
    document.getElementById('search-input').value = 'hello';

    const clearBtn = document.getElementById('search-clear');
    clearBtn.style.display = 'none';

    const debouncedFn = createDebouncedRenderToolList(
      300,
      jest.fn(),
      jest.fn(),
      jest.fn()
    );

    debouncedFn();
    jest.advanceTimersByTime(300);

    expect(clearBtn.style.display).toBe('block');
  });

  it('should hide the clear button when term is empty', () => {
    document.getElementById('search-input').value = '';

    const clearBtn = document.getElementById('search-clear');
    clearBtn.style.display = 'block';

    const debouncedFn = createDebouncedRenderToolList(
      300,
      jest.fn(),
      jest.fn(),
      jest.fn()
    );

    debouncedFn();
    jest.advanceTimersByTime(300);

    expect(clearBtn.style.display).toBe('none');
  });

  it('should debounce: only execute once for rapid calls', () => {
    document.getElementById('search-input').value = 'test';

    const showSearchDropdown = jest.fn();

    const debouncedFn = createDebouncedRenderToolList(
      300,
      showSearchDropdown,
      jest.fn(),
      jest.fn()
    );

    debouncedFn();
    debouncedFn();
    debouncedFn();
    jest.advanceTimersByTime(300);

    expect(showSearchDropdown).toHaveBeenCalledTimes(1);
  });

  it('should handle missing DOM elements gracefully', () => {
    document.body.innerHTML = '';

    const debouncedFn = createDebouncedRenderToolList(
      300,
      jest.fn(),
      jest.fn(),
      jest.fn()
    );

    expect(() => {
      debouncedFn();
      jest.advanceTimersByTime(300);
    }).not.toThrow();
  });
});
