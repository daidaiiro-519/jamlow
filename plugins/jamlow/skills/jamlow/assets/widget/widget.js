// Jamlowのウィジェット。セッションの画面のステージに、操作待ちと作業中のアイテムを1件ずつ表示し、チケットを押すと、そのアイテムの画面が開く。データ（data.json）はClaudeが公開する。
const ART = "https://raw.githubusercontent.com/daidaiiro-519/jamlow/bbe080e2d017b2b07b640a8868e1ec6ac496769a/plugins/jamlow/skills/jamlow/assets/widget/";
// プロダクトが2つ以上あるときの、選べるプロダクト名。Claudeが公開するときに書く。
const PRODUCTS = [];
const EVERY = "すべてのプロダクト", MANY = PRODUCTS.length > 1, chosen = ctx => (MANY ? ctx.settings?.option ?? PRODUCTS[0] : "");
// 色は画面のステージと同じ（internal/format/tokens.json）。画面に暗い外観はないので、iPhoneが暗い外観でも同じ色で表示する。
const INK = "#173537", SUB = "#425E5B", HOT = "#96380B", SKY = "#FFF3DA", FAR = "#FBD896", NEAR = "#8FC7AB", PEACH = "#FFE2B8", BLANK = SKY, WOOD = "#B96B35", BOARD = "#5B3A2B", GOLD = "#F9B84A", DESK = "#E2C58C", MAIN = "#07594F", OLD = "#90B2A7", COOL = "#D5E6F6", COOL_INK = "#2F6392";
const FULL = { maxWidth: "infinity", maxHeight: "infinity" }, LEFT = { maxWidth: "infinity", frameAlign: "leading", textAlign: "leading" };
const MIN = 60000, HOUR = 60 * MIN, SIX = ["dig", "jam", "mix", "flow", "live", "tune"], col = m => SIX.indexOf(m) % 3, row = m => (SIX.indexOf(m) < 3 ? 0 : 1);
const str = v => (typeof v === "string" ? v.trim() : ""), list = v => (Array.isArray(v) ? v : []), one = v => (SIX.includes(v) ? v : "");
const t = (s, font, weight, o = {}) => Text(s, { font, weight, color: INK, lineLimit: 1, ...o });
const talks = l => list(l).filter(x => one(x?.who) && str(x.say)).slice(-2).map(x => ({ who: x.who, to: one(x.to), say: str(x.say), look: str(x.look) }));
// セリフがまだないアイテムでは、ステータスをそのまま話す。
const SAY = { "採用・操作待ち": "案が、そろいました", "受け入れ・操作待ち": "できたよ。使ってみて！", 操作待ち: "操作を、お願い！", "案の作成・操作待ち": "操作を、お願い！", "実装・操作待ち": "操作を、お願い！", "実装・作業中": "実装、進めてる", "案の作成・作業中": "案を、作成中！" };
const talked = i => { const l = talks(i.talk); return l.length || !SAY[i.line] ? l : [{ who: i.who, to: "", say: SAY[i.line], look: "" }]; };
const works = (l, you, from) => list(l).filter(i => /^[A-Za-z]+(-?\d+)?$/.test(str(i?.id))).slice(0, 20)
  .map(i => ({ id: i.id, to: /^[a-z-]+$/.test(str(i.to)) ? i.to : i.id, title: str(i.title), line: str(i.status), turns: Number.isFinite(i.turns) ? i.turns : 0, then: str(i.then), who: one(i.who) || "flow", talk: i.talk, you, ...from }));
// 更新がないまま予定を過ぎたアイテムは、状況の名前が変わる。変わる時刻と名前は、公開するデータに書いてある。
const current = (l, now) => l.map(i => { const line = i.turns && i.then && now >= i.turns ? i.then : i.line; return { ...i, line, goes: !i.you && line.endsWith("作業中"), talk: talked({ ...i, line }) }; });
const link = v => (/^https:\/\/claude\.ai\/[\w/?=&.-]+$/.test(str(v)) ? v : "");
const product = d => {
  const at = Date.parse(d?.at ?? ""), p = { name: str(d?.name), page: link(d?.page), at: isNaN(at) ? 0 : at }, you = works(d?.you, true, p);
  return { ...p, you, play: works(d?.play, false, p), wait: Number.isInteger(d?.wait) && d.wait >= you.length ? d.wait : you.length };
};
// 選んだプロダクト。「すべてのプロダクト」は、操作待ちを全部のプロダクトからまとめる。
const seen = ctx => {
  const all = list(ctx.state.all).map(p => ({ ...p, you: current(p.you, ctx.now), play: current(p.play, ctx.now) })), pick = chosen(ctx), none = { name: pick, page: "", at: 0, you: [], play: [], wait: 0 };
  if (pick !== EVERY) return (MANY ? all.find(p => p.name === pick) : all[0]) ?? none;
  return { ...none, at: Math.max(0, ...all.map(p => p.at)), you: all.flatMap(p => p.you), play: all.flatMap(p => p.play), wait: all.reduce((n, p) => n + p.wait, 0) };
};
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
// 17文字以上のセリフは、幅がいる。同じ列の2体が話すときは、横に並べずに、上下に並べる。
const long = x => [...(x?.say ?? "")].length > 16, piled = i => i.talk.length > 1 && i.talk.some(long) && row(i.talk[0].who) === row(i.talk[1].who);
// 様子は、画面のステージと同じルールで決める。話す2体は向き合う。
const looks = (i, rest) => m => {
  const now = i.talk.at(-1), goes = i.goes, mine = now?.who === m;
  if (rest && !mine) return "rest";
  const look = rest ? "hold" : mine ? (now.look === "sad" ? "sad" : goes || now.look === "joy" ? "play" : "hold") : i.who === m ? (goes ? "play" : "hold") : i.talk.some(x => x.who === m || x.to === m) ? "hold" : "watch";
  const other = now && (mine ? now.to : now.to === m ? now.who : "");
  return look === "watch" ? look : look + (other && col(other) < col(m) ? "-l" : "");
};
// 吹き出し。しっぽは、話す子を指す。前のセリフは薄い枠で表示する。
const cloud = (x, now, l, font = 13) => [x.look === "sad" ? COOL_INK : now ? MAIN : OLD, edge => t(x.say, font, "bold", { color: now ? INK : SUB, lineLimit: l, textAlign: "center", padding: { horizontal: 9, vertical: 4 }, background: x.look === "sad" ? COOL : "#FFFFFF", cornerRadius: 12, border: { color: edge, width: 2 } })];
const beside = (x, width, left) => {
  const [edge, text] = cloud(x, true, 5, long(x) ? 12 : 13), tail = Path({ d: [["M", 1, 0], ["L", 0, 0.5], ["L", 1, 1], ["Z"]], fill: edge, width: 8, height: 12, ...(left ? { rotation: 180 } : {}) });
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
  const h = Math.round(w * TALL), cell = W / 3, now = i.talk.at(-1), said = i.talk.filter((x, n) => row(x.who) === r && (n === i.talk.length - 1 || x.who !== now.who)).sort((a, b) => col(a.who) - col(b.who)), pile = said.length > 1 && piled(i), two = said.length > 1 && !pile;
  return ZStack({ align: "bottom", width: W, height: h + zone },
    VStack({ spacing: 0, width: W, height: h + zone, frameAlign: "bottom", padding: { bottom: Math.round(h * 0.2) } }, Rectangle({ fill: DESK, width: W, height: Math.round(h * 0.09) }), Rectangle({ fill: WOOD, width: W, height: 3 })),
    now && row(now.who) === r ? HStack({ spacing: 0, width: W, height: h + zone, frameAlign: "topLeading", padding: { leading: cell * col(now.who) } }, Path({ d: [["M", 0.5, 0], ["L", 0.95, 1], ["L", 0.05, 1], ["Z"]], fill: GOLD, opacity: 0.42, width: cell, height: zone + h * 0.76 })) : null,
    HStack({ spacing: 0, width: W, height: h }, ...SIX.slice(r * 3, r * 3 + 3).map(m => HStack({ width: cell, height: h }, figure(m, look(m), w)))),
    pile ? VStack({ width: W, height: h + zone, spacing: 2 }, VStack({ width: W, height: zone - 50, align: SIDE[col(i.talk[0].who)], frameAlign: ["bottomLeading", "bottom", "bottomTrailing"][col(i.talk[0].who)] }, cloud(i.talk[0], false, 2)[1](OLD)), VStack({ width: W, height: 48, frameAlign: ["bottomLeading", "bottom", "bottomTrailing"][col(now.who)] }, bubble(now, true, SIDE[col(now.who)], 0, col(now.who) === 1 ? 0 : cell / 2 - 6)), Spacer({ minLength: 0 }))
      : said.length ? VStack({ width: W, height: h + zone, spacing: 0 }, HStack({ align: "bottom", spacing: 8, width: W, height: zone, frameAlign: two ? "center" : SIDE[col(said[0].who)] },
      ...said.map((x, n) => bubble(x, x === now, two && col(x.who) === 1 ? SIDE[n ? 0 : 2] : SIDE[col(x.who)], two ? W / 2 - 4 : 0, col(x.who) === 1 ? (two ? 10 : 0) : cell / 2 - 6))), Spacer({ minLength: 0 })) : null);
};
widget = {
  layout: 2, initialState: { all: [], n: {} }, refreshMinutes: 60,
  settings: MANY ? { option: { title: "表示するプロダクト", type: "list", choices: [...PRODUCTS, EVERY], default: PRODUCTS[0] } } : {},
  load(ctx) {
    const d = storage.get("data", null);
    ctx.state.all = (Array.isArray(d?.products) ? d.products : d ? [d] : []).slice(0, 20).map(product); ctx.state.n = {};
  },
  actions: {
    turn(ctx) { const s = ctx.state, key = ctx.family + chosen(ctx); s.n = { ...s.n, [key]: (s.n?.[key] ?? 0) + 1 }; },
  },
  timeline(ctx) {
    const out = new Set();
    for (const { at } of MANY && chosen(ctx) === EVERY ? list(ctx.state.all) : [seen(ctx)]) {
      const age = ctx.now - at;
      if (!at) continue;
      for (const m of [10, 20, 30, 40, 50, 60, 120, 180]) if (m * MIN > age && m * MIN - age < 3 * HOUR) out.add(at + m * MIN);
      for (let h = Math.max(4, Math.floor(age / HOUR) + 1); h * HOUR - age < 3 * HOUR; h++) out.add(at + h * HOUR);
    }
    for (const { you, play } of list(ctx.state.all)) for (const { turns } of [...you, ...play]) if (turns > ctx.now && turns - ctx.now < 3 * HOUR) out.add(turns);
    return [...out].sort((a, b) => a - b).slice(0, 24).map(at => ({ at, state: {} }));
  },
  render(ctx) {
    const { name: called, at, page, wait, you, play } = seen(ctx), every = MANY && called === EVERY, f = ctx.family, small = f === "small", medium = f === "medium", big = !small && !medium, H = ctx.height, W = ctx.width - 32, xl = H > 450;
    const open = (x, kid, to = x?.page || page) => (to ? Link(x?.to ? to + "#" + x.to : to, kid) : kid), ago = ({ font = 15, when = at, ...o } = {}) => t(since(when, ctx.now), font, "regular", o);
    // 中は、セリフを1つずつ表示する。押すと、起きたことの次に返事、その次に次のアイテムに進む。
    const all = medium ? [...you, ...play].flatMap(x => (x.talk.length > 1 ? [{ ...x, talk: x.talk.slice(0, 1) }, x] : [x])) : [...you, ...play], none = !at || (!wait && !big) || !all.length, turns = ctx.state.n?.[f + chosen(ctx)] ?? 0, n = turns % Math.max(1, all.length), word = at ? "操作待ちなし" : "未更新";
    const pause = BREAK[(Math.floor(ctx.now / HOUR) + turns) % 6], i = none ? { who: "", talk: at ? [{ who: pause[0], to: pause[1], say: pause[2], look: "" }] : [], you: true } : all[n], look = looks(i, none);
    // ステージを押すと、画面に移動せずに、返事、次のアイテム、休憩中の会話のどれかを表示する。画面が開くのは、看板とチケットだけ。
    const next = kid => (at ? Button({ action: "turn", style: "plain" }, kid) : kid);
    const gold = (s, font) => t(s, font, "bold", { color: GOLD, accentable: true });
    // プロダクト名と操作待ちの件数の看板。押すと、そのプロダクトの画面が開く。
    const board = (p, font, unit, o) => open(p, sign([t(p.name, font, "bold", { color: SKY, minScale: 0.7 }), t(p.at ? p.wait + unit : "未更新", font, "bold", { color: p.wait ? GOLD : SKY, accentable: true, fixedSize: true })], o));
    const wide = (p, font) => [...p.name + (p.at ? p.wait : "未更新")].reduce((n, c) => n + (c < "\u0080" ? 0.58 : 1.02) * font, 25);
    const first = every && all[n] ? all[n].name : "", whole = list(ctx.state.all), turned = whole.length > 4 ? n % whole.length : 0;
    // 多いときは、矢印を押すごとに順番を回して、どのプロダクトも表示する。
    const goods = every ? [...whole.slice(turned), ...whole.slice(0, turned)].sort((a, b) => (b.name === first) - (a.name === first) || (turned ? 0 : (b.wait > 0) - (a.wait > 0))) : [];
    // 看板を、幅に入る分だけ並べる。入らないプロダクトの数は、最後に書く。
    const boards = (rows, width) => {
      const out = [[]]; let x = 0, k = 0;
      for (; k < goods.length; k++) {
        const w = Math.min(width, wide(goods[k], 13)), rest = out.length === rows && k < goods.length - 1 ? 44 : 0;
        if (x && x + w + rest > width) { if (out.length === rows) break; out.push([]); x = 0; }
        out.at(-1).push(board(goods[k], 13, "", { height: 32, padding: { horizontal: 8 } })); x += w + 8;
      }
      if (k < goods.length) out.at(-1).push(t("+" + (goods.length - k), 13, "bold", { color: SUB }));
      return out.map(l => HStack({ spacing: 8, height: 32, ...LEFT }, ...l));
    };
    const more = !none && all.length > 1, total = open(null, none || !wait ? sign([gold(word, 15)], { height: 32 }) : sign([small ? null : t("操作待ち", 15, "bold", { color: SKY }), gold(wait + "件", small ? 17 : 15)], { height: 32 }));
    const lead = every && medium ? boards(1, W - (more ? 44 : 0))[0] : !MANY || every ? total : small && !none ? open(null, sign([gold(wait + "件", 17)], { height: 32 })) : small ? open(null, sign([at ? t(called, 13, "bold", { color: SKY, minScale: 0.7 }) : gold(word, 15)], { height: 32 })) : board({ name: called, page, wait, at }, 15, "件", { height: 32 });
    const head = HStack({ spacing: 6, height: 32, width: W }, lead, ...(every && medium ? [] : small || (MANY && medium) || !at ? [Spacer({ minLength: 0 })] : MANY && !every ? [Spacer({ minLength: 0 }), ago()] : [next(ago({ ...(every && !none ? { when: i.at } : {}), height: 32, maxWidth: "infinity", frameAlign: "trailing" }))]),
      more ? Button({ action: "turn", style: "plain", width: 36, height: 32 }, Icon("caret-right", { font: 20, weight: "bold", color: MAIN, label: "次へ" })) : null);
    const line = (x, font) => t(x.line, font, "bold", { minScale: 0.7, color: x.you ? HOT : SUB, ...LEFT }), name = (x, font, l) => t(x.title, font, "semibold", { lineLimit: l, ...LEFT });
    const slip = (x, w, h, font) => open(x, ticket(w, h, h - 4, false, x.you ? PEACH : BLANK, HStack({ spacing: 0, width: w, height: h }, VStack({ width: h - 4, height: h }, face(x.who, h - 18)), VStack({ align: "leading", spacing: 3, padding: { leading: 12, trailing: 10 }, ...LEFT }, name(x, font, 2), every ? HStack({ spacing: 6, ...LEFT }, t(x.line, font, "bold", { color: x.you ? HOT : SUB, fixedSize: true }), t(x.name, font, "regular", { color: SUB, ...LEFT })) : line(x, font)))));
    // 段階と動きは、小さいサイズでは2行に分ける。縮めると読めないため。
    const low = small ? 50 : 42, tall = (x, w, h) => open(x, ticket(w, h, h - low, true, x.you ? PEACH : BLANK, VStack({ align: "leading", spacing: 0, width: w, height: h, padding: { leading: 8, trailing: 4 } }, VStack({ height: h - low, ...LEFT }, name(x, 13, 3)),
      HStack({ spacing: 3, height: low, ...LEFT }, small && !MANY ? face(x.who, 32) : null, VStack({ align: "leading", spacing: small ? 0 : 3, ...LEFT }, small ? t(x.line.replace("・", "・\n"), 13, "bold", { color: x.you ? HOT : SUB, lineLimit: 2, ...LEFT }) : line(x, 13), every || (MANY && small) ? t(x.name, 13, "regular", { color: SUB, minScale: 0.7, ...LEFT }) : small || MANY ? ago({ font: 13, color: SUB, ...LEFT }) : null)))));
    const body = H - 14 - 32 - 14;
    let show;
    if (big) {
      const shown = every ? boards(xl ? 3 : 2, W) : [], room = shown.length * 38;
      const tickets = none ? [] : xl ? [i, all[(n + 1) % all.length]].slice(0, Math.min(2, all.length)) : [i], th = xl ? 70 : 62, left = body - 6 - room - tickets.length * (th + 6), rows = left < 170 ? [row(i.talk.at(-1)?.who || i.who || "live")] : [0, 1], zones = rows.map(r => (i.talk.some(x => row(x.who) === r) ? (piled(i) ? 94 : 46) : 8));
      const sum = zones.reduce((a, b) => a + b, 0), w = Math.min(W / 3 - 4, Math.floor((left - sum) / rows.length / TALL)), spare = Math.max(0, Math.floor((left - sum - rows.length * Math.round(w * TALL)) / 2));
      const stage = VStack({ spacing: Math.min(spare, 24), width: W, height: left }, ...rows.map((r, k) => deck(r, i, look, W, w, zones[k])));
      show = VStack({ spacing: 6, width: W, height: body - 6 }, ...shown, next(stage), ...tickets.map(x => slip(x, W, th, xl ? 15 : 13)));
    } else if (small && !none) show = tall(i, W, body - 4);
    else {
      // 中は、話している1体とセリフ、チケット1枚。操作待ちがないときは、休憩中の2体（小は1体）。
      const blank = MANY && small && !at, now = i.talk.at(-1), h = body - (blank ? 24 : 4), w = long(now) && !none ? 62 : Math.floor(h / TALL), room = none ? W : W - 138, one = small ? now?.to || "live" : now?.who || i.who || "live", two = none && !small && now?.to;
      const cast = two ? [figure(one, look(one).replace("-l", ""), w), beside(now, 120, false), figure(two, look(two), w)] : [figure(one, look(one).replace("-l", ""), w), now && !small ? beside(now, room - w + 2, false) : null];
      const stage = ZStack({ align: "bottom", width: room, height: h }, VStack({ spacing: 0, width: room, height: h, frameAlign: "bottom", padding: { bottom: Math.round(h * 0.2) } }, Rectangle({ fill: DESK, width: room, height: Math.round(h * 0.09) }), Rectangle({ fill: WOOD, width: room, height: 3 })), HStack({ spacing: -2, height: h }, ...cast));
      show = blank ? open(null, VStack({ spacing: 4, width: W }, t(called, 13, "semibold", { minScale: 0.7, width: W, height: 16 }), stage)) : none ? next(stage) : HStack({ spacing: 8, width: W, height: h }, next(stage), tall(i, 130, h));
    }
    return ZStack({ containerBackground: { linear: [SKY, SKY] }, tint: MAIN, color: INK, fullBleed: true, padding: 0, ...FULL }, hills(H * 0.66, H * 0.4), VStack({ ...FULL, spacing: 4, padding: { horizontal: 16, top: 14, bottom: 14 } }, head, show));
  },
  // ロック画面は、件数だけを表示する。
  lockScreen: {
    circular: ctx => { const { at, wait } = seen(ctx); return VStack({ spacing: 0 }, t(at ? String(wait) : "–", 28, "bold", { color: undefined, minScale: 0.6 }), t("操作待ち", 11, "regular", { color: undefined, minScale: 0.6 })); },
    rectangular: ctx => { const { name, at, wait } = seen(ctx); return VStack({ align: "leading", spacing: 0, ...LEFT }, t(MANY ? name : "Jamlow", 15, "semibold", { color: undefined, minScale: 0.7 }), t(at ? "操作待ち " + wait + "件" : "未更新", 15, "regular", { color: undefined })); },
    inline: ctx => { const { name, at, wait } = seen(ctx); return Text((MANY && name !== EVERY ? name + " " : "") + (at ? (MANY && name !== EVERY ? "" : "操作待ち ") + wait + "件" : MANY ? "未更新" : "Jamlow")); },
  },
};
