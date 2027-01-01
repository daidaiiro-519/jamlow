// Jamlowのウィジェット。データ（data.json）はClaudeが公開する。操作待ちと作業中のアイテムを表示し、押すと、そのアイテムの画面が開く。
const ART = "https://raw.githubusercontent.com/daidaiiro-519/jamlow/6d2bb0bd75c11b5c38a7e08b22631c66e266ed45/plugins/jamlow/skills/jamlow/assets/widget/";
const INK = { light: "#173537", dark: "#EAF5EF" }, SUB = { light: "#425E5B", dark: "#B4CDC4" }, HOT = { light: "#96380B", dark: "#FFB98A" };
const GROUND = { light: "#FFF3DA", dark: "#1B403A" }, HILL = { light: "#8FC7AB", dark: "#3A7C67" }, FAR = { light: "#B9E2D2", dark: "#2B5F53" };
const FULL = { maxWidth: "infinity", maxHeight: "infinity" }, LEFT = { maxWidth: "infinity", frameAlign: "leading", textAlign: "leading" };
const MIN = 60000, HOUR = 60 * MIN, SIX = ["dig", "jam", "mix", "flow", "live", "tune"];
const str = v => (typeof v === "string" ? v.trim() : ""), list = v => (Array.isArray(v) ? v : []);
const t = (s, font, weight, o = {}) => Text(s, { font, weight, color: INK, lineLimit: 1, ...o });
const works = (l, you) => list(l).filter(i => /^[A-Za-z]+(-\d+)?$/.test(str(i?.id))).slice(0, 20)
  .map(i => ({ id: i.id, to: /^[a-z-]+$/.test(str(i.to)) ? i.to : i.id, title: str(i.title), line: str(i.status), who: SIX.includes(i.who) ? i.who : "flow", you }));
// 更新からの時間。1時間までは10分ごと、その後は1時間ごとに変わる。
const since = (at, now) => { const m = Math.max(0, now - at) / MIN; return !at ? "" : m < 10 ? "10分以内" : m < 60 ? Math.floor(m / 10) * 10 + "分前" : m < 1440 ? Math.floor(m / 60) + "時間前" : Math.floor(m / 1440) + "日前"; };
const figure = (who, height, o = {}) => Image(ART + who + ".png", { mode: "fit", media: true, width: Math.round(height * 328 / 312), height, label: "マスコット", ...o });
const wave = (d, fill, height) => Path({ d: [["M", 0, 1], ["L", 0, d[0]], ["C", 0.3, d[1], 0.6, d[2], 1, d[3]], ["L", 1, 1], ["Z"]], fill, maxWidth: "infinity", height });
const hills = height => ZStack({ align: "bottom", ...FULL, frameAlign: "bottom" }, wave([0.35, -0.1, 0.75, 0.2], FAR, height), wave([0.7, 0.45, 0.5, 0.75], HILL, height));
widget = {
  layout: 2, initialState: { at: 0, page: "", wait: 0, you: [], play: [] }, refreshMinutes: 60,
  load(ctx) {
    const d = storage.get("data", null), at = Date.parse(d?.at ?? ""), s = ctx.state;
    s.at = isNaN(at) ? 0 : at; s.page = /^https:\/\/claude\.ai\/[\w/?=&.-]+$/.test(str(d?.page)) ? d.page : "";
    s.you = works(d?.you, true); s.play = works(d?.play, false); s.wait = Number.isInteger(d?.wait) && d.wait >= s.you.length ? d.wait : s.you.length;
  },
  timeline(ctx) {
    const age = ctx.now - ctx.state.at, next = [10, 20, 30, 40, 50, 60, 120, 180].map(m => m * MIN), out = [];
    if (!ctx.state.at) return [];
    for (const a of next) if (a > age && a - age < 3 * HOUR) out.push(ctx.state.at + a);
    for (let h = Math.floor(age / HOUR) + 1; out.length < 8 && h * HOUR - age < 3 * HOUR; h++) if (h > 3) out.push(ctx.state.at + h * HOUR);
    return out.map(at => ({ at, state: {} }));
  },
  render(ctx) {
    const { at, page, wait, you, play } = ctx.state, f = ctx.family, small = f === "small", medium = f === "medium", H = ctx.height, xl = H > 450;
    const open = (to, kid) => (page ? Link(to ? page + "#" + to : page, kid) : kid), ago = ({ font = 13, ...o }) => t(since(at, ctx.now), font, "regular", { color: SUB, ...o });
    const root = { containerBackground: { linear: [GROUND, GROUND] }, tint: INK, color: INK, fullBleed: true, padding: 0, ...FULL };
    const all = [...you, ...play], none = !at || (!wait && (small || medium)) || !all.length;
    if (none) {
      const word = at ? "操作待ちなし" : "未更新", big = small ? 72 : medium ? 84 : xl ? 260 : 190, text = t(word, small ? 15 : medium ? 20 : 28, "bold", { accentable: true });
      return ZStack({ ...root }, hills(small || medium ? 40 : 90), VStack({ ...FULL, padding: { horizontal: 20, top: 16, bottom: small || medium ? 14 : 40 } }, open("", VStack({ ...FULL, spacing: 0 },
        HStack({ ...LEFT, height: 20 }, t("Jamlow", 15, "bold", LEFT), small ? null : ago({ font: 15, fixedSize: true })), Spacer({ minLength: 0 }),
        small ? VStack({ spacing: 2 }, text, figure("rest", big)) : medium ? HStack({ spacing: 24 }, figure("rest", big), text) : VStack({ spacing: 12 }, text, figure("rest", big))))));
    }
    const hot = i => (i.you ? HOT : SUB), head = Header({ height: 32 }, t(small ? wait + "件" : "操作待ち " + wait + "件", small ? 20 : 15, "bold", { accentable: true, ...LEFT }), small ? null : ago({ font: 15, fixedSize: true }));
    if (small) return ZStack({ ...root }, VStack({ ...FULL, padding: { horizontal: 20, top: 16, bottom: 18 }, spacing: 0 }, List({ id: "works", spacing: 0 }, head,
      all.map(i => VStack({ align: "leading", spacing: 2, height: H - 88, ...LEFT, frameAlign: "topLeading" }, open(i.to, t(i.title, 13, "semibold", { lineLimit: 3, height: 54, ...LEFT })), t(i.line, 13, "bold", { color: hot(i), ...LEFT })))), ago({ height: 20, ...LEFT })));
    const foot = medium ? 0 : xl ? 96 : 44, n = medium ? 2 : xl ? 5 : 4, h = Math.floor((H - 16 - 32 - foot - (medium ? 8 : 16)) / n), pic = medium ? 42 : xl ? 60 : 48;
    const row = i => open(i.to, HStack({ spacing: 10, height: h, ...LEFT }, figure(i.who, pic), VStack({ align: "leading", spacing: xl ? 6 : 4, ...LEFT }, t(i.title, xl ? 17 : 13, "semibold", { lineLimit: 2, ...LEFT }), t(i.line, xl ? 17 : 13, "semibold", { color: hot(i), ...LEFT }))));
    return ZStack({ ...root }, foot ? hills(foot) : null, VStack({ ...FULL, padding: { horizontal: 20, top: 16, bottom: foot || 8 }, spacing: 0 }, List({ id: "works", spacing: 0 }, head, all.map(row))));
  },
  // ロック画面は、件数だけを表示する。
  lockScreen: {
    circular: ctx => VStack({ spacing: 0 }, t(ctx.state.at ? String(ctx.state.wait) : "–", 28, "bold", { color: undefined, minScale: 0.6 }), t("操作待ち", 11, "regular", { color: undefined, minScale: 0.6 })),
    rectangular: ctx => VStack({ align: "leading", spacing: 0, ...LEFT }, t("Jamlow", 15, "semibold", { color: undefined }), t(ctx.state.at ? "操作待ち " + ctx.state.wait + "件" : "未更新", 15, "regular", { color: undefined })),
    inline: ctx => Text(ctx.state.at ? "操作待ち " + ctx.state.wait + "件" : "Jamlow"),
  },
};
