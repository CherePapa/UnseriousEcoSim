// Локализация интерфейса Unserious EcoSim (0.33).
// Английский словарь и шаблоны генерируются tools/l10n/gen.mjs и лежат в
// i18n-data.json. Перевод применяется к DOM поверх Svelte: текстовые узлы и
// подсказки/placeholder'ы переводятся на лету, а при смене языка
// восстанавливаются из сохранённых оригиналов. Так перевод не зависит от
// того, в каком Svelte-компоненте нарисована строка, и не ломает логику,
// которая сравнивает русские значения (архетипы, позиции сословий и т.п.).
import data from './i18n-data.json';

type RawPattern = { re: string; tpl: string };
type CompiledPattern = { rx: RegExp; tpl: string };

const EN: { dict: Record<string, string>; patterns: RawPattern[] } = data as any;

const dict: Record<string, string> = EN.dict || {};
const normDict: Record<string, string> = {};
const lowerDict: Record<string, string> = {};
for (const key of Object.keys(dict)) {
  const val = dict[key];
  normDict[key] = val;
  const collapsed = key.replace(/\s+/g, ' ').trim();
  if (!(collapsed in normDict)) normDict[collapsed] = val;
  const lower = key.toLowerCase();
  if (!(lower in lowerDict)) lowerDict[lower] = val;
}

const rawPatterns: RawPattern[] = EN.patterns || [];
let compiledPatterns: CompiledPattern[] | null = null;

function patterns(): CompiledPattern[] {
  if (compiledPatterns) return compiledPatterns;
  const out: CompiledPattern[] = [];
  for (const p of rawPatterns) {
    try {
      out.push({ rx: new RegExp(p.re), tpl: p.tpl });
    } catch (e) {
      // битый шаблон не должен ломать интерфейс
    }
  }
  compiledPatterns = out;
  return out;
}

let lang = 'ru';
let observer: MutationObserver | null = null;
let observerStarted = false;
let applying = false;

const textRecords = new Map<Text, { orig: string; applied: string }>();
const attrRecords = new Map<Element, Record<string, { orig: string; applied: string }>>();

const ATTRS = ['placeholder', 'title', 'aria-label', 'alt', 'data-tooltip'];
const SKIP_TAGS = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'TEXTAREA']);

function hasCyr(s: string): boolean {
  return /[А-Яа-яЁё]/.test(s);
}

function lookupWord(word: string): string | null {
  if (dict[word] !== undefined) return dict[word];
  const lower = word.toLowerCase();
  if (lowerDict[lower] !== undefined) {
    const t = lowerDict[lower];
    if (word && word[0] !== word[0].toLowerCase() && t) return t[0].toUpperCase() + t.slice(1);
    return t;
  }
  return null;
}

// Фолбэк для составных имён (правители, племена, страны с римской цифрой):
// переводим по словам, только если это короткое имя без знаков конца фразы.
function wordFallback(s: string, depth: number): string | null {
  if (depth > 0) return null;
  if (s.length > 90 || /[.!?;:,]/.test(s)) return null;
  const parts = s.split(/(\s+|[()«»"—–-]+)/);
  const words = parts.filter((p) => p && !/^\s+$/.test(p) && !/^[()«»"—–-]+$/.test(p));
  if (words.length < 2 || words.length > 5) return null;
  let anyCyr = false;
  const out: string[] = [];
  for (const p of parts) {
    if (!p) continue;
    if (!hasCyr(p)) {
      out.push(p);
      continue;
    }
    if (/^[()«»"—–-]+$/.test(p)) {
      out.push(p);
      continue;
    }
    anyCyr = true;
    const t = lookupWord(p);
    if (t == null) return null;
    out.push(t);
  }
  return anyCyr ? out.join('') : null;
}

function splitJoin(s: string, sep: string, depth: number): string | null {
  if (!s.includes(sep)) return null;
  const parts = s.split(sep);
  if (parts.length < 2 || parts.length > 40) return null;
  let changed = false;
  const out: string[] = [];
  for (const part of parts) {
    if (!part.trim()) {
      out.push(part);
      continue;
    }
    if (!hasCyr(part)) {
      out.push(part);
      continue;
    }
    const t = translateCore(part, depth + 1);
    if (t === part) return null; // часть не перевелась — не ломаем строку
    changed = true;
    out.push(t);
  }
  return changed ? out.join(sep) : null;
}

// Разбор составных строк, которые Go собирает конкатенацией:
// «Производство: Пшеница +10% · Наука +10%», списки названий через запятую,
// «технология «Огонь»» и т.п.
function structuralFallback(s: string, depth: number): string | null {
  if (depth >= 4) return null;
  for (const sep of [' · ', ', ', '; ', ' + ']) {
    const r = splitJoin(s, sep, depth);
    if (r != null) return r;
  }
  const ph = /^(технология|мутация|постройка|эпоха)\s+«([\s\S]+)»$/.exec(s);
  if (ph) {
    const label = translateCore(ph[1], depth + 1);
    const name = translateCore(ph[2], depth + 1);
    return label + ' “' + name + '”';
  }
  const colon = /^([А-Яа-яЁё][^:]{1,40}):\s+([\s\S]+)$/.exec(s);
  if (colon) {
    const label = translateCore(colon[1], depth + 1);
    const val = translateCore(colon[2], depth + 1);
    if (label !== colon[1] || val !== colon[2]) return label + ': ' + val;
  }
  const stat = /^([А-Яа-яЁё][^0-9≥≤+\-−]*?)\s*((?:≥|≤|>=|<=|[+\-−])?\s*\d+(?:[.,]\d+)?\s*%?)$/.exec(s);
  if (stat) {
    const label = translateCore(stat[1], depth + 1);
    if (label !== stat[1]) return label + ' ' + stat[2];
  }
  // «Лука — «Философ на троне»» (титул правителя: имя — «причуда»)
  const titled = /^([А-Яа-яЁё][^—]{1,60}?)\s+—\s+«([\s\S]+)»$/.exec(s);
  if (titled) {
    const who = translateCore(titled[1].trim(), depth + 1);
    const what = translateCore(titled[2], depth + 1);
    if (who !== titled[1].trim() || what !== titled[2]) return who + ' — “' + what + '”';
  }
  return null;
}

function translateCore(s: string, depth: number): string {
  if (lang !== 'en' || !s || !hasCyr(s)) return s;
  const exact = dict[s];
  if (exact !== undefined) return exact;
  const normalized = s.replace(/\s+/g, ' ').trim();
  const normalizedHit = normDict[normalized];
  if (normalizedHit !== undefined) return normalizedHit;
  if (depth < 3) {
    for (const p of patterns()) {
      const m = p.rx.exec(s);
      if (!m) continue;
      return p.tpl.replace(/⟦(\d+)⟧/g, (all, idx) => {
        const cap = m[Number(idx) + 1];
        return cap === undefined ? all : translateCore(cap, depth + 1);
      });
    }
  }
  const byStructure = structuralFallback(s, depth);
  if (byStructure != null) return byStructure;
  const byWords = wordFallback(s, depth);
  if (byWords != null) return byWords;
  return s;
}

// Перевод строки с сохранением ведущих/замыкающих пробелов.
export function translateText(raw: string): string {
  if (lang !== 'en' || !raw || !hasCyr(raw)) return raw;
  const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(raw);
  if (!m) return raw;
  const core = m[2];
  if (!core || !hasCyr(core)) return raw;
  const translated = translateCore(core, 0);
  return translated === core ? raw : m[1] + translated + m[3];
}

export function getUiLanguage(): string {
  return lang;
}

function isSkipped(el: Element | null): boolean {
  let cur: Element | null = el;
  while (cur) {
    if (SKIP_TAGS.has(cur.tagName)) return true;
    if (cur.hasAttribute && cur.hasAttribute('data-no-i18n')) return true;
    cur = cur.parentElement;
  }
  return false;
}

function shouldTranslateAttr(el: Element, name: string): boolean {
  if (name === 'value') {
    if (el.tagName !== 'INPUT') return false;
    const type = ((el as HTMLInputElement).type || '').toLowerCase();
    return type === 'button' || type === 'submit' || type === 'reset';
  }
  return true;
}

function processTextNode(node: Text) {
  if (!node || isSkipped(node.parentElement)) return;
  const cur = node.nodeValue ?? '';
  let rec = textRecords.get(node);
  let orig: string;
  if (!rec) orig = cur;
  else if (cur === rec.applied) orig = rec.orig;
  else orig = cur;
  const target = lang === 'en' ? translateText(orig) : orig;
  textRecords.set(node, { orig, applied: target });
  if (target !== cur) {
    applying = true;
    try {
      node.nodeValue = target;
    } finally {
      applying = false;
    }
  }
}

function processAttr(el: Element, name: string) {
  if (!el || isSkipped(el) || !shouldTranslateAttr(el, name)) return;
  const cur = el.getAttribute(name);
  if (cur == null) return;
  const recs = attrRecords.get(el) || {};
  const rec = recs[name];
  let orig: string;
  if (!rec) orig = cur;
  else if (cur === rec.applied) orig = rec.orig;
  else orig = cur;
  const target = lang === 'en' ? translateText(orig) : orig;
  recs[name] = { orig, applied: target };
  attrRecords.set(el, recs);
  if (target !== cur) {
    applying = true;
    try {
      el.setAttribute(name, target);
    } finally {
      applying = false;
    }
  }
}

function processElementAttrs(el: Element) {
  for (const a of ATTRS) {
    if (el.hasAttribute(a)) processAttr(el, a);
  }
  if (el.tagName === 'INPUT' && el.hasAttribute('value') && shouldTranslateAttr(el, 'value')) {
    processAttr(el, 'value');
  }
}

function translateSubtree(root: Node | null) {
  if (!root) return;
  if (root.nodeType === Node.TEXT_NODE) {
    processTextNode(root as Text);
    return;
  }
  if (root.nodeType !== Node.ELEMENT_NODE && root.nodeType !== Node.DOCUMENT_FRAGMENT_NODE) return;
  if (root.nodeType === Node.ELEMENT_NODE) {
    const rootEl = root as Element;
    if (isSkipped(rootEl)) return;
    processElementAttrs(rootEl);
  }
  const walker = document.createTreeWalker(root, NodeFilter.SHOW_ELEMENT | NodeFilter.SHOW_TEXT, {
    acceptNode(node: Node): number {
      if (node.nodeType === Node.ELEMENT_NODE) {
        const el = node as Element;
        if (SKIP_TAGS.has(el.tagName) || el.hasAttribute('data-no-i18n')) return NodeFilter.FILTER_REJECT;
        processElementAttrs(el);
        return NodeFilter.FILTER_SKIP;
      }
      return NodeFilter.FILTER_ACCEPT;
    },
  });
  let n: Node | null;
  while ((n = walker.nextNode())) {
    if (n.nodeType === Node.TEXT_NODE) processTextNode(n as Text);
  }
}

function startObserver() {
  if (observer || typeof document === 'undefined' || !document.body) return;
  observer = new MutationObserver((mutations) => {
    if (applying) return;
    if (lang !== 'en') return;
    for (const mut of mutations) {
      if (mut.type === 'characterData') {
        processTextNode(mut.target as Text);
      } else if (mut.type === 'attributes') {
        processAttr(mut.target as Element, mut.attributeName || '');
      } else if (mut.type === 'childList') {
        mut.addedNodes.forEach((node) => translateSubtree(node));
      }
    }
  });
  observer.observe(document.body, {
    subtree: true,
    childList: true,
    characterData: true,
    attributes: true,
    attributeFilter: [...ATTRS, 'value'],
  });
  observerStarted = true;
}

// Переключает язык DOM-переводчика и перерисовывает уже открытые окна.
export function setUiLanguage(next: string) {
  const code = next === 'en' ? 'en' : 'ru';
  const prev = lang;
  lang = code;
  if (typeof document === 'undefined') return;
  document.documentElement.lang = code;
  document.documentElement.setAttribute('data-lang', code);
  if (!document.body) return;
  if (code === 'en') patterns(); // заранее компилируем шаблоны
  if (!observerStarted) startObserver();
  if (code === 'en' || prev !== code) {
    for (const node of Array.from(textRecords.keys())) {
      if (!node.isConnected) {
        textRecords.delete(node);
        continue;
      }
      processTextNode(node);
    }
    for (const el of Array.from(attrRecords.keys())) {
      if (!el.isConnected) {
        attrRecords.delete(el);
        continue;
      }
      const recs = attrRecords.get(el);
      if (!recs) continue;
      for (const name of Object.keys(recs)) processAttr(el, name);
    }
    translateSubtree(document.body);
  }
}
