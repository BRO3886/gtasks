/* gtasks-docs main.js */

// Theme runs before paint to avoid a flash.
(function () {
  var stored = localStorage.getItem('gtasks-theme');
  document.documentElement.setAttribute('data-theme', stored || 'dark');
})();

document.addEventListener('DOMContentLoaded', function () {
  var html = document.documentElement;
  var themeBtn = document.getElementById('theme-toggle');

  function syncThemeLabel() {
    if (themeBtn) {
      themeBtn.textContent = html.getAttribute('data-theme') === 'dark' ? '○' : '●';
    }
  }

  if (themeBtn) {
    syncThemeLabel();
    themeBtn.addEventListener('click', function () {
      var next = html.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      html.setAttribute('data-theme', next);
      localStorage.setItem('gtasks-theme', next);
      syncThemeLabel();
    });
  }

  // Install tabs
  var tabs = Array.prototype.slice.call(document.querySelectorAll('.tab-btn'));
  var panels = document.querySelectorAll('.tab-panel');

  function activate(tab, focus) {
    var target = tab.getAttribute('data-tab');
    tabs.forEach(function (t) {
      var selected = t === tab;
      t.classList.toggle('active', selected);
      t.setAttribute('aria-selected', selected ? 'true' : 'false');
      t.tabIndex = selected ? 0 : -1;
    });
    panels.forEach(function (p) { p.classList.remove('active'); });
    var panel = document.getElementById('tab-' + target);
    if (panel) panel.classList.add('active');
    if (focus) tab.focus();
  }

  tabs.forEach(function (tab, index) {
    tab.addEventListener('click', function () { activate(tab, false); });
    tab.addEventListener('keydown', function (event) {
      var next = null;
      if (event.key === 'ArrowRight') next = tabs[(index + 1) % tabs.length];
      if (event.key === 'ArrowLeft') next = tabs[(index - 1 + tabs.length) % tabs.length];
      if (event.key === 'Home') next = tabs[0];
      if (event.key === 'End') next = tabs[tabs.length - 1];
      if (next) {
        event.preventDefault();
        activate(next, true);
      }
    });
  });

  // Copy buttons
  document.querySelectorAll('.copy-btn').forEach(function (copyBtn) {
    copyBtn.addEventListener('click', function () {
      var targetId = copyBtn.getAttribute('data-copy');
      var target = targetId ? document.getElementById(targetId) : null;
      if (!target) return;

      navigator.clipboard.writeText(target.textContent.trim()).then(function () {
        var original = copyBtn.textContent;
        copyBtn.textContent = 'copied';
        copyBtn.classList.add('copied');
        window.setTimeout(function () {
          copyBtn.textContent = original;
          copyBtn.classList.remove('copied');
        }, 1500);
      });
    });
  });

  // Active sidebar link
  var path = window.location.pathname;
  document.querySelectorAll('.sidebar-link').forEach(function (link) {
    var href = link.getAttribute('href');
    if (href === path || href === path.replace(/\/$/, '') || href + '/' === path) {
      link.classList.add('active');
    }
  });
});
