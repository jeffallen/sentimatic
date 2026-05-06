document.addEventListener('DOMContentLoaded', () => {
  const ta = document.querySelector('textarea');
  if (ta) ta.focus();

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
});
