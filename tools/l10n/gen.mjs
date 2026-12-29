// Генератор англо-русского словаря для Unserious EcoSim.
// Собирает все русские строки из gamedata, Go-движка/бэкенда и Svelte-интерфейса,
// переводит их через публичный endpoint Google Translate (с кэшем) и пишет
// desktop-ui/src/lib/i18n-data.json: точный словарь + шаблоны для строк с
// подстановками (%s/%d в Go, ${...} в Svelte, {…} в атрибутах).
//
// Запуск: node tools/l10n/gen.mjs
// Кэш: %TEMP%/opencode/l10n_cache.json (можно переопределить L10N_CACHE).
// Ручные правки перевода — в tools/l10n/overrides.json (ключ — русская строка
// или скелет с плейсхолдерами ⟦0⟧, значение — английский перевод).

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../..');
const OUT = path.join(ROOT, 'desktop-ui/src/lib/i18n-data.json');
const OVERRIDES = path.join(ROOT, 'tools/l10n/overrides.json');
const CACHE = process.env.L10N_CACHE || 'C:/Users/Genrih/AppData/Local/Temp/opencode/l10n_cache.json';

const hasCyr = (s) => /[А-Яа-яЁё]/.test(s);
const isDisplay = (s) => hasCyr(s) && s.trim().length >= 1;

// ---------------------------------------------------------------------------
// Извлечение строк
// ---------------------------------------------------------------------------

const rawExact = new Set(); // точные строки без подстановок
const rawTemplates = new Map(); // skeleton (с ⟦k⟧) -> { tokens: [{kind}], raw }

function protectSkeleton(str, tokens) {
  // tokens — массив видов плейсхолдеров; возвращает skeleton с ⟦0⟧, ⟦1⟧…
  let out = '';
  let last = 0;
  for (let k = 0; k < tokens.length; k++) {
    out += str.slice(last, tokens[k].start) + `⟦${k}⟧`;
    last = tokens[k].end;
  }
  out += str.slice(last);
  return out;
}

function addRawString(s) {
  if (!isDisplay(s)) return;
  rawExact.add(s);
}

const GO_VERB_RE = /%(?:\[[0-9]+\])?[+\-# 0]*(?:\d+|\*)?(?:\.(?:\d+|\*))?[a-zA-Z%]/g;

function addGoString(s) {
  if (!isDisplay(s)) return;
  GO_VERB_RE.lastIndex = 0;
  const tokens = [];
  let m;
  let idx = 0;
  while ((m = GO_VERB_RE.exec(s))) {
    const verb = m[0];
    if (verb === '%%') {
      tokens.push({ kind: 'pct', start: m.index, end: m.index + m[0].length });
      continue;
    }
    const ch = verb[verb.length - 1];
    let kind = 'str';
    if ('dioxXbUc'.includes(ch)) kind = 'int';
    else if ('fFeEgG'.includes(ch)) kind = 'float';
    tokens.push({ kind, start: m.index, end: m.index + m[0].length, idx: idx++ });
  }
  if (tokens.length === 0) {
    rawExact.add(s);
    return;
  }
  const skeleton = protectSkeleton(s, tokens);
  if (!rawTemplates.has(skeleton)) rawTemplates.set(skeleton, { tokens, raw: s });
  // Если строка с % используется ещё и как обычный текст — на всякий случай
  // кладём её же в точный словарь (переведётся без шаблона).
  rawExact.add(s);
}

// --- Go-сканер строковых литералов ---
function scanGo(src, onString) {
  let i = 0;
  while (i < src.length) {
    const c = src[i];
    if (c === '/' && src[i + 1] === '/') { while (i < src.length && src[i] !== '\n') i++; continue; }
    if (c === '/' && src[i + 1] === '*') { i += 2; while (i < src.length && !(src[i] === '*' && src[i + 1] === '/')) i++; i += 2; continue; }
    if (c === '"') {
      let j = i + 1, raw = '';
      while (j < src.length) {
        const d = src[j];
        if (d === '\\') {
          const n = src[j + 1];
          if (n === 'n') raw += '\n';
          else if (n === 't') raw += '\t';
          else if (n === 'r') raw += '\r';
          else if (n === '"') raw += '"';
          else if (n === '\\') raw += '\\';
          else if (n === 'u') { raw += String.fromCharCode(parseInt(src.slice(j + 2, j + 6), 16)); j += 4; }
          else raw += n;
          j += 2;
        } else if (d === '"') { break; } else { raw += d; j++; }
      }
      onString(raw);
      i = j + 1;
      continue;
    }
    if (c === '`') {
      const j = src.indexOf('`', i + 1);
      if (j < 0) break;
      onString(src.slice(i + 1, j));
      i = j + 1;
      continue;
    }
    if (c === "'") {
      let j = i + 1;
      while (j < src.length) {
        if (src[j] === '\\') j += 2;
        else if (src[j] === "'") { j++; break; }
        else j++;
      }
      i = j;
      continue;
    }
    i++;
  }
}

// --- JS/Svelte script-сканер (строки, шаблонные литералы с ${...}) ---
function scanJs(src, onLiteral, onTemplate) {
  let i = 0;
  const n = src.length;
  while (i < n) {
    const c = src[i];
    if (c === '/' && src[i + 1] === '/') { while (i < n && src[i] !== '\n') i++; continue; }
    if (c === '/' && src[i + 1] === '*') { i += 2; while (i < n && !(src[i] === '*' && src[i + 1] === '/')) i++; i += 2; continue; }
    if (c === "'" || c === '"') {
      const q = c; let j = i + 1, raw = '';
      while (j < n) {
        const d = src[j];
        if (d === '\\') {
          const nx = src[j + 1];
          if (nx === 'n') raw += '\n';
          else if (nx === 't') raw += '\t';
          else if (nx === 'r') raw += '\r';
          else raw += nx;
          j += 2;
        } else if (d === q) { break; } else { raw += d; j++; }
      }
      onLiteral(raw);
      i = j + 1;
      continue;
    }
    if (c === '`') {
      let j = i + 1, raw = '';
      while (j < n) {
        const d = src[j];
        if (d === '\\') {
          const nx = src[j + 1];
          if (nx === 'n') raw += '\n';
          else if (nx === 't') raw += '\t';
          else if (nx === 'r') raw += '\r';
          else if (nx === '`') raw += '`';
          else if (nx === '$') raw += '$';
          else raw += nx;
          j += 2;
        } else if (d === '$' && src[j + 1] === '{') {
          raw += '${';
          j += 2;
          let depth = 1;
          while (j < n && depth > 0) {
            const e = src[j];
            if (e === '{') depth++;
            else if (e === '}') { depth--; if (depth === 0) { j++; break; } }
            else if (e === "'" || e === '"' || e === '`') {
              const q = e; raw += e; j++;
              while (j < n) {
                const f = src[j]; raw += f;
                if (f === '\\') { if (j + 1 < n) { raw += src[j + 1]; j += 2; continue; } }
                j++;
                if (f === q) break;
              }
              continue;
            }
            raw += e; j++;
          }
          raw += '}';
        } else if (d === '`') { break; } else { raw += d; j++; }
      }
      onTemplate(raw);
      i = j + 1;
      continue;
    }
    i++;
  }
}

function addJsString(s) {
  if (!isDisplay(s)) return;
  // строки, похожие на Svelte-шаблоны/HTML-куски, тоже полезны как точные
  rawExact.add(s);
}

function addJsTemplate(raw) {
  if (!isDisplay(raw) || !raw.includes('${')) { addJsString(raw); return; }
  // Находим ${...} с учётом вложенных скобок
  const tokens = [];
  let i = 0;
  while (i < raw.length) {
    if (raw[i] === '$' && raw[i + 1] === '{') {
      const start = i;
      i += 2;
      let depth = 1;
      while (i < raw.length && depth > 0) {
        const c = raw[i];
        if (c === '{') depth++;
        else if (c === '}') depth--;
        else if (c === "'" || c === '"' || c === '`') {
          const q = c; i++;
          while (i < raw.length) {
            if (raw[i] === '\\') { i += 2; continue; }
            if (raw[i] === q) { i++; break; }
            i++;
          }
          continue;
        }
        i++;
      }
      tokens.push({ kind: 'expr', start, end: i });
    } else i++;
  }
  if (tokens.length === 0) { rawExact.add(raw); return; }
  // Внутри выражений могут быть русские строки ('Да'/'Нет') — извлечём их
  for (const t of tokens) {
    const expr = raw.slice(t.start + 2, t.end - 1);
    scanJs(expr, addJsString, addJsTemplate);
  }
  const skeleton = protectSkeleton(raw, tokens);
  if (!rawTemplates.has(skeleton)) rawTemplates.set(skeleton, { tokens, raw });
  rawExact.add(raw);
}

function extractBalanced(s, start, open = '{', close = '}') {
  // start указывает на open; возвращает индекс после парной close или -1
  let depth = 0;
  let i = start;
  while (i < s.length) {
    const c = s[i];
    if (c === open) depth++;
    else if (c === close) { depth--; if (depth === 0) return i + 1; }
    else if (c === "'" || c === '"' || c === '`') {
      const q = c; i++;
      while (i < s.length) {
        if (s[i] === '\\') { i += 2; continue; }
        if (s[i] === q) { i++; break; }
        i++;
      }
      continue;
    }
    i++;
  }
  return -1;
}

const ATTR_ALLOW = new Set(['title', 'placeholder', 'aria-label', 'alt', 'value', 'label', 'data-tooltip']);

function addAttrValue(val) {
  if (!isDisplay(val)) return;
  if (!val.includes('{')) { rawExact.add(val); return; }
  // значение-шаблон с {выражениями} Svelte
  const tokens = [];
  let i = 0;
  while (i < val.length) {
    if (val[i] === '{') {
      const end = extractBalanced(val, i);
      if (end < 0) break;
      tokens.push({ kind: 'expr', start: i, end });
      i = end;
    } else i++;
  }
  if (tokens.length === 0) { rawExact.add(val); return; }
  for (const t of tokens) scanJs(val.slice(t.start + 1, t.end - 1), addJsString, addJsTemplate);
  const skeleton = protectSkeleton(val, tokens);
  if (!rawTemplates.has(skeleton)) rawTemplates.set(skeleton, { tokens, raw: val });
  rawExact.add(val);
}

function extractSvelte(src) {
  let i = 0;
  while (i < src.length) {
    if (src.startsWith('<script', i)) {
      const end = src.indexOf('</script>', i);
      if (end < 0) break;
      const bodyStart = src.indexOf('>', i) + 1;
      scanJs(src.slice(bodyStart, end), addJsString, addJsTemplate);
      i = end + 9;
      continue;
    }
    if (src.startsWith('<style', i)) {
      const end = src.indexOf('</style>', i);
      if (end < 0) break;
      i = end + 8;
      continue;
    }
    if (src.startsWith('<!--', i)) {
      const end = src.indexOf('-->', i);
      i = end < 0 ? src.length : end + 3;
      continue;
    }
    if (src[i] === '<') {
      // тег: ищем конец с учётом кавычек и {…}
      let j = i + 1;
      let tagEnd = -1;
      while (j < src.length) {
        const c = src[j];
        if (c === '"' || c === "'") {
          const q = c; j++;
          while (j < src.length && src[j] !== q) { if (src[j] === '{') { const e = extractBalanced(src, j); if (e > 0) j = e; else j++; } else j++; }
          j++;
          continue;
        }
        if (c === '{') { const e = extractBalanced(src, j); j = e > 0 ? e : j + 1; continue; }
        if (c === '>') { tagEnd = j; break; }
        j++;
      }
      if (tagEnd < 0) break;
      const tag = src.slice(i + 1, tagEnd);
      // атрибуты
      const attrRe = /([:@\w-]+)\s*=\s*(?:"([^"]*)"|'([^']*)')/g;
      let m;
      while ((m = attrRe.exec(tag))) {
        const name = m[1].toLowerCase();
        const val = m[2] !== undefined ? m[2] : m[3];
        if (ATTR_ALLOW.has(name) && val) addAttrValue(val);
      }
      // Svelte-выражения в атрибутах и директивах: tabs={[...]}, title={`...`} и т.п.
      {
        let j = 0;
        while (j < tag.length) {
          const ch = tag[j];
          if (ch === '"' || ch === "'") {
            const q = ch; j++;
            while (j < tag.length && tag[j] !== q) { if (tag[j] === '\\') j += 2; else j++; }
            j++;
            continue;
          }
          if (ch === '{') {
            const e = extractBalanced(tag, j);
            if (e > 0) {
              scanJs(tag.slice(j + 1, e - 1), addJsString, addJsTemplate);
              j = e;
              continue;
            }
          }
          j++;
        }
      }
      i = tagEnd + 1;
      continue;
    }
    if (src[i] === '{') {
      const end = extractBalanced(src, i);
      if (end < 0) { i++; continue; }
      scanJs(src.slice(i + 1, end - 1), addJsString, addJsTemplate);
      i = end;
      continue;
    }
    // текст до следующего < или {
    let j = i;
    while (j < src.length && src[j] !== '<' && src[j] !== '{') j++;
    const text = src.slice(i, j).replace(/\s+/g, ' ').trim();
    if (text && isDisplay(text)) rawExact.add(text);
    i = j;
  }
}

function walkFiles(dir, exts, out = []) {
  for (const f of fs.readdirSync(dir)) {
    const p = path.join(dir, f);
    const st = fs.statSync(p);
    if (st.isDirectory()) {
      if (/node_modules|dist|\.git|saves/.test(p)) continue;
      walkFiles(p, exts, out);
    } else if (exts.some((e) => p.endsWith(e))) out.push(p);
  }
  return out;
}

function collectGamedataStrings() {
  for (const f of walkFiles(path.join(ROOT, 'internal/gamedata'), ['.json'])) {
    const j = JSON.parse(fs.readFileSync(f, 'utf8'));
    const visit = (v) => {
      if (typeof v === 'string') addRawString(v);
      else if (Array.isArray(v)) v.forEach(visit);
      else if (v && typeof v === 'object') Object.values(v).forEach(visit);
    };
    visit(j);
  }
}

function collectGoStrings() {
  const files = [
    ...walkFiles(path.join(ROOT, 'internal'), ['.go']),
    ...walkFiles(path.join(ROOT, 'cmd/desktop'), ['.go']),
  ].filter((f) => !f.endsWith('_test.go'));
  for (const f of files) {
    scanGo(fs.readFileSync(f, 'utf8'), addGoString);
  }
}

function collectSvelteStrings() {
  for (const f of walkFiles(path.join(ROOT, 'desktop-ui/src'), ['.svelte', '.ts'])) {
    const src = fs.readFileSync(f, 'utf8');
    if (f.endsWith('.svelte')) extractSvelte(src);
    else scanJs(src, addJsString, addJsTemplate);
  }
}

// ---------------------------------------------------------------------------
// Перевод через Google Translate
// ---------------------------------------------------------------------------

function loadCache() {
  try { return JSON.parse(fs.readFileSync(CACHE, 'utf8')); } catch { return {}; }
}
function saveCache(cache) {
  fs.mkdirSync(path.dirname(CACHE), { recursive: true });
  fs.writeFileSync(CACHE, JSON.stringify(cache), 'utf8');
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const SENT_RE = /⟦(\d+)⟧/g;
function sentinelsOf(s) {
  const arr = [];
  let m;
  SENT_RE.lastIndex = 0;
  while ((m = SENT_RE.exec(s))) arr.push(Number(m[1]));
  return arr.sort((a, b) => a - b).join(',');
}

async function requestTranslate(text) {
  const body = 'q=' + encodeURIComponent(text);
  const url = 'https://translate.googleapis.com/translate_a/single?client=gtx&sl=ru&tl=en&dt=t';
  let lastErr;
  for (let attempt = 0; attempt < 5; attempt++) {
    try {
      const res = await fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/x-www-form-urlencoded;charset=UTF-8' },
        body,
      });
      if (!res.ok) throw new Error('HTTP ' + res.status);
      const json = await res.json();
      let out = '';
      for (const seg of json[0] || []) out += seg[0] || '';
      return out;
    } catch (e) {
      lastErr = e;
      await sleep(600 * Math.pow(2, attempt));
    }
  }
  throw lastErr;
}

function encodeTransport(s) {
  return s.replace(/\\/g, '\\\\').replace(/\n/g, '⏎').replace(/\r/g, '').replace(/\t/g, '⇥');
}
function decodeTransport(s) {
  return s.replace(/⏎/g, '\n').replace(/⇥/g, '\t').replace(/\\\\/g, '\\');
}

async function translateOneEncoded(enc, cache) {
  if (cache[enc] !== undefined) return cache[enc];
  if (!hasCyr(enc)) return enc;
  let out = await requestTranslate(enc);
  out = decodeTransport(out.trim());
  if (sentinelsOf(enc) !== sentinelsOf(out)) {
    // Вторая попытка: по одному предложению/фрагменту
    await sleep(300);
    let retry = await requestTranslate(enc);
    retry = decodeTransport(retry.trim());
    if (sentinelsOf(enc) === sentinelsOf(retry)) out = retry;
    else {
      console.warn('SENTINEL MISMATCH:', JSON.stringify(enc), '=>', JSON.stringify(out));
      out = enc;
    }
  }
  cache[enc] = out;
  return out;
}

async function translateAll(strings) {
  const cache = loadCache();
  const todo = [];
  const seen = new Set();
  for (const s of strings) {
    if (!s || seen.has(s)) continue;
    seen.add(s);
    const enc = encodeTransport(s);
    if (cache[enc] === undefined) todo.push(enc);
  }
  console.log(`translation cache: ${Object.keys(cache).length}, new items: ${todo.length}`);
  // батчи по длине
  const batches = [];
  let cur = [], curLen = 0;
  for (const enc of todo) {
    if (enc.length > 1800) { if (cur.length) { batches.push(cur); cur = []; curLen = 0; } batches.push([enc]); continue; }
    if (cur.length >= 40 || curLen + enc.length > 2200) { batches.push(cur); cur = []; curLen = 0; }
    cur.push(enc); curLen += enc.length + 1;
  }
  if (cur.length) batches.push(cur);

  let done = 0, savedAt = 0;
  const CONC = 4;
  async function worker(wid) {
    while (true) {
      const idx = done++;
      if (idx >= batches.length) return;
      const batch = batches[idx];
      try {
        if (batch.length === 1) {
          await translateOneEncoded(batch[0], cache);
        } else {
          const encJoined = batch.join('\n');
          let translated = await requestTranslate(encJoined);
          const lines = translated.split('\n').map((l) => decodeTransport(l.trim()));
          if (lines.length === batch.length) {
            for (let i = 0; i < batch.length; i++) {
              const enc = batch[i];
              const out = lines[i];
              if (sentinelsOf(encodeTransport(enc)) === sentinelsOf(out) && hasCyr(enc)) cache[enc] = out;
              else if (!hasCyr(enc)) cache[enc] = enc;
              else {
                // батч дал странный результат по элементу — переводим в одиночку
                await sleep(120);
                await translateOneEncoded(enc, cache).catch(() => {});
              }
            }
          } else {
            // число строк не совпало — по одному
            for (const enc of batch) {
              await sleep(60);
              await translateOneEncoded(enc, cache).catch(() => {});
            }
          }
        }
      } catch (e) {
        console.warn('batch failed:', String(e).slice(0, 120));
        for (const enc of batch) {
          try { await translateOneEncoded(enc, cache); } catch {}
        }
      }
      if (idx - savedAt >= 25) { savedAt = idx; saveCache(cache); }
      if (idx % 20 === 0) console.log(`  ${Math.min(idx + 1, batches.length)}/${batches.length} batches, cache=${Object.keys(cache).length}`);
    }
  }
  await Promise.all(Array.from({ length: CONC }, (_, i) => worker(i)));
  saveCache(cache);
  const result = new Map();
  for (const enc of seen) {
    const t = cache[encodeTransport(enc)];
    result.set(enc, t === undefined ? sFallback(enc) : t);
  }
  return { result, cache };
  function sFallback(enc) { return decodeTransport(enc); }
}

// ---------------------------------------------------------------------------
// Сборка итогового JSON
// ---------------------------------------------------------------------------

function escapeRegex(s) {
  return s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function buildPattern(skeleton, enSkeleton, tokens) {
  // skeleton/enSkeleton — строки с ⟦k⟧ (в enSkeleton индексы те же, что в tokens)
  const parts = skeleton.split(SENT_RE);
  // split с захватом индексов: [lit, idx, lit, idx, ..., lit]
  let re = '^';
  let tpl = '';
  let group = 0;
  const tokenByIndex = new Map(tokens.map((t, i) => [i, t]));
  // для tpl: будем подставлять маркеры ⟦c⟧ (номер группы захвата)
  const enSkeletonWithGroups = enSkeleton.replace(SENT_RE, (all, idxStr) => {
    const idx = Number(idxStr);
    const tok = tokenByIndex.get(idx) || { kind: 'str' };
    if (tok.kind === 'pct') return '%';
    group++;
    tok.group = group;
    return `⟦${group - 1}⟧`;
  });
  // пересобираем regex и tpl по RU-скелету
  group = 0;
  const usedGroups = new Map();
  tpl = enSkeletonWithGroups;
  for (let p = 0; p < parts.length; p++) {
    if (p % 2 === 0) {
      const lit = parts[p];
      re += escapeRegex(lit);
      if (p === parts.length - 1) {
        // всё
      }
    } else {
      const idx = Number(parts[p]);
      const tok = tokenByIndex.get(idx) || { kind: 'str' };
      if (tok.kind === 'pct') re += '%';
      else {
        group++;
        usedGroups.set(idx, group);
        if (tok.kind === 'int') re += '(-?\\d+)';
        else if (tok.kind === 'float') re += '(-?\\d+(?:[.,]\\d+)?(?:[eE][+-]?\\d+)?)';
        else re += '([\\s\\S]*?)';
      }
    }
  }
  re += '$';
  // tpl сейчас ссылается на группы, назначенные в порядке появления в EN-строке;
  // а regex-группы назначены в порядке появления в RU-строке. Пересчитаем tpl
  // на индексы RU-групп:
  tpl = enSkeleton.replace(SENT_RE, (all, idxStr) => {
    const idx = Number(idxStr);
    const tok = tokenByIndex.get(idx) || { kind: 'str' };
    if (tok.kind === 'pct') return '%';
    const g = usedGroups.get(idx);
    return g ? `⟦${g - 1}⟧` : all;
  });
  if (re.length < 4) return null;
  return { re, tpl };
}

async function main() {
  console.log('collecting strings…');
  collectGamedataStrings();
  collectGoStrings();
  collectSvelteStrings();
  // Строки с плейсхолдерами тоже отправляем на перевод (в виде скелетов)
  const skeletonKeys = new Set([...rawTemplates.keys()]);
  const hasGoVerb = (s) => {
    GO_VERB_RE.lastIndex = 0;
    let m;
    while ((m = GO_VERB_RE.exec(s))) if (m[0] !== '%%') return true;
    return false;
  };
  const plainKeys = new Set([...rawExact].filter((s) => !s.includes('⟦') && !s.includes('${') && !hasGoVerb(s)));
  // Ручные правки (загружаем заранее, чтобы не гонять их через переводчик)
  let overrides = {};
  try { overrides = JSON.parse(fs.readFileSync(OVERRIDES, 'utf8')); } catch {}
  const overridden = new Set(Object.keys(overrides));
  // точные строки, содержащие случайные символы ⟦…⟧ или шаблонные плейсхолдеры, не трогаем
  const allSources = new Set([...skeletonKeys, ...plainKeys].filter((s) => !overridden.has(s)));
  console.log(`unique strings: ${allSources.size} (exact ${plainKeys.size}, templates ${skeletonKeys.size}, overrides ${overridden.size})`);

  // Нормализация перед переводом: одиночные переводы строк/табы кодируются внутри translateAll
  const { result } = await translateAll([...allSources]);

  const dict = {};
  for (const s of plainKeys) {
    let en = overrides[s] !== undefined ? overrides[s] : result.get(s);
    if (!en) continue;
    en = en.trim();
    if (/^[А-ЯЁ]/.test(s) && /^[a-z]/.test(en)) en = en[0].toUpperCase() + en.slice(1);
    if (en && en !== s) dict[s] = en;
  }
  // Ручные записи-глоссарий, даже если строки нет в исходниках как отдельной
  for (const [ru, en] of Object.entries(overrides)) {
    if (ru.includes('⟦') || ru.includes('%') || ru.includes('${')) continue;
    if (dict[ru] === undefined && en && en !== ru) dict[ru] = en;
  }
  // строки с плейсхолдерами как точные (если вдруг встретятся буквально) — пропускаем
  const patterns = [];
  for (const [skeleton, meta] of rawTemplates) {
    // Применяем overrides к скелету и, если надо, к «сырой» строке
    let enSkeleton = overrides[skeleton] !== undefined ? overrides[skeleton]
      : (overrides[meta.raw] !== undefined ? encodeOverrideForSkeleton(meta.raw, meta.tokens, overrides[meta.raw]) : result.get(skeleton));
    if (!enSkeleton) continue;
    enSkeleton = enSkeleton.trim();
    if (/^[А-ЯЁ]/.test(skeleton) && /^[a-z]/.test(enSkeleton)) enSkeleton = enSkeleton[0].toUpperCase() + enSkeleton.slice(1);
    if (!enSkeleton || enSkeleton === skeleton) continue;
    const pat = buildPattern(skeleton, enSkeleton, meta.tokens);
    if (pat) patterns.push({ ...pat, weight: skeleton.replace(SENT_RE, '').length });
  }
  patterns.sort((a, b) => b.weight - a.weight);
  const seenRe = new Set();
  const finalPatterns = [];
  for (const p of patterns) {
    if (seenRe.has(p.re)) continue;
    seenRe.add(p.re);
    finalPatterns.push({ re: p.re, tpl: p.tpl });
  }

  addGeneratedComposites(dict);

  const data = { dict, patterns: finalPatterns };
  fs.mkdirSync(path.dirname(OUT), { recursive: true });
  fs.writeFileSync(OUT, JSON.stringify(data), 'utf8');
  console.log(`written ${OUT}: dict=${Object.keys(dict).length}, patterns=${finalPatterns.length}, size=${(fs.statSync(OUT).size / 1024).toFixed(0)} KB`);
}

function encodeOverrideForSkeleton(raw, tokens, enRaw) {
  // Если override задан для «сырой» строки с %s, переносим плейсхолдеры в ⟦k⟧
  // (просто возвращаем как есть — шаблон должен уже быть с ⟦k⟧).
  return enRaw;
}

function addGeneratedComposites(dict) {
  // Страны: основа + окончание (генерируются движком в countries.go)
  const stems = {
    'Вал': 'Val', 'Кор': 'Kor', 'Тар': 'Tar', 'Мир': 'Mir', 'Дор': 'Dor', 'Лан': 'Lan',
    'Зар': 'Zar', 'Бел': 'Bel', 'Нор': 'Nor', 'Гал': 'Gal', 'Рос': 'Ros', 'Вен': 'Ven',
    'Ост': 'Ost', 'Крам': 'Kram', 'Иль': 'Il', 'Сар': 'Sar', 'Тен': 'Ten', 'Лор': 'Lor',
    'Мар': 'Mar', 'Фел': 'Fel', 'Дан': 'Dan', 'Кер': 'Ker', 'Вел': 'Vel', 'Гром': 'Grom',
    'Яр': 'Yar', 'Свет': 'Svet', 'Лад': 'Lad', 'Мор': 'Mor', 'Рад': 'Rad', 'Тих': 'Tih',
    'Бор': 'Bor', 'Сол': 'Sol', 'Вет': 'Vet', 'Нур': 'Nur', 'Эль': 'El', 'Кам': 'Kam',
    'Рен': 'Ren', 'Син': 'Sin', 'Тор': 'Tor', 'Хал': 'Hal',
  };
  const endings = {
    'ия': 'ia', 'ланд': 'land', 'гард': 'gard', 'мир': 'mir', 'дор': 'dor', 'стан': 'stan',
    'ика': 'ika', 'ина': 'ina', 'ово': 'ovo', 'град': 'grad', 'поль': 'pol', 'рия': 'ria',
    'аль': 'al', 'ор': 'or', 'ис': 'is', 'ей': 'ey', 'ан': 'an', 'ум': 'um',
  };
  try {
    const tpl = JSON.parse(fs.readFileSync(path.join(ROOT, 'internal/gamedata/countries/templates.json'), 'utf8'));
    for (const st of tpl.name_stems || []) for (const en of tpl.name_endings || []) {
      const ru = st + en;
      if (!dict[ru] && stems[st] && endings[en]) dict[ru] = stems[st] + endings[en];
    }
  } catch (e) { console.warn('country composites skipped:', String(e).slice(0, 80)); }

  // Правители: имя + прозвище (rulers.go)
  const first = {
    'Борис': 'Boris', 'Иван': 'Ivan', 'Всеволод': 'Vsevolod', 'Мирослав': 'Miroslav',
    'Ростислав': 'Rostislav', 'Ярополк': 'Yaropolk', 'Добрыня': 'Dobrynya', 'Святослав': 'Svyatoslav',
    'Любомир': 'Lyubomir', 'Радомир': 'Radomir', 'Тихон': 'Tikhon', 'Захар': 'Zakhar',
    'Лука': 'Luka', 'Аскольд': 'Askold', 'Глеб': 'Gleb', 'Олег': 'Oleg', 'Ратибор': 'Ratibor',
    'Мечислав': 'Mechislav', 'Драгомир': 'Dragomir', 'Ян': 'Yan', 'Светозар': 'Svetozar',
  };
  const suffixes = {
    '': '', ' Мудрый': ' the Wise', ' Грозный': ' the Terrible', ' Тихий': ' the Quiet',
    ' Весёлый': ' the Merry', ' Бородатый': ' the Bearded', ' Хитрый': ' the Cunning',
    ' Неутомимый': ' the Tireless', ' Толстый': ' the Fat', ' Рыжий': ' the Red',
  };
  for (const [ru, en] of Object.entries(first)) if (!dict[ru]) dict[ru] = en;
  for (const [rs, es] of Object.entries(suffixes)) {
    const clean = rs.trim();
    if (clean && !dict[clean]) {
      // прозвище правителя идёт после имени: «Dobrynya the Wise»
      dict[clean] = es.trim();
    }
    for (const [fr, fe] of Object.entries(first)) {
      const ru = fr + rs;
      if (!dict[ru]) dict[ru] = fe + es;
    }
  }
}

main().catch((e) => { console.error(e); process.exit(1); });
