declare global {
  interface Window {
    go?: any;
    runtime?: any;
  }
}

function call<T = any>(method: string, ...args: any[]): Promise<T> {
  const fn = window.go?.main?.App?.[method];
  if (!fn) {
    return Promise.reject(new Error('Wails bindings недоступны (запустите desktop-приложение)'));
  }
  return fn(...args);
}

export const api = {
  getState: () => call('GetState'),
  getWorld: () => call('GetWorld'),
  getDiplomacy: () => call('GetDiplomacy'),
  getScience: () => call('GetScience'),
  getMarket: () => call('GetMarket'),
  getStates: () => call('GetStates'),
  getLaws: () => call('GetLaws'),
  getChronicle: () => call('GetChronicle'),
  getBuild: (q: number, r: number) => call('GetBuild', q, r),
  getAlmanac: () => call('GetAlmanac'),
  getDynasty: () => call('GetDynasty'),
  dynastyAction: (kind: string, target = '', choice = '') => call('DynastyAction', kind, target, choice),
  getStoneAge: () => call('GetStoneAge'),
  stoneAgeAction: (kind: string, target = '', choice = '') => call('StoneAgeAction', kind, target, choice),
  getBronzeAge: () => call('GetBronzeAge'),
  bronzeAction: (kind: string, target = '', choice = '') => call('BronzeAction', kind, target, choice),
  getAntiquityAge: () => call('GetAntiquityAge'),
  antiquityAction: (kind: string, target = '', choice = '') => call('AntiquityAction', kind, target, choice),
  getMedievalAge: () => call('GetMedievalAge'),
  medievalAction: (kind: string, target = '', choice = '') => call('MedievalAction', kind, target, choice),
  getEarlyModernAge: () => call('GetEarlyModernAge'),
  earlyModernAction: (kind: string, target = '', choice = '') => call('EarlyModernAction', kind, target, choice),
  getIndustrialAge: () => call('GetIndustrialAge'),
  industrialAction: (kind: string, target = '', choice = '') => call('IndustrialAction', kind, target, choice),
  getAnxiety: () => call('GetAnxiety'),
  anxietyAction: (kind: string, target = '', choice = '') => call('AnxietyAction', kind, target, choice),
  getArena: () => call('GetArena'),
  arenaAction: (kind: string, target = '', choice = '') => call('ArenaAction', kind, target, choice),
  getPower: () => call('GetPower'),
  powerAction: (kind: string) => call('PowerAction', kind),
  powerCityAction: (kind: string, q: number, r: number) => call('PowerCityAction', kind, q, r),
  acknowledgeProvidence: () => call('AcknowledgeProvidence'),
  getTribes: (filter = 'border') => call('GetTribes', filter),

  // 0.23: отдельный режим симулятора бога.
  getGodDeities: () => call('GetGodDeities'),
  getGodScenarios: () => call('GetGodScenarios'),
  startGodMode: (deity: string) => call('StartGodMode', deity),
  startGodModeWithOptions: (deity: string, chosenPeople: boolean, scenario: string) => call('StartGodModeWithOptions', deity, chosenPeople, scenario),
  godAction: (powerId: string) => call('GodAction', powerId),
  godAnswerPrayer: (prayerId: string) => call('GodAnswerPrayer', prayerId),
  chooseGodPeople: (countryId: string) => call('GodChoosePeople', countryId),
  dismissGodScenario: () => call('GodDismissScenario'),
  dismissDivineEnding: () => call('DismissDivineEnding'),
  godDescendAvatar: (countryId: string) => call('GodDescendAvatar', countryId),
  godMoveAvatar: (countryId: string) => call('GodMoveAvatar', countryId),
  godAscendAvatar: () => call('GodAscendAvatar'),
  godSealCovenant: (countryId: string, kind: string) => call('GodSealCovenant', countryId, kind),
  godSendProdigy: (kind: string, countryId: string) => call('GodSendProdigy', kind, countryId),
  godRenameCountry: (countryId: string, name: string) => call('GodRenameCountry', countryId, name),

  newWorld: () => call('NewWorld'),
  startGame: (id: string) => call('StartGame', id),
  loadGame: (name: string) => call('LoadGame', name),
  deleteSave: (name: string) => call('DeleteSave', name),
  saveGame: () => call('SaveGame'),
  backToStart: () => call('BackToStart'),
  updateSettings: (autosaveDays: number, showTips: boolean, discordRpc: boolean, aggression: string, eventRate: number, dilemmaRate: number, researchRate: number) =>
    call('UpdateSettings', autosaveDays, showTips, discordRpc, aggression, eventRate, dilemmaRate, researchRate),
  setAutoResearch: (enabled: boolean) => call('SetAutoResearch', enabled),
  setAutoPause: (enabled: boolean) => call('SetAutoPause', enabled),
  setLanguage: (lang: string) => call('SetLanguage', lang),
  setWindowFocus: (active: boolean) => call('SetWindowFocus', active),
  setPlayerGoal: (goal: string) => call('SetPlayerGoal', goal),
  quitApp: () => call('QuitApp'),
  setCountryCount: (count: number) => call('SetCountryCount', count),
  applyNewGamePreset: (id: string) => call('ApplyNewGamePreset', id),
  dismissWelcome: () => call('DismissWelcome'),
  continueAfterVictory: () => call('ContinueAfterVictory'),

  togglePlay: () => call('TogglePlay'),
  setSpeed: (speed: number) => call('SetSpeed', speed),

  selectTile: (q: number, r: number) => call('SelectTile', q, r),
  clearTile: () => call('ClearTile'),
  selectArmy: (id: string) => call('SelectArmy', id),
  clearArmySelection: () => call('ClearArmySelection'),
  orderSelectedArmy: (q: number, r: number) => call('OrderSelectedArmy', q, r),
  orderArmyHome: (id: string) => call('OrderArmyHome', id),
  disbandArmy: (id: string) => call('DisbandArmy', id),
  raiseArmy: () => call('RaiseArmy'),

  holdFair: (q: number, r: number) => call('HoldFair', q, r),
  buildRoad: (q: number, r: number) => call('BuildRoad', q, r),
  setCapital: (q: number, r: number) => call('SetCapital', q, r),
  queueBuilding: (q: number, r: number, id: string) => call('QueueBuilding', q, r, id),
  queueUpgrade: (q: number, r: number, id: string) => call('QueueUpgrade', q, r, id),
  cancelConstruction: (index: number) => call('CancelConstruction', index),
  cancelConstructionAt: (q: number, r: number) => call('CancelConstructionAt', q, r),
  tribeAction: (kind: string, q: number, r: number) => call('TribeAction', kind, q, r),

  diplomacyAction: (kind: string, targetId: string) => call('DiplomacyAction', kind, targetId),
  proposePeace: (otherId: string, term: string) => call('ProposePeace', otherId, term),
  resolveDilemma: (index: number) => call('ResolveDilemma', index),
  chooseIdea: (index: number) => call('ChooseIdea', index),
  resolveAllyCall: (join: boolean) => call('ResolveAllyCall', join),

  setResearch: (techId: string) => call('SetResearch', techId),
  queueResearch: (techId: string) => call('QueueResearch', techId),
  unqueueResearch: (techId: string) => call('UnqueueResearch', techId),
  buy: (goodId: string, amount: number) => call('Buy', goodId, amount),
  sell: (goodId: string, amount: number) => call('Sell', goodId, amount),
  setAutoTrade: (goodId: string, enabled: boolean) => call('SetAutoTrade', goodId, enabled),
  setAutoTradeAll: (enabled: boolean) => call('SetAutoTradeAll', enabled),
  setTaxRate: (rate: string) => call('SetTaxRate', rate),
  startFestival: (id: string) => call('StartFestival', id),
  resolveInvention: (id: string, accept: boolean) => call('ResolveInvention', id, accept),
  startWonder: (q: number, r: number, id: string) => call('StartWonder', q, r, id),
  takeLoan: (amount: number) => call('TakeLoan', amount),
  repayLoan: (amount: number) => call('RepayLoan', amount),
  appointCourtier: (slot: string, courtierId: string) => call('AppointCourtier', slot, courtierId),
  dismissCourtier: (slot: string) => call('DismissCourtier', slot),
  runEspionage: (targetId: string, missionId: string) => call('RunEspionage', targetId, missionId),
  startExpedition: (destId: string) => call('StartExpedition', destId),
  setBattleTactic: (battleId: string, tactic: string) => call('SetBattleTactic', battleId, tactic),
  retreatFromBattle: (battleId: string) => call('RetreatFromBattle', battleId),
  reinforceArmy: (armyId: string) => call('ReinforceArmy', armyId),
  mergeArmies: (armyId: string) => call('MergeArmies', armyId),
  splitArmy: (armyId: string) => call('SplitArmy', armyId),
  voteCouncilProposal: (id: string) => call('VoteCouncilProposal', id),
  dismissCouncilProposal: (id: string) => call('DismissCouncilProposal', id),
  voteCongress: (vote: number) => call('VoteCongress', vote),
  lobbyCongress: () => call('LobbyCongress'),
  chooseCitySpecialty: (q: number, r: number, specialty: string) => call('ChooseCitySpecialty', q, r, specialty),
  startCityBuilding: (q: number, r: number, id: string) => call('StartCityBuilding', q, r, id),
  createTradeRoute: (partnerId: string, goodId: string) => call('CreateTradeRoute', partnerId, goodId),
  cancelTradeRoute: (routeId: string) => call('CancelTradeRoute', routeId),

  enactLaw: (id: string) => call('EnactLaw', id),
  repealLaw: (id: string) => call('RepealLaw', id),
  grantPrivilege: (id: string) => call('GrantPrivilege', id),
  revokePrivilege: (id: string) => call('RevokePrivilege', id),
  changeGovernment: (id: string) => call('ChangeGovernment', id),
};

export function onState(cb: (s: any) => void) {
  if (window.runtime?.EventsOn) {
    window.runtime.EventsOn('state', cb);
  }
}

export function formatNumber(n: number): string {
  const neg = n < 0;
  const s = String(Math.round(Math.abs(n)));
  let out = '';
  for (let i = 0; i < s.length; i++) {
    if (i > 0 && (s.length - i) % 3 === 0) out += ' ';
    out += s[i];
  }
  return (neg ? '−' : '') + out;
}

export function formatCompact(n: number): string {
  if (n >= 1_000_000) return (n / 1_000_000).toFixed(1).replace(/\.0$/, '') + 'M';
  if (n >= 10_000) return Math.floor(n / 1000) + 'k';
  if (n >= 1000) return (n / 1000).toFixed(1).replace(/\.0$/, '') + 'k';
  return String(Math.round(n));
}

export function formatFloat(v: number, digits = 1): string {
  return Number(v).toFixed(digits).replace(/\.0+$/, '');
}

export function hexToRgb(hex: string): [number, number, number] {
  const h = (hex || '').trim();
  if (/^#[0-9a-fA-F]{6}$/.test(h)) {
    return [parseInt(h.slice(1, 3), 16), parseInt(h.slice(3, 5), 16), parseInt(h.slice(5, 7), 16)];
  }
  return [138, 153, 171];
}

export function rgba(hex: string, alpha: number): string {
  const [r, g, b] = hexToRgb(hex);
  return `rgba(${r}, ${g}, ${b}, ${alpha})`;
}

export function mixHex(a: string, b: string, k: number): string {
  const ca = hexToRgb(a);
  const cb = hexToRgb(b);
  const m = ca.map((v, i) => Math.round(v * (1 - k) + cb[i] * k));
  return `#${m.map((v) => v.toString(16).padStart(2, '0')).join('')}`;
}

export function contrastText(hex: string): string {
  const [r, g, b] = hexToRgb(hex);
  const lum = 0.299 * r + 0.587 * g + 0.114 * b;
  return lum < 130 ? '#f4f8fb' : '#0b1220';
}

export function heatColor(t: number): string {
  const clamped = Math.max(0, Math.min(1, t));
  const low: [number, number, number] = [0x1b, 0x3a, 0x5c];
  const mid: [number, number, number] = [0xe0, 0xa2, 0x3a];
  const high: [number, number, number] = [0xe0, 0x5a, 0x5a];
  const [a, b, k] = clamped > 0.5 ? [mid, high, (clamped - 0.5) / 0.5] : [low, mid, clamped / 0.5];
  const m = a.map((v, i) => Math.round(v * (1 - k) + b[i] * k));
  return `#${m.map((v) => v.toString(16).padStart(2, '0')).join('')}`;
}

export const TERRAIN_TITLE: Record<string, string> = {
  plains: 'Равнины', forest: 'Лес', pasture: 'Пастбища', hills: 'Холмы', mountains: 'Горы', sea: 'Море',
};
