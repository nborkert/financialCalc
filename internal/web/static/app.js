// Progressive enhancement for First Paycheck Planner. Everything works
// without this file: the form GETs and the server re-renders. With it,
// results update as you type (debounced 300 ms) and the URL stays in sync.
(() => {
  'use strict';
  const form = document.querySelector('form[data-live]');
  const results = document.getElementById('results');
  const live = document.getElementById('live');

  const fmt = (out, v) => {
    const n = Number(v);
    const s = Number.isFinite(n) ? n.toLocaleString('en-US', { maximumFractionDigits: 2 }) : v;
    return (out.dataset.prefix || '') + s + (out.dataset.suffix || '');
  };

  const syncOutput = (input) => {
    const out = document.getElementById(input.id + '-out');
    if (out) out.textContent = fmt(out, input.value);
  };

  // Keep the address bar and every internal link on the current scenario.
  const setQuery = (q) => {
    history.replaceState(null, '', location.pathname + (q ? '?' + q : ''));
    document.querySelectorAll('a[data-keep-query]').forEach((a) => {
      const u = new URL(a.getAttribute('href'), location.href);
      u.search = q;
      a.setAttribute('href', u.pathname + u.search);
    });
  };

  let timer = 0;
  let ctrl = null;

  const refresh = async () => {
    const params = new URLSearchParams();
    for (const [k, v] of new FormData(form)) {
      if (typeof v === 'string' && v.trim() !== '') params.append(k, v);
    }
    if (ctrl) ctrl.abort();
    ctrl = new AbortController();
    results.classList.add('is-loading');
    try {
      const res = await fetch(form.getAttribute('action') + '?' + params.toString(), {
        headers: { 'X-Fragment': '1' },
        signal: ctrl.signal,
        credentials: 'same-origin',
      });
      if (!res.ok) return; // keep the old results; a full submit still works
      results.innerHTML = await res.text();
      const inner = results.firstElementChild;
      if (inner) {
        setQuery(inner.dataset.query || '');
        if (live) live.textContent = inner.dataset.headline || '';
      }
    } catch (e) {
      // Network error or aborted by a newer request: nothing to do.
    } finally {
      results.classList.remove('is-loading');
    }
  };

  if (form && results) {
    form.addEventListener('input', (e) => {
      if (e.target.type === 'range') syncOutput(e.target);
      clearTimeout(timer);
      timer = setTimeout(refresh, 300);
    });
  }

  const copy = document.querySelector('[data-copy]');
  const status = document.querySelector('.copy-status');
  if (copy && navigator.clipboard) {
    copy.hidden = false;
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(location.href);
        if (status) status.textContent = 'Link copied';
      } catch (e) {
        if (status) status.textContent = 'Copy failed; copy the address bar instead';
      }
    });
  }
})();
