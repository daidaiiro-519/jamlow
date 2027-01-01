// Jamlowのウィジェット。セッションの画面のステージに、操作待ちと作業中のアイテムを1件ずつ表示し、チケットを押すと、そのアイテムの画面が開く。データ（data.json）はClaudeが公開する。
const ART = "https://raw.githubusercontent.com/daidaiiro-519/jamlow/bbe080e2d017b2b07b640a8868e1ec6ac496769a/plugins/jamlow/skills/jamlow/assets/widget/";
// 色は画面のステージと同じ（internal/format/tokens.json）。画面に暗い外観はないので、iPhoneが暗い外観でも同じ色で表示する。
const INK = "#173537", SUB = "#425E5B", HOT = "#96380B", SKY = "#FFF3DA", FAR = "#FBD896", NEAR = "#8FC7AB", PEACH = "#FFE2B8", BLANK = SKY, WOOD = "#B96B35", BOARD = "#5B3A2B", GOLD = "#F9B84A", DESK = "#E2C58C", MAIN = "#07594F", OLD = "#90B2A7", COOL = "#D5E6F6", COOL_INK = "#2F6392";
const FULL = { maxWidth: "infinity", maxHeight: "infinity" }, LEFT = { maxWidth: "infinity", frameAlign: "leading", textAlign: "leading" };
const MIN = 60000, HOUR = 60 * MIN, SIX = ["dig", "jam", "mix", "flow", "live", "tune"], col = m => SIX.indexOf(m) % 3, row = m => (SIX.indexOf(m) < 3 ? 0 : 1);
const str = v => (typeof v === "string" ? v.trim() : ""), list = v => (Array.isArray(v) ? v : []), one = v => (SIX.includes(v) ? v : "");
const t = (s, font, weight, o = {}) => Text(s, { font, weight, color: INK, lineLimit: 1, ...o });
const talks = l => list(l).filter(x => one(x?.who) && str(x.say)).slice(-2).map(x => ({ who: x.who, to: one(x.to), say: str(x.say), look: str(x.look) }));
// セリフがまだないアイテムでは、ステータスをそのまま話す。
const SAY = { 採用待ち: "案が、そろいました", 受け入れ待ち: "できたよ。使ってみて！", 操作待ち: "操作を、お願い！", 実装中: "実装、進めてる", 案の作成中: "案を、作成中！", 要望の確認中: "要望を、確認中だ" };
const talked = i => { const l = talks(i.talk); return l.length || !SAY[i.line] ? l : [{ who: i.who, to: "", say: SAY[i.line], look: "" }]; };
const works = (l, you) => list(l).filter(i => /^[A-Za-z]+(-?\d+)?$/.test(str(i?.id))).slice(0, 20)
  .map(i => ({ id: i.id, to: /^[a-z-]+$/.test(str(i.to)) ? i.to : i.id, title: str(i.title), line: str(i.status), who: one(i.who) || "flow", talk: i.talk, you })).map(i => ({ ...i, talk: talked(i) }));
// 休憩中の会話。画面のステージと同じ。
const BREAK = [["jam", "dig", "次の曲、何がいいかな？"], ["dig", "jam", "弦を替えてからね"], ["mix", "jam", "お茶でも、いかがですか？"], ["flow", "live", "バチ、いい音だ"], ["live", "flow", "マイクも、ピカピカ！"], ["tune", "live", "音、合ってるね"]];
// 更新からの時間。1時間までは10分ごと、その後は1時間ごとに変わる。
const since = (at, now) => { const m = Math.max(0, now - at) / MIN; return !at ? "" : m < 10 ? "10分以内" : m < 60 ? Math.floor(m / 10) * 10 + "分前" : m < 1440 ? Math.floor(m / 60) + "時間前" : Math.floor(m / 1440) + "日前"; };
const wave = (d, fill, height) => Path({ d: [["M", 0, 1], ["L", 0, d[0]], ["C", 0.3, d[1], 0.6, d[2], 1, d[3]], ["L", 1, 1], ["Z"]], fill, maxWidth: "infinity", height });
const hills = (far, near) => ZStack({ align: "bottom", ...FULL, frameAlign: "bottom" }, wave([0.14, -0.08, 0.3, 0.02], FAR, far), wave([0.16, -0.06, 0.3, 0.06], NEAR, near));
// 木の看板。
const sign = (kids, o = {}) => HStack({ spacing: 5, height: 28, padding: { horizontal: 10 }, background: BOARD, cornerRadius: 7, border: { color: WOOD, width: 2 }, ...o }, ...kids);
// ライブのチケット。切り取り線（at）の両端に、半円の切り欠きがある。acrossは、横の切り取り線。
const ticket = (w, h, at, across, fill, kid) => {
  const cx = 7 / w, cy = 7 / h, r = 6 / Math.min(w, h), x = at / w, y = at / h, nx = 6 / w, ny = 6 / h, q = (a, b, c, d) => ["Q", a, b, c, d];
  const d = across
    ? [["M", cx, 0], ["L", 1 - cx, 0], q(1, 0, 1, cy), ["L", 1, y - ny], ["A", 1, y, r, 270, 90], ["L", 1, 1 - cy], q(1, 1, 1 - cx, 1), ["L", cx, 1], q(0, 1, 0, 1 - cy), ["L", 0, y + ny], ["A", 0, y, r, 90, -90], ["L", 0, cy], q(0, 0, cx, 0), ["Z"]]
    : [["M", cx, 0], ["L", x - nx, 0], ["A", x, 0, r, 180, 0], ["L", 1 - cx, 0], q(1, 0, 1, cy), ["L", 1, 1 - cy], q(1, 1, 1 - cx, 1), ["L", x + nx, 1], ["A", x, 1, r, 0, -180], ["L", cx, 1], q(0, 1, 0, 1 - cy), ["L", 0, cy], q(0, 0, cx, 0), ["Z"]];
  const cut = across ? [["M", 10 / w, y], ["L", 1 - 10 / w, y]] : [["M", x, 9 / h], ["L", x, 1 - 9 / h]];
  // ホームのチケットと同じく、地は白で、半券だけに色を付ける。
  const stub = across
    ? [["M", nx, y], ["L", 1 - nx, y], ["A", 1, y, r, 180, 90], ["L", 1, 1 - cy], q(1, 1, 1 - cx, 1), ["L", cx, 1], q(0, 1, 0, 1 - cy), ["L", 0, y + ny], ["A", 0, y, r, 90, 0], ["Z"]]
    : [["M", cx, 0], ["L", x - nx, 0], ["A", x, 0, r, 180, 90], ["L", x, 1 - ny], ["A", x, 1, r, -90, -180], ["L", cx, 1], q(0, 1, 0, 1 - cy), ["L", 0, cy], q(0, 0, cx, 0), ["Z"]];
  return ZStack({ align: "topLeading", width: w, height: h }, Path({ d, fill: "#FFFFFF", width: w, height: h }), Path({ d: stub, fill, width: w, height: h }), Path({ d, stroke: WOOD, lineWidth: 1, opacity: 0.45, width: w, height: h }), Path({ d: cut, stroke: WOOD, lineWidth: 2, dash: [4, 4], width: w, height: h }), kid);
};
const face = (who, height) => Image(ART + who + ".png", { mode: "fit", media: true, width: Math.round(height * 312 / 297), height, label: "担当のマスコット" });
// 1体と、名前の看板。312x380の絵の、足もとは上から75%、看板は83%から。
const TALL = 380 / 312, figure = (who, look, w) => Image(ART + who + "-" + look + ".png", { mode: "fit", media: true, width: w, height: Math.round(w * TALL), label: "マスコット" });
// 様子は、画面のステージと同じルールで決める。話す2体は向き合う。
const looks = (i, rest) => m => {
  const now = i.talk.at(-1), goes = !i.you, mine = now?.who === m;
  if (rest && !mine) return "rest";
  const look = rest ? "hold" : mine ? (now.look === "sad" ? "sad" : goes || now.look === "joy" ? "play" : "hold") : i.who === m ? (goes ? "play" : "hold") : i.talk.some(x => x.who === m || x.to === m) ? "hold" : "watch";
  const other = now && (mine ? now.to : now.to === m ? now.who : "");
  return look === "watch" ? look : look + (other && col(other) < col(m) ? "-l" : "");
};
// 吹き出し。しっぽは、話す子を指す。前のセリフは薄い枠で表示する。
const cloud = (x, now, l) => [x.look === "sad" ? COOL_INK : now ? MAIN : OLD, edge => t(x.say, 13, "bold", { color: now ? INK : SUB, lineLimit: l, textAlign: "center", padding: { horizontal: 9, vertical: 4 }, background: x.look === "sad" ? COOL : "#FFFFFF", cornerRadius: 12, border: { color: edge, width: 2 } })];
const beside = (x, width, left) => {
  const [edge, text] = cloud(x, true, 4), tail = Path({ d: [["M", 1, 0], ["L", 0, 0.5], ["L", 1, 1], ["Z"]], fill: edge, width: 8, height: 12, ...(left ? { rotation: 180 } : {}) });
  return HStack({ spacing: -2, width, frameAlign: left ? "trailing" : "leading" }, left ? null : tail, text(edge), left ? tail : null);
};
const bubble = (x, now, side, width, tail) => {
  const [edge, text] = cloud(x, now, 2);
  return VStack({ align: side, spacing: -2, ...(width ? { width } : {}) },
    text(edge),
    Path({ d: [["M", 0, 0], ["L", 0.5, 1], ["L", 1, 0], ["Z"]], fill: edge, width: 12, height: 8, margin: { horizontal: tail } }));
};
const SIDE = ["leading", "center", "trailing"];
// ステージの1列。板の上に、3体が並ぶ。
const deck = (r, i, look, W, w, zone) => {
  const h = Math.round(w * TALL), cell = W / 3, now = i.talk.at(-1), said = i.talk.filter((x, n) => row(x.who) === r && (n === i.talk.length - 1 || x.who !== now.who)).sort((a, b) => col(a.who) - col(b.who)), two = said.length > 1;
  return ZStack({ align: "bottom", width: W, height: h + zone },
    VStack({ spacing: 0, width: W, height: h + zone, frameAlign: "bottom", padding: { bottom: Math.round(h * 0.2) } }, Rectangle({ fill: DESK, width: W, height: Math.round(h * 0.09) }), Rectangle({ fill: WOOD, width: W, height: 3 })),
    now && row(now.who) === r ? HStack({ spacing: 0, width: W, height: h + zone, frameAlign: "topLeading", padding: { leading: cell * col(now.who) } }, Path({ d: [["M", 0.5, 0], ["L", 0.95, 1], ["L", 0.05, 1], ["Z"]], fill: GOLD, opacity: 0.42, width: cell, height: zone + h * 0.76 })) : null,
    HStack({ spacing: 0, width: W, height: h }, ...SIX.slice(r * 3, r * 3 + 3).map(m => HStack({ width: cell, height: h }, figure(m, look(m), w)))),
    said.length ? VStack({ width: W, height: h + zone, spacing: 0 }, HStack({ align: "bottom", spacing: 8, width: W, height: zone, frameAlign: two ? "center" : SIDE[col(said[0].who)] },
      ...said.map((x, n) => bubble(x, x === now, two && col(x.who) === 1 ? SIDE[n ? 0 : 2] : SIDE[col(x.who)], two ? W / 2 - 4 : 0, col(x.who) === 1 ? (two ? 10 : 0) : cell / 2 - 6))), Spacer({ minLength: 0 })) : null);
};
widget = {
  layout: 2, initialState: { at: 0, page: "", wait: 0, you: [], play: [], n: {} }, refreshMinutes: 60,
  load(ctx) {
    const d = storage.get("data", null), at = Date.parse(d?.at ?? ""), s = ctx.state;
    s.at = isNaN(at) ? 0 : at; s.page = /^https:\/\/claude\.ai\/[\w/?=&.-]+$/.test(str(d?.page)) ? d.page : "";
    s.you = works(d?.you, true); s.play = works(d?.play, false); s.wait = Number.isInteger(d?.wait) && d.wait >= s.you.length ? d.wait : s.you.length; s.n = {};
  },
  actions: {
    turn(ctx) { const s = ctx.state; s.n = { ...s.n, [ctx.family]: (s.n?.[ctx.family] ?? 0) + 1 }; },
  },
  timeline(ctx) {
    const age = ctx.now - ctx.state.at, next = [10, 20, 30, 40, 50, 60, 120, 180].map(m => m * MIN), out = [];
    if (!ctx.state.at) return [];
    for (const a of next) if (a > age && a - age < 3 * HOUR) out.push(ctx.state.at + a);
    for (let h = Math.floor(age / HOUR) + 1; out.length < 8 && h * HOUR - age < 3 * HOUR; h++) if (h > 3) out.push(ctx.state.at + h * HOUR);
    return out.map(at => ({ at, state: {} }));
  },
  render(ctx) {
    const { at, page, wait, you, play } = ctx.state, f = ctx.family, small = f === "small", medium = f === "medium", big = !small && !medium, H = ctx.height, W = ctx.width - 32, xl = H > 450;
    const open = (to, kid) => (page ? Link(to ? page + "#" + to : page, kid) : kid), ago = ({ font = 15, ...o } = {}) => t(since(at, ctx.now), font, "regular", o);
    const all = [...you, ...play], none = !at || (!wait && !big) || !all.length, turns = ctx.state.n?.[f] ?? 0, n = turns % Math.max(1, all.length), word = at ? "操作待ちなし" : "未更新";
    const pause = BREAK[(Math.floor(ctx.now / HOUR) + turns) % 6], i = none ? { who: "", talk: at ? [{ who: pause[0], to: pause[1], say: pause[2], look: "" }] : [], you: true } : all[n], look = looks(i, none);
    // ステージを押すと、画面に移動せずに、次のアイテムか休憩中の会話を表示する。画面が開くのは、看板とチケットだけ。
    const next = (kid, o) => (at ? Button({ action: "turn", style: "plain", ...o }, kid) : kid);
    const gold = (s, font) => t(s, font, "bold", { color: GOLD, accentable: true });
    const head = HStack({ spacing: 6, height: 32, width: W }, open("", none || !wait ? sign([gold(word, 15)], { height: 32 }) : sign([small ? null : t("操作待ち", 15, "bold", { color: SKY }), gold(wait + "件", small ? 17 : 15)], { height: 32 })), ...(small || !at ? [Spacer({ minLength: 0 })] : [next(ago({ height: 32, maxWidth: "infinity", frameAlign: "trailing" }))]),
      !none && all.length > 1 ? Button({ action: "turn", style: "plain", width: 36, height: 32 }, Icon("caret-right", { font: 20, weight: "bold", color: MAIN, label: "次のアイテム" })) : null);
    const line = (x, font) => t(x.line, font, "bold", { color: x.you ? HOT : SUB, ...LEFT }), name = (x, font, l) => t(x.title, font, "semibold", { lineLimit: l, ...LEFT });
    const slip = (x, w, h, font) => open(x.to, ticket(w, h, h - 4, false, x.you ? PEACH : BLANK, HStack({ spacing: 0, width: w, height: h }, VStack({ width: h - 4, height: h }, face(x.who, h - 18)), VStack({ align: "leading", spacing: 3, padding: { leading: 12, trailing: 10 }, ...LEFT }, name(x, font, 2), line(x, font)))));
    const tall = (x, w, h) => open(x.to, ticket(w, h, h - 42, true, x.you ? PEACH : BLANK, VStack({ align: "leading", spacing: 0, width: w, height: h, padding: { leading: 8, trailing: 4 } }, VStack({ height: h - 42, ...LEFT }, name(x, 13, 3)),
      HStack({ spacing: 3, height: 42, ...LEFT }, small ? face(x.who, 32) : null, VStack({ align: "leading", spacing: 3, ...LEFT }, line(x, 13), small ? ago({ font: 13, color: SUB, ...LEFT }) : null)))));
    const body = H - 14 - 32 - 14;
    let show;
    if (big) {
      const tickets = none ? [] : xl ? [i, all[(n + 1) % all.length]].slice(0, Math.min(2, all.length)) : [i], th = xl ? 70 : 62, left = body - 6 - tickets.length * (th + 6), zones = [0, 1].map(r => (i.talk.some(x => row(x.who) === r) ? 46 : 8));
      const w = Math.min(W / 3 - 4, Math.floor((left - zones[0] - zones[1]) / 2 / TALL)), spare = Math.max(0, Math.floor((left - zones[0] - zones[1] - 2 * Math.round(w * TALL)) / 2));
      const stage = VStack({ spacing: Math.min(spare, 24), width: W, height: left }, deck(0, i, look, W, w, zones[0]), deck(1, i, look, W, w, zones[1]));
      show = VStack({ spacing: 6, width: W, height: body - 6 }, next(stage), ...tickets.map(x => slip(x, W, th, xl ? 15 : 13)));
    } else if (small && !none) show = tall(i, W, body - 4);
    else {
      // 中は、話している1体とセリフ、チケット1枚。操作待ちがないときは、休憩中の2体（小は1体）。
      const now = i.talk.at(-1), h = body - 4, w = Math.floor(h / TALL), room = none ? W : W - 138, one = small ? now?.to || "live" : now?.who || i.who || "live", two = none && !small && now?.to;
      const cast = two ? [figure(one, look(one).replace("-l", ""), w), beside(now, 120, false), figure(two, look(two), w)] : [figure(one, look(one).replace("-l", ""), w), now && !small ? beside(now, room - w + 2, false) : null];
      const stage = ZStack({ align: "bottom", width: room, height: h }, VStack({ spacing: 0, width: room, height: h, frameAlign: "bottom", padding: { bottom: Math.round(h * 0.2) } }, Rectangle({ fill: DESK, width: room, height: Math.round(h * 0.09) }), Rectangle({ fill: WOOD, width: room, height: 3 })), HStack({ spacing: -2, height: h }, ...cast));
      show = none ? next(stage) : HStack({ spacing: 8, width: W, height: h }, next(stage), tall(i, 130, h));
    }
    return ZStack({ containerBackground: { linear: [SKY, SKY] }, tint: MAIN, color: INK, fullBleed: true, padding: 0, ...FULL }, hills(H * 0.66, H * 0.4), VStack({ ...FULL, spacing: 4, padding: { horizontal: 16, top: 14, bottom: 14 } }, head, show));
  },
  // ロック画面は、件数だけを表示する。
  lockScreen: {
    circular: ctx => VStack({ spacing: 0 }, t(ctx.state.at ? String(ctx.state.wait) : "–", 28, "bold", { color: undefined, minScale: 0.6 }), t("操作待ち", 11, "regular", { color: undefined, minScale: 0.6 })),
    rectangular: ctx => VStack({ align: "leading", spacing: 0, ...LEFT }, t("Jamlow", 15, "semibold", { color: undefined }), t(ctx.state.at ? "操作待ち " + ctx.state.wait + "件" : "未更新", 15, "regular", { color: undefined })),
    inline: ctx => Text(ctx.state.at ? "操作待ち " + ctx.state.wait + "件" : "Jamlow"),
  },
};
