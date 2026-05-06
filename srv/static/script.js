// Auto-focus textarea
document.addEventListener('DOMContentLoaded', () => {
  const ta = document.querySelector('textarea');
  if (ta) ta.focus();

  // Keyboard shortcut: Cmd/Ctrl+Enter to submit
  const form = document.querySelector('.analyze-form');
  if (ta && form) {
    ta.addEventListener('keydown', (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
        form.submit();
      }
    });
  }
});
