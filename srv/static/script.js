document.addEventListener('DOMContentLoaded', () => {
  const ta = document.querySelector('textarea');
  if (ta) ta.focus();

  // Light/dark theme toggle. Defaults to the OS theme; an explicit choice is
  // stored in localStorage and applied via the data-theme attribute.
  const themeToggle = document.getElementById('themeToggle');
  if (themeToggle) {
    const root = document.documentElement;
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)');
    const effectiveTheme = () => {
      const set = root.getAttribute('data-theme');
      if (set === 'dark' || set === 'light') return set;
      return prefersDark.matches ? 'dark' : 'light';
    };
    themeToggle.addEventListener('click', () => {
      const next = effectiveTheme() === 'dark' ? 'light' : 'dark';
      root.setAttribute('data-theme', next);
      try { localStorage.setItem('theme', next); } catch (e) {}
    });
    // If the user hasn't chosen explicitly, follow OS changes live.
    prefersDark.addEventListener('change', () => {
      let stored = null;
      try { stored = localStorage.getItem('theme'); } catch (e) {}
      if (stored !== 'dark' && stored !== 'light') {
        root.removeAttribute('data-theme');
      }
    });
  }

  // Cmd/Ctrl+Enter to submit
  const form = document.querySelector('.analyze-form');
  if (ta && form) {
    ta.addEventListener('keydown', (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') form.submit();
    });
  }

  // Reveal/hide toggle for profane entries
  document.querySelectorAll('.reveal-btn').forEach(btn => {
    btn.addEventListener('click', () => {
      const text = btn.previousElementSibling;
      text.classList.toggle('profane-blur');
      const showing = !text.classList.contains('profane-blur');
      btn.textContent = showing ? btn.dataset.hide : btn.dataset.show;
    });
  });

  // API debug modal
  const modal = document.getElementById('debugModal');
  const reqPre = document.getElementById('debugRequest');
  const resPre = document.getElementById('debugResponse');
  const closeBtn = document.getElementById('debugClose');

  if (modal && closeBtn) {
    closeBtn.addEventListener('click', () => modal.classList.remove('active'));
    modal.addEventListener('click', (e) => {
      if (e.target === modal) modal.classList.remove('active');
    });
    document.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') modal.classList.remove('active');
    });
  }

  document.querySelectorAll('.debug-btn').forEach(btn => {
    btn.addEventListener('click', async () => {
      const id = btn.dataset.id;
      reqPre.textContent = 'Loading...';
      resPre.textContent = 'Loading...';
      modal.classList.add('active');

      try {
        const resp = await fetch('/api-debug?id=' + id);
        const data = await resp.json();
        reqPre.textContent = data.request || '(empty)';
        resPre.textContent = data.response || '(empty)';
      } catch (err) {
        reqPre.textContent = 'Error loading data';
        resPre.textContent = err.message;
      }
    });
  });
});
