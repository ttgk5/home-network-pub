const wans = document.querySelector('#wans');
const services = document.querySelector('#services');
const provider = document.querySelector('#provider');
const safety = document.querySelector('#safety');
const action = document.querySelector('#action');

const esc = (v) => String(v ?? '').replace(/[&<>'"]/g, (c) => ({'&':'&amp;','<':'&lt;','>':'&gt;',"'":'&#39;','"':'&quot;'}[c]));

function statusClass(status) {
  return `status ${String(status).toLowerCase()}`;
}

async function load() {
  const res = await fetch('/api/state');
  const state = await res.json();
  provider.textContent = `${state.provider} / ${state.mode}`;
  safety.textContent = state.safetyMessage;

  wans.innerHTML = state.wans.map((wan) => `
    <article class="card ${wan.active ? 'active' : ''}">
      <div class="row"><strong>${esc(wan.name)}</strong><span class="${statusClass(wan.status)}">${esc(wan.status)}</span></div>
      <p>${esc(wan.role)}</p>
      <p class="muted">${esc(wan.detail)}</p>
      <button data-target="${esc(wan.id)}" ${wan.active ? 'disabled' : ''}>${wan.active ? 'Active' : 'Select in demo'}</button>
    </article>
  `).join('');

  services.innerHTML = state.services.map((svc) => `
    <article class="card">
      <div class="row"><strong>${esc(svc.name)}</strong><span class="${statusClass(svc.status)}">${esc(svc.status)}</span></div>
      <p>${esc(svc.role)}</p>
      <p class="muted">${esc(svc.detail)}</p>
    </article>
  `).join('');

  action.textContent = state.lastAction ? JSON.stringify(state.lastAction, null, 2) : 'No action yet.';

  document.querySelectorAll('button[data-target]').forEach((button) => {
    button.addEventListener('click', async () => {
      button.disabled = true;
      const response = await fetch(`/api/select/${encodeURIComponent(button.dataset.target)}`, {method: 'POST'});
      const body = await response.json();
      action.textContent = JSON.stringify(body, null, 2);
      await load();
    });
  });
}

load().catch((err) => {
  safety.textContent = `Failed to load demo: ${err}`;
});
