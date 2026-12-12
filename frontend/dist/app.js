'use strict';
// MemberCatch frontend: vanilla JS, hash router. Go methods are exposed by Wails as window.go.main.App.*
const api = new Proxy({}, { get: (_, name) => (...args) => window.go.main.App[name](...args) });

const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const fmtNum = n => Number(n || 0).toLocaleString('fa-IR');
const fmtMono = n => Number(n || 0).toLocaleString('en-US'); // Latin digits for monospace counters
// ---- dates: everything is shown in the Jalali calendar, Tehran time
const TZ = 'Asia/Tehran';
const fmtDate = d => d ? new Date(d).toLocaleString('fa-IR', { timeZone: TZ, calendar: 'persian', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }) : '—';
const partsFmt = new Intl.DateTimeFormat('en-US-u-ca-persian-nu-latn', { timeZone: TZ, year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' });
function jParts(d) { // {year, month, day, hour, minute, second} as Latin-digit strings, Jalali, Tehran time
  const o = {};
  for (const p of partsFmt.formatToParts(d)) o[p.type] = p.value;
  o.year = String(parseInt(o.year, 10)); // drop any era suffix
  return o;
}
const toLatin = s => String(s).replace(/[۰-۹]/g, c => '۰۱۲۳۴۵۶۷۸۹'.indexOf(c)).replace(/[٠-٩]/g, c => '٠١٢٣٤٥٦٧٨٩'.indexOf(c));
function jalaliToGregorian(jy, jm, jd) {
  jy += 1595;
  let days = -355668 + 365 * jy + Math.floor(jy / 33) * 8 + Math.floor(((jy % 33) + 3) / 4) + jd + (jm < 7 ? (jm - 1) * 31 : (jm - 7) * 30 + 186);
  let gy = 400 * Math.floor(days / 146097); days %= 146097;
  if (days > 36524) { gy += 100 * Math.floor(--days / 36524); days %= 36524; if (days >= 365) days++; }
  gy += 4 * Math.floor(days / 1461); days %= 1461;
  if (days > 365) { gy += Math.floor((days - 1) / 365); days = (days - 1) % 365; }
  let gd = days + 1;
  const ml = [31, (gy % 4 === 0 && gy % 100 !== 0) || gy % 400 === 0 ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  let gm = 0;
  while (gm < 12 && gd > ml[gm]) gd -= ml[gm++];
  return [gy, gm + 1, gd];
}
// "1405/09/25" + "20:00" (Tehran) -> RFC3339 string; throws on invalid input
function tehranISO(jdate, time) {
  const m = toLatin(jdate).trim().match(/^(\d{4})[\/\-](\d{1,2})[\/\-](\d{1,2})$/);
  if (!m) throw new Error('تاریخ را به شکل ۱۴۰۵/۰۹/۲۵ وارد کنید');
  const [jy, jm, jd] = m.slice(1).map(Number);
  if (jm < 1 || jm > 12 || jd < 1 || jd > (jm <= 6 ? 31 : jm < 12 ? 30 : 30)) throw new Error('تاریخ شمسی نامعتبر است');
  const t = toLatin(time || '00:00').match(/^(\d{1,2}):(\d{2})$/);
  if (!t || +t[1] > 23 || +t[2] > 59) throw new Error('ساعت را به شکل ۲۰:۰۰ وارد کنید');
  const [gy, gm, gd] = jalaliToGregorian(jy, jm, jd);
  return `${gy}-${pad(gm)}-${pad(gd)}T${pad(+t[1])}:${t[2]}:00+03:30`;
}
const $ = (sel, root = document) => root.querySelector(sel);
const view = $('#view');
const PLATFORM = { eitaa: 'ایتا', bale: 'بله' };
const STATUS = { scheduled: ['زمان‌بندی‌شده', 'info'], sending: ['در حال ارسال', 'warn'], sent: ['منتشر شد', 'ok'], failed: ['ناموفق', 'err'] };
const platChip = p => `<span class="chip ${esc(p)}">${esc(PLATFORM[p] || p)}</span>`;
const statusChip = s => { const [t, c] = STATUS[s] || [s, '']; return `<span class="chip ${c}">${esc(t)}</span>`; };

let toastTimer;
function toast(msg, isErr) {
  const el = $('#toast');
  el.textContent = msg;
  el.className = 'toast show' + (isErr ? ' err' : '');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => el.className = 'toast', 3500);
}
async function run(btn, fn) {
  if (btn) btn.disabled = true;
  try { return await fn(); }
  catch (e) { toast(String(e?.message || e), true); }
  finally { if (btn) btn.disabled = false; }
}
const head = (tag, title, sub, actions = '') => `<div class="head"><div><span class="tag">${tag}</span><h1>${title}</h1><p>${sub}</p></div><div class="actions">${actions}</div></div>`;
const CRUMB = { '/': 'dashboard', '/queue': 'publish-queue', '/accounts': 'accounts', '/settings': 'settings', '/sources': 'sources', '/campaigns': 'campaigns', '/admins': 'ad-network' };
const pad = n => String(n).padStart(2, '0');
function tickClock() { const p = jParts(new Date()); $('#clock').textContent = `${p.year}/${p.month}/${p.day}  ${p.hour}:${p.minute}:${p.second}  IRST`; }

// ---- theme
function applyTheme(t) { document.documentElement.dataset.theme = t === 'light' ? 'light' : 'dark'; }
async function toggleTheme() { const t = document.documentElement.dataset.theme === 'light' ? 'dark' : 'light'; applyTheme(t); await api.SetTheme(t); if (current() === '/') route(); }

// ---------------- router
const routes = {
  '/': renderDashboard,
  '/queue': renderQueue,
  '/accounts': renderAccounts,
  '/settings': renderSettings,
  '/sources': () => renderSoon('منابع و بازنشر خودکار', 'مرحله ۲'),
  '/campaigns': () => renderSoon('کمپین‌های رپورتاژ', 'مرحله ۳'),
  '/admins': () => renderSoon('شبکه ادمین‌ها و تعرفه‌ها', 'مرحله ۴'),
};
function current() { return location.hash.replace(/^#/, '') || '/'; }
async function route() {
  const r = current();
  view.oninput = view.onchange = null;
  $('#crumb').textContent = CRUMB[r] || 'dashboard';
  document.querySelectorAll('.side a').forEach(a => a.classList.toggle('active', a.dataset.route === r));
  await run(null, () => (routes[r] || renderDashboard)());
}
window.addEventListener('hashchange', route);
window.addEventListener('DOMContentLoaded', async () => {
  try { applyTheme((await api.GetSettings()).theme); } catch (e) { applyTheme('dark'); }
  $('#theme').onclick = () => run($('#theme'), toggleTheme);
  route();
  tickClock(); setInterval(tickClock, 1000);
  window.runtime?.EventsOn('posts:changed', () => { if (['/', '/queue'].includes(current())) route(); });
  window.runtime?.EventsOn('stats:changed', () => { if (current() === '/') loadChart(); });
  window.addEventListener('resize', () => { if (current() === '/' && lastChart) drawChart(lastChart); });
});

function renderSoon(title, stage) {
  view.innerHTML = head('module locked', title, `این بخش در ${stage} ساخته می‌شود`) + `<div class="card empty mono">MODULE NOT INSTALLED · COMING IN ${stage === 'مرحله ۲' ? 'STAGE 2' : stage === 'مرحله ۳' ? 'STAGE 3' : 'STAGE 4'}</div>`;
}

// ---------------- dashboard
async function renderDashboard() {
  const [st, posts, channels] = await Promise.all([api.GetStats(), api.ListPosts(''), api.ListChannels()]);
  const total = st.sentToday + st.failed;
  const rate = total ? Math.round(st.sentToday / total * 100) : 100;
  const LV = { sent: ['SENT', 'ok'], failed: ['FAIL', 'err'], scheduled: ['QUEUED', 'info'], sending: ['SEND…', 'warn'] };
  const log = posts.slice(0, 25).map(p => {
    const d = jParts(new Date(p.sentAt || p.scheduledAt));
    const [lv, c] = LV[p.status] || [p.status, ''];
    return `<div class="ln"><span class="ts">${d.month}/${d.day} ${d.hour}:${d.minute}:${d.second}</span><span class="lv ${c}">[${lv}]</span><span class="msg">${esc(p.channelTitle)} · ${esc(PLATFORM[p.platform])} — ${esc((p.error || p.text).slice(0, 90))}</span></div>`;
  }).join('');
  view.innerHTML = head('overview', 'داشبورد', 'وضعیت لحظه‌ای انتشار در کانال‌ها', `<a class="btn primary" href="#/queue">+ پست جدید</a>`) +
    `<div class="grid">
      <div class="card kpi accent"><div class="k-label">منتشرشده امروز<i>SENT/24H</i></div><b>${fmtMono(st.sentToday)}</b><div class="meter"><span style="width:${rate}%"></span></div><span class="hint">نرخ موفقیت امروز ${fmtNum(rate)}٪</span></div>
      <div class="card kpi"><div class="k-label">در صف<i>QUEUED</i></div><b>${fmtMono(st.scheduled)}</b><span class="hint">پست زمان‌بندی‌شده</span></div>
      <div class="card kpi ${st.failed ? 'bad' : ''}"><div class="k-label">ناموفق<i>FAILED</i></div><b>${fmtMono(st.failed)}</b><span class="hint">${st.failed ? '<a href="#/queue">بررسی در صف انتشار</a>' : 'بدون خطا'}</span></div>
      <div class="card kpi"><div class="k-label">کانال‌های مقصد<i>TARGETS</i></div><b>${fmtMono(st.channels)}</b><span class="hint">ایتا ${fmtNum(channels.filter(c => c.platform === 'eitaa').length)} · بله ${fmtNum(channels.filter(c => c.platform === 'bale').length)}</span></div>
    </div>
    <section class="card full">
      <div class="card-head"><h2>آمار اعضای کانال‌ها</h2>
        <div class="filters">
          <select id="cf-ch" class="input" aria-label="کانال"><option value="0">همه کانال‌ها</option>${channels.map(c => `<option value="${c.id}">${esc(c.title)} · ${esc(PLATFORM[c.platform])}</option>`).join('')}</select>
          <select id="cf-g" class="input" aria-label="نوع نمایش"><option value="day">روزانه</option><option value="month">ماهانه</option></select>
          <select id="cf-span" class="input" aria-label="بازه"></select>
          <button class="btn sm" id="cf-refresh">به‌روزرسانی آمار</button>
        </div>
      </div>
      <div class="chart-wrap" id="chart"><div class="empty">در حال بارگذاری…</div></div>
      <div class="legend" id="legend"></div>
      <span class="hint">بله: از API ربات (getChatMemberCount) · ایتا: از صفحه عمومی eitaa.com (برای کانال‌های عمومی) · ثبت خودکار هر چند ساعت یک‌بار طبق تنظیمات</span>
    </section>
    <div class="row">
      <section class="card" style="flex:2 1 520px"><div class="card-head"><h2>لاگ رویدادهای انتشار</h2><span class="chip info mono">LIVE</span></div>
        <div class="term">${log || '<div class="ln"><span class="ts">--:--:--</span><span class="lv info">[IDLE]</span><span class="msg">رویدادی ثبت نشده</span></div>'}<div class="ln"><span class="ts">&gt;</span><span class="cursor"></span></div></div>
      </section>
      <section class="card" style="flex:1 1 300px"><div class="card-head"><h2>وضعیت کانال‌ها</h2><a class="btn sm" href="#/accounts">مدیریت</a></div>
        ${channels.length ? `<div style="display:flex;flex-direction:column;gap:10px">${channels.map(c => `<div style="display:flex;align-items:center;gap:10px"><span class="dot ok"></span><span style="flex:1">${esc(c.title)}</span>${platChip(c.platform)}</div>`).join('')}</div>`
          : `<div class="empty">هنوز کانالی تعریف نشده.<br><a href="#/accounts">اتصال حساب و تعریف کانال</a></div>`}
      </section>
    </div>`;
  setupChartFilters();
}

// ---------------- member chart
const SPANS = { day: [[7, '۷ روز'], [30, '۳۰ روز'], [90, '۹۰ روز']], month: [[6, '۶ ماه'], [12, '۱۲ ماه']] };
const COLORS = ['#22D3EE', '#F59E0B', '#A78BFA', '#34D399', '#F472B6', '#60A5FA', '#FB7185', '#FACC15'];
let chartState = { ch: '0', g: 'day', span: 30 };
let lastChart = null;
function setupChartFilters() {
  const fill = () => { $('#cf-span').innerHTML = SPANS[chartState.g].map(([v, t]) => `<option value="${v}">${t}</option>`).join(''); $('#cf-span').value = chartState.span; };
  $('#cf-ch').value = chartState.ch; $('#cf-g').value = chartState.g;
  if (!SPANS[chartState.g].some(([v]) => v === chartState.span)) chartState.span = SPANS[chartState.g][1]?.[0] || SPANS[chartState.g][0][0];
  fill();
  $('#cf-ch').onchange = e => { chartState.ch = e.target.value; loadChart(); };
  $('#cf-g').onchange = e => { chartState.g = e.target.value; chartState.span = chartState.g === 'day' ? 30 : 12; fill(); loadChart(); };
  $('#cf-span').onchange = e => { chartState.span = +e.target.value; loadChart(); };
  $('#cf-refresh').onclick = e => run(e.target, async () => {
    const res = await api.CollectStats();
    const bad = res.filter(r => r.error);
    if (!res.length) toast('کانالی برای ثبت آمار وجود ندارد', true);
    else if (bad.length) toast(`آمار ${fmtNum(res.length - bad.length)} کانال ثبت شد · خطا در «${bad[0].title}»: ${bad[0].error}`, true);
    else toast(`آمار ${fmtNum(res.length)} کانال ثبت شد`);
    loadChart();
  });
  loadChart();
}
async function loadChart() {
  const el = $('#chart');
  if (!el) return;
  try {
    lastChart = await api.GetMemberChart(+chartState.ch, chartState.g, chartState.span);
    drawChart(lastChart);
  } catch (e) { el.innerHTML = `<div class="empty">${esc(e?.message || e)}</div>`; }
}
function drawChart(data) {
  const el = $('#chart'), lg = $('#legend');
  if (!el) return;
  const series = (data.series || []).map((s, i) => ({ ...s, color: COLORS[i % COLORS.length] }));
  const all = series.flatMap(s => s.values.filter(v => v !== null));
  if (!series.length || !all.length) {
    el.innerHTML = `<div class="empty">هنوز آماری ثبت نشده. «به‌روزرسانی آمار» را بزنید؛ از این به بعد هر چند ساعت خودکار ثبت می‌شود.</div>`;
    lg.innerHTML = ''; return;
  }
  const W = Math.max(el.clientWidth, 320), H = 300, L = 64, R = 16, T = 14, B = 30;
  let min = Math.min(...all), max = Math.max(...all);
  if (min === max) { min = Math.max(0, min - 10); max += 10; }
  const padY = (max - min) * 0.1; min = Math.max(0, Math.floor(min - padY)); max = Math.ceil(max + padY);
  const n = data.labels.length;
  const x = i => L + (n === 1 ? (W - L - R) / 2 : i * (W - L - R) / (n - 1));
  const y = v => T + (H - T - B) * (1 - (v - min) / (max - min));
  const fmtAxis = v => v >= 1e6 ? (v / 1e6).toFixed(1) + 'M' : v >= 1e4 ? (v / 1e3).toFixed(1) + 'K' : Math.round(v).toLocaleString('en-US');
  let svg = '';
  for (let k = 0; k <= 4; k++) {
    const v = min + (max - min) * k / 4, yy = y(v);
    svg += `<line class="gl" x1="${L}" x2="${W - R}" y1="${yy}" y2="${yy}"/><text class="ax" x="${L - 8}" y="${yy + 4}" text-anchor="end">${fmtAxis(v)}</text>`;
  }
  const every = Math.max(1, Math.ceil(n / Math.floor((W - L - R) / 80)));
  data.labels.forEach((lbl, i) => { if (i % every === 0 || i === n - 1) svg += `<text class="ax" x="${x(i)}" y="${H - 8}" text-anchor="middle">${esc(chartState.g === 'day' ? lbl.slice(5) : lbl)}</text>`; });
  for (const s of series) {
    let d = '', pen = false;
    s.values.forEach((v, i) => { if (v === null) { pen = false; return; } d += `${pen ? 'L' : 'M'}${x(i).toFixed(1)},${y(v).toFixed(1)}`; pen = true; });
    svg += `<path class="ln" d="${d}" stroke="${s.color}"/>`;
    s.values.forEach((v, i) => { if (v !== null) svg += `<circle class="pt" cx="${x(i)}" cy="${y(v)}" r="3.5" fill="${s.color}" data-i="${i}"/>`; });
  }
  svg += `<rect id="hover" x="${L}" y="${T}" width="${W - L - R}" height="${H - T - B}" fill="transparent"/>`;
  el.innerHTML = `<svg viewBox="0 0 ${W} ${H}" role="img" aria-label="نمودار تعداد اعضای کانال‌ها">${svg}</svg><div class="chart-tip" id="tip"></div>`;
  lg.innerHTML = series.map(s => {
    const vals = s.values.filter(v => v !== null);
    const last = vals.at(-1), diff = vals.length > 1 ? last - vals[0] : 0;
    return `<span><i style="background:${s.color}"></i>${esc(s.title)} · ${esc(PLATFORM[s.platform])} <b>${last != null ? fmtMono(last) : '—'}</b>${vals.length > 1 ? `<b dir="ltr" style="color:${diff >= 0 ? 'var(--ok)' : 'var(--err)'}">${diff >= 0 ? '+' : ''}${fmtMono(diff)}</b>` : ''}</span>`;
  }).join('');
  const tip = $('#tip');
  $('#hover').onmousemove = ev => {
    const r = ev.currentTarget.ownerSVGElement.getBoundingClientRect();
    const px = (ev.clientX - r.left) * W / r.width;
    const i = Math.max(0, Math.min(n - 1, Math.round((px - L) / ((W - L - R) / Math.max(1, n - 1)))));
    const rows = series.map(s => s.values[i] !== null ? `<div><span style="color:${s.color}">●</span> ${esc(s.title)}: <b class="mono">${fmtMono(s.values[i])}</b></div>` : '').join('');
    tip.innerHTML = `<div class="mono" style="color:var(--muted)">${esc(data.labels[i])}</div>${rows || '<div class="hint">بدون داده</div>'}`;
    tip.style.display = 'block';
    const left = x(i) * r.width / W;
    tip.style.left = Math.min(left + 12, r.width - tip.offsetWidth) + 'px';
    tip.style.top = '10px';
  };
  $('#hover').onmouseleave = () => tip.style.display = 'none';
}

function postsTable(posts, withActions) {
  if (!posts.length) return `<div class="empty">پستی نیست</div>`;
  return `<div class="scroll"><table class="t"><thead><tr>
    <th style="width:18%">کانال</th><th style="width:36%">متن</th><th style="width:14%">زمان</th><th style="width:12%">وضعیت</th>${withActions ? '<th style="width:20%"></th>' : ''}
  </tr></thead><tbody>${posts.map(p => `<tr>
    <td>${esc(p.channelTitle)} ${platChip(p.platform)}</td>
    <td><div class="clip">${esc(p.text.slice(0, 180))}${p.text.length > 180 ? '…' : ''}</div>${p.filePath ? `<div class="hint mono">FILE · ${esc(p.filePath.split('/').pop())}</div>` : ''}${p.error ? `<div class="err-text">${esc(p.error)}</div>` : ''}</td>
    <td class="ltr">${fmtDate(p.sentAt || p.scheduledAt)}</td>
    <td>${statusChip(p.status)}</td>
    ${withActions ? `<td><div class="actions">
      ${p.status === 'failed' ? `<button class="btn sm" data-retry="${p.id}">ارسال دوباره</button>` : ''}
      ${['scheduled', 'failed'].includes(p.status) ? `<button class="btn sm danger" data-del="${p.id}">حذف</button>` : ''}
    </div></td>` : ''}
  </tr>`).join('')}</tbody></table></div>`;
}

// ---------------- queue (compose + lists)
let queueTab = 'scheduled';
async function renderQueue() {
  const [channels, posts] = await Promise.all([api.ListChannels(), api.ListPosts(queueTab)]);
  const jp = jParts(new Date());
  const tabs = [['scheduled', 'زمان‌بندی‌شده'], ['sent', 'منتشرشده'], ['failed', 'ناموفق']];
  view.innerHTML = head('publish queue', 'صف انتشار', 'نوشتن پست و انتشار هم‌زمان در چند کانال ایتا و بله') +
    `<div class="row">
      <section class="card" style="flex:1 1 420px">
        <h2>پست جدید</h2>
        ${channels.length ? '' : `<p class="hint" style="margin:0">هنوز کانال مقصدی تعریف نشده. <a href="#/accounts">تعریف کانال</a></p>`}
        <div class="field"><span class="label">انتشار در</span>
          <div class="actions">${channels.map(c => `<label class="check choice"><input type="checkbox" name="ch" value="${c.id}"> ${esc(c.title)} ${platChip(c.platform)}</label>`).join('')}</div>
        </div>
        <div class="field"><label for="ptext">متن پست</label><textarea id="ptext" class="input" placeholder="متن پست…"></textarea></div>
        <div class="field"><span class="label">فایل (اختیاری)</span>
          <div class="actions"><button class="btn sm" id="pick">انتخاب فایل</button><span id="fname" class="hint">فایلی انتخاب نشده</span><button class="btn sm" id="unpick" hidden>حذف فایل</button></div>
        </div>
        <label class="check"><input type="checkbox" id="psig" checked> افزودن امضای هر کانال به انتهای پست</label>
        <div class="field"><span class="label">زمان انتشار به وقت تهران (تاریخ خالی = همین حالا)</span>
          <div class="actions"><input id="pdate" class="input ltr" style="max-width:150px" placeholder="${jp.year}/${jp.month}/${jp.day}" aria-label="تاریخ شمسی"><input id="ptime" class="input ltr" style="max-width:100px" placeholder="20:00" aria-label="ساعت"><button class="btn sm" id="ptoday" type="button">امروز</button></div></div>
        <div class="actions"><button class="btn primary" id="psend">انتشار / زمان‌بندی</button></div>
      </section>
      <section class="card" style="flex:1 1 280px">
        <h2>پیش‌نمایش</h2>
        <div id="pprev" class="preview"></div>
        <span class="hint">امضای اولین کانال انتخاب‌شده نمایش داده می‌شود.</span>
      </section>
    </div>
    <section class="card">
      <div class="tabs" role="tablist">${tabs.map(([k, t]) => `<button role="tab" aria-selected="${k === queueTab}" data-tab="${k}">${t}</button>`).join('')}</div>
      ${postsTable(posts, true)}
    </section>`;

  let filePath = '';
  const preview = () => {
    const ids = [...view.querySelectorAll('input[name=ch]:checked')].map(i => +i.value);
    const first = channels.find(c => c.id === ids[0]);
    let t = $('#ptext').value.trimEnd();
    if ($('#psig').checked && first?.signature) t = t ? t + '\n\n' + first.signature : first.signature;
    $('#pprev').textContent = t || '—';
  };
  view.oninput = view.onchange = preview;
  preview();

  $('#pick').onclick = e => run(e.target, async () => {
    const p = await api.PickFile();
    if (p) { filePath = p; $('#fname').textContent = p.split('/').pop(); $('#unpick').hidden = false; }
  });
  $('#ptoday').onclick = () => { $('#pdate').value = `${jp.year}/${jp.month}/${jp.day}`; $('#ptime').focus(); };
  $('#unpick').onclick = () => { filePath = ''; $('#fname').textContent = 'فایلی انتخاب نشده'; $('#unpick').hidden = true; };
  $('#psend').onclick = e => run(e.target, async () => {
    const ids = [...view.querySelectorAll('input[name=ch]:checked')].map(i => +i.value);
    const when = $('#pdate').value.trim() ? tehranISO($('#pdate').value, $('#ptime').value) : '';
    const n = await api.CreatePosts({ channelIds: ids, text: $('#ptext').value, filePath, addSignature: $('#psig').checked, scheduledAt: when });
    toast(when ? `${fmtNum(n)} پست زمان‌بندی شد` : `${fmtNum(n)} پست در صف ارسال قرار گرفت`);
    queueTab = when ? 'scheduled' : 'sent';
    renderQueue();
  });
  view.querySelectorAll('[data-tab]').forEach(b => b.onclick = () => { queueTab = b.dataset.tab; renderQueue(); });
  view.querySelectorAll('[data-retry]').forEach(b => b.onclick = () => run(b, async () => { await api.RetryPost(+b.dataset.retry); toast('دوباره در صف ارسال قرار گرفت'); renderQueue(); }));
  view.querySelectorAll('[data-del]').forEach(b => b.onclick = () => run(b, async () => { if (!confirm('این پست حذف شود؟')) return; await api.DeletePost(+b.dataset.del); renderQueue(); }));
}

// ---------------- accounts & channels
async function renderAccounts() {
  const [accounts, channels] = await Promise.all([api.ListAccounts(), api.ListChannels()]);
  const accName = a => `${esc(a.name)} ${platChip(a.platform)}`;
  view.innerHTML = head('accounts & targets', 'حساب‌ها و کانال‌ها', 'اتصال به ایتا (از طریق ایتایار) و بله (ربات)، و تعریف کانال‌های مقصد') +
    `<section class="card"><h2>حساب‌های متصل</h2>
      ${accounts.length ? `<div class="scroll"><table class="t"><thead><tr><th style="width:34%">حساب</th><th style="width:30%">روش اتصال</th><th style="width:36%"></th></tr></thead><tbody>
        ${accounts.map(a => `<tr><td>${accName(a)}</td><td>${a.method === 'eitaayar' ? 'API ایتایار' : 'Bot API بله'}</td>
          <td><div class="actions"><button class="btn sm" data-test="${a.id}">تست اتصال</button><button class="btn sm danger" data-delacc="${a.id}">حذف</button></div></td></tr>`).join('')}
      </tbody></table></div>` : `<div class="empty">هنوز حسابی متصل نشده</div>`}
    </section>
    <div class="row">
      <section class="card"><h2>افزودن حساب</h2>
        <div class="field"><span class="label">پلتفرم</span><div class="actions">
          <label class="check choice"><input type="radio" name="plat" value="eitaa" checked> ایتا (ایتایار)</label>
          <label class="check choice"><input type="radio" name="plat" value="bale"> بله (ربات)</label></div></div>
        <div class="field"><label for="aname">نام دلخواه</label><input id="aname" class="input" placeholder="مثلاً: ایتایار کانال اصلی"></div>
        <div class="field"><label for="atoken">توکن</label><input id="atoken" class="input ltr" type="password" autocomplete="off"></div>
        <span class="hint" id="ahint"></span>
        <div class="actions"><button class="btn primary" id="aadd">تست و ذخیره</button></div>
      </section>
      <section class="card"><h2 id="chtitle">افزودن کانال مقصد</h2>
        <input type="hidden" id="cid" value="0">
        <div class="field"><label for="cacc">حساب</label><select id="cacc" class="input">${accounts.map(a => `<option value="${a.id}">${esc(a.name)} · ${PLATFORM[a.platform]}</option>`).join('')}</select></div>
        <div class="field"><label for="ctitle">نام کانال</label><input id="ctitle" class="input" placeholder="[نام کانال]"></div>
        <div class="field"><label for="cchat">شناسه کانال (chat_id)</label><input id="cchat" class="input ltr" placeholder="@channel یا شناسه عددی"></div>
        <div class="field"><label for="cpub">نام کاربری عمومی کانال (برای آمار اعضای ایتا)</label><input id="cpub" class="input ltr" placeholder="@channel"><span class="hint">آمار ایتا از صفحه عمومی eitaa.com/نام‌کاربری خوانده می‌شود. اگر شناسه بالا با @ شروع شود، لازم نیست.</span></div>
        <div class="field"><label for="csig">امضای کانال</label><textarea id="csig" class="input" style="min-height:70px" placeholder="مثلاً: 🆔 @our_channel"></textarea></div>
        <div class="actions"><button class="btn primary" id="csave">ذخیره کانال</button><button class="btn" id="creset" hidden>انصراف از ویرایش</button></div>
      </section>
    </div>
    <section class="card"><h2>کانال‌های مقصد</h2>
      ${channels.length ? `<div class="scroll"><table class="t"><thead><tr><th style="width:20%">کانال</th><th style="width:18%">حساب</th><th style="width:16%">شناسه</th><th style="width:10%">اعضا</th><th style="width:20%">امضا</th><th style="width:16%"></th></tr></thead><tbody>
        ${channels.map(c => `<tr><td>${esc(c.title)}</td><td>${esc(c.accountName)} ${platChip(c.platform)}</td><td><span class="ltr">${esc(c.chatId)}</span>${c.publicUsername ? `<div class="ltr">eitaa.com/${esc(c.publicUsername)}</div>` : ''}</td><td class="mono">${c.lastCount != null ? fmtMono(c.lastCount) : '—'}</td><td><div class="clip hint">${esc(c.signature) || '—'}</div></td>
          <td><div class="actions"><button class="btn sm" data-edit="${c.id}">ویرایش</button><button class="btn sm danger" data-delch="${c.id}">حذف</button></div></td></tr>`).join('')}
      </tbody></table></div>` : `<div class="empty">هنوز کانالی تعریف نشده</div>`}
    </section>`;

  const hint = () => {
    const p = view.querySelector('input[name=plat]:checked').value;
    $('#ahint').textContent = p === 'eitaa'
      ? 'توکن را از پنل eitaayar.ir بگیرید و ایتایار را ادمین کانال کنید. توکن در Keychain مک ذخیره می‌شود.'
      : 'توکن را از @botfather در بله بگیرید و ربات را ادمین کانال کنید. توکن در Keychain مک ذخیره می‌شود.';
  };
  view.querySelectorAll('input[name=plat]').forEach(r => r.onchange = hint); hint();

  $('#aadd').onclick = e => run(e.target, async () => {
    const plat = view.querySelector('input[name=plat]:checked').value;
    await api.AddAccount(plat, $('#aname').value, $('#atoken').value);
    toast('حساب تأیید و ذخیره شد'); renderAccounts();
  });
  view.querySelectorAll('[data-test]').forEach(b => b.onclick = () => run(b, async () => toast('اتصال برقرار است: ' + await api.TestAccount(+b.dataset.test))));
  view.querySelectorAll('[data-delacc]').forEach(b => b.onclick = () => run(b, async () => {
    if (!confirm('حساب و همه کانال‌ها و پست‌هایش حذف شود؟')) return;
    await api.DeleteAccount(+b.dataset.delacc); renderAccounts();
  }));
  const resetForm = () => { $('#cid').value = 0; $('#ctitle').value = $('#cchat').value = $('#csig').value = $('#cpub').value = ''; $('#cacc').disabled = false; $('#chtitle').textContent = 'افزودن کانال مقصد'; $('#creset').hidden = true; };
  $('#creset').onclick = resetForm;
  view.querySelectorAll('[data-edit]').forEach(b => b.onclick = () => {
    const c = channels.find(x => x.id === +b.dataset.edit);
    $('#cid').value = c.id; $('#cacc').value = c.accountId; $('#cacc').disabled = true;
    $('#ctitle').value = c.title; $('#cchat').value = c.chatId; $('#csig').value = c.signature; $('#cpub').value = c.publicUsername ? '@' + c.publicUsername : '';
    $('#chtitle').textContent = 'ویرایش کانال'; $('#creset').hidden = false; $('#ctitle').focus();
  });
  $('#csave').onclick = e => run(e.target, async () => {
    await api.SaveChannel({ id: +$('#cid').value, accountId: +$('#cacc').value, title: $('#ctitle').value, chatId: $('#cchat').value, signature: $('#csig').value, publicUsername: $('#cpub').value });
    toast('کانال ذخیره شد'); renderAccounts();
  });
  view.querySelectorAll('[data-delch]').forEach(b => b.onclick = () => run(b, async () => {
    if (!confirm('کانال و پست‌های آن حذف شود؟')) return;
    await api.DeleteChannel(+b.dataset.delch); renderAccounts();
  }));
}

// ---------------- settings
async function renderSettings() {
  const st = await api.GetSettings();
  view.innerHTML = head('configuration', 'تنظیمات', 'ظاهر برنامه، هوش مصنوعی بازنویسی متن و آمار') +
    `<div class="kv">
      <section class="card"><h2>ظاهر</h2>
        <div class="field"><span class="label">تم</span><div class="actions">
          <label class="check choice"><input type="radio" name="theme" value="dark" ${st.theme !== 'light' ? 'checked' : ''}> تاریک</label>
          <label class="check choice"><input type="radio" name="theme" value="light" ${st.theme === 'light' ? 'checked' : ''}> روشن</label></div></div>
        <span class="hint">همه تاریخ‌ها به تقویم شمسی و وقت تهران نمایش داده می‌شوند.</span>
      </section>
      <section class="card"><h2>آمار اعضا</h2>
        <div class="field"><label for="sint">فاصله ثبت خودکار آمار (ساعت)</label><input id="sint" type="number" min="1" max="168" class="input" style="max-width:140px" value="${st.statsIntervalHours}"></div>
        <span class="hint">تغییر فاصله از دوره بعدی اعمال می‌شود. برای ثبت فوری، در داشبورد «به‌روزرسانی آمار» را بزنید.</span>
      </section>
    </div>
    <section class="card"><div class="card-head"><h2>هوش مصنوعی (بازنویسی متن پست‌های منبع)</h2><span class="chip ${st.aiKeySet ? 'ok' : 'warn'}">${st.aiKeySet ? 'کلید ثبت شده' : 'کلید ثبت نشده'}</span></div>
      <div class="kv">
        <div class="field"><label for="abase">آدرس API (سازگار با OpenAI)</label><input id="abase" class="input ltr" value="${esc(st.aiBaseUrl)}"><span class="hint">پیش‌فرض: AvalAI · کلید را از پنل avalai.ir بسازید</span></div>
        <div class="field"><label for="amodel">مدل</label><input id="amodel" class="input ltr" value="${esc(st.aiModel)}"><span class="hint">مثلاً gpt-4o-mini (ارزان و مناسب بازنویسی)</span></div>
        <div class="field"><label for="akey">کلید API</label><input id="akey" type="password" class="input ltr" autocomplete="off" placeholder="${st.aiKeySet ? '•••••••• (برای تغییر، کلید جدید وارد کنید)' : 'sk-...'}"><span class="hint">در Keychain مک ذخیره می‌شود.</span></div>
      </div>
      <div class="field"><label for="aprompt">دستورالعمل بازنویسی (پرامپت)</label><textarea id="aprompt" class="input" style="min-height:150px">${esc(st.aiPrompt)}</textarea></div>
      <div class="actions"><button class="btn primary" id="ssave">ذخیره تنظیمات</button>${st.aiKeySet ? '<button class="btn danger" id="akeydel">حذف کلید</button>' : ''}</div>
    </section>
    <section class="card"><h2>تست بازنویسی</h2>
      <div class="row">
        <div class="field"><label for="tin">متن نمونه</label><textarea id="tin" class="input" placeholder="یک پست نمونه از کانال منبع را اینجا بگذارید…"></textarea></div>
        <div class="field"><span class="label">خروجی</span><div id="tout" class="preview">—</div></div>
      </div>
      <div class="actions"><button class="btn" id="trun">اجرای تست (با تنظیمات ذخیره‌شده)</button></div>
    </section>`;
  view.querySelectorAll('input[name=theme]').forEach(r => r.onchange = () => run(null, async () => { applyTheme(r.value); await api.SetTheme(r.value); }));
  $('#ssave').onclick = e => run(e.target, async () => {
    await api.SaveSettings({ theme: document.documentElement.dataset.theme, aiBaseUrl: $('#abase').value, aiModel: $('#amodel').value, aiPrompt: $('#aprompt').value, aiKey: $('#akey').value, statsIntervalHours: +$('#sint').value });
    toast('تنظیمات ذخیره شد'); renderSettings();
  });
  if ($('#akeydel')) $('#akeydel').onclick = e => run(e.target, async () => { if (!confirm('کلید API حذف شود؟')) return; await api.DeleteAIKey(); renderSettings(); });
  $('#trun').onclick = e => run(e.target, async () => {
    $('#tout').textContent = 'در حال بازنویسی…';
    try { $('#tout').textContent = await api.RewriteText($('#tin').value); }
    catch (err) { $('#tout').textContent = '—'; throw err; }
  });
}
