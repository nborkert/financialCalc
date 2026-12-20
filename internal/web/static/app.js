// Progressive enhancement: works fine without this file (the form GETs). With it, sliders
// appear and the form + results update as you type (300 ms debounce), URL kept in sync.
(() => {
  'use strict';
  const area = document.getElementById('live-area');
  const live = document.getElementById('live');
  const status = document.getElementById('fetch-status');
  const $ = (id) => document.getElementById(id);

  const num = (v) => (Number.isFinite(Number(v)) ? Number(v).toLocaleString('en-US', { maximumFractionDigits: 2 }) : v);
  // Show the value next to a slider and give screen readers a unit.
  const showValue = (range, v, out = $(range.dataset.sync + '-out')) => {
    if (!out) return;
    out.textContent = (out.dataset.prefix || '') + num(v) + (out.dataset.suffix || '');
    range.setAttribute('aria-valuetext', out.textContent + (out.dataset.per || ''));
  };
  const enhance = () => document.querySelectorAll('input[data-sync]').forEach((r) => { r.hidden = false; });

  const setQuery = (q) => {
    history.replaceState(null, '', location.pathname + (q ? '?' + q : ''));
    document.querySelectorAll('a[data-keep-query]').forEach((a) => {
      const u = new URL(a.getAttribute('href'), location.href);
      u.search = q;
      a.setAttribute('href', u.pathname + u.search);
    });
    document.querySelectorAll('a[data-strip]').forEach((a) => { // "Remove baby details": this URL minus those keys
      const p = new URLSearchParams(q), keys = a.dataset.strip.split(' '), had = keys.some((k) => p.has(k));
      keys.forEach((k) => p.delete(k)); const s = String(p); a.setAttribute('href', location.pathname + (s ? '?' + s : ''));
      a.parentElement.hidden = !had;
    });
  };

  // Swap in new form + results, keeping focus, caret, open sections and scroll.
  // While a slider is being dragged, only the results are replaced.
  const swap = (html) => {
    const doc = new DOMParser().parseFromString(html, 'text/html');
    const act = document.activeElement;
    if (act && act.type === 'range' && area.contains(act)) {
      const res = doc.getElementById('results');
      if (res) $('results').innerHTML = res.innerHTML;
    } else {
      const id = act && area.contains(act) ? act.id : '';
      const sel = id && act.type === 'text' ? [act.selectionStart, act.selectionEnd, act.value] : null;
      const open = [...area.querySelectorAll('details[id]')].map((d) => [d.id, d.open]);
      const y = window.scrollY;
      area.replaceChildren(...doc.body.childNodes);
      open.forEach(([d, o]) => { if ($(d) && o) $(d).open = true; });
      enhance();
      const el = id && $(id);
      if (el) el.focus({ preventScroll: true });
      if (el && sel) { el.value = sel[2]; el.setSelectionRange(sel[0], sel[1]); } // keep what's being typed
      window.scrollTo(0, y);
    }
    const inner = document.querySelector('#results .results-inner');
    if (inner) setQuery(inner.dataset.query || '');
    if (inner && live) live.textContent = inner.dataset.headline || '';
  };

  let timer = 0, ctrl = null;
  const fail = "Couldn't update. Press \u201cUpdate my results\u201d to try again.";
  const refresh = async () => {
    const form = area.querySelector('form');
    const params = new URLSearchParams();
    for (const [k, v] of new FormData(form)) if (typeof v === 'string' && v.trim() !== '') params.append(k, v);
    if (ctrl) ctrl.abort();
    const mine = (ctrl = new AbortController());
    $('results').classList.add('is-loading');
    try {
      const res = await fetch(form.getAttribute('action') + '?' + params, { headers: { 'X-Fragment': 'all' }, signal: mine.signal });
      if (status) status.textContent = res.ok ? '' : res.status === 414 ? 'That scenario is too long to save in a link. Try shorter debt nicknames.' : fail;
      if (res.ok) swap(await res.text());
    } catch (e) { if (e.name !== 'AbortError' && status) status.textContent = fail; } finally {
      if (ctrl === mine) $('results').classList.remove('is-loading');
    }
  };

  if (area) {
    enhance();
    area.addEventListener('input', (e) => {
      const t = e.target;
      if (t.dataset.sync) { // slider moved: copy into its text box
        if ($(t.dataset.sync)) $(t.dataset.sync).value = t.value;
        showValue(t, t.value);
      } else if (t.id && $(t.id + '-range')) { // typed: move the slider
        const r = $(t.id + '-range');
        showValue(r, (r.value = t.value.replace(/[$,%\s]/g, '')));
      }
      clearTimeout(timer);
      timer = setTimeout(refresh, 300);
    });
  }

  const copy = document.querySelector('[data-copy]'), copied = document.querySelector('.copy-status');
  if (copy && navigator.clipboard) {
    copy.hidden = false;
    copy.addEventListener('click', () => navigator.clipboard.writeText(location.href).then(
      () => { copied.textContent = 'Link copied'; },
      () => { copied.textContent = 'Copy failed; copy the address bar instead'; }));
  }
})();
