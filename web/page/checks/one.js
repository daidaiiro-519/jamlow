// Where a work stands is decided in one place, internal/rules/situation.go, how far a condition of a goal has got in reach.go, and what became of a wish in wish.go. This names every line of the page, the widget and the Go around them that works one of these out once more. one.js [folder of the repository]
const fs=require('fs'),path=require('path'),root=path.resolve(process.argv[2]??path.join(__dirname,'../../..')),read=f=>fs.readFileSync(path.join(root,f),'utf8')
const names=[...read('web/page/src/statuses.ts').matchAll(/\{act:'\w+',name:'([^']+)'/g)].map(m=>m[1]),any=names.join('|')
// What the page shows itself stays allowed: the glossary, the names, and the forms the stored data is made from.
const OWN=/^web\/page\/src\/(statuses|terms|words|format[\w-]*)\.ts$/
const RULES=[
 ['動きの名前を、画面で決めている',new RegExp(`(['"\`])(?:[^'"\`\\n]{0,12}・)?(?:${any})\\1`),f=>!f.endsWith('widget.js')],
 ['保存された作業の状況（更新の時刻、待つ物）を、直接読んでいる',/[\w\])!?]\.(?:beat|wait)\b(?!\s*[{,:])/,f=>!f.endsWith('widget.js')],
 ['保存された段階を、直接比べている',/\.(?:state\s*[!=]==?\s*['"](?:working|check|open|redo)['"]|st\??\.step\b|step\s*[!=]==?\s*\d)/,()=>true],
 ['更新がない時間を、画面で判定している',/\b(?:600000|6e5|10\s*\*\s*(?:60000|60\s*\*\s*1000|MIN|6e4))\b/,()=>true],
 ['達成条件か要望の状態の名前を、画面で決めている',/(['"`])(?:途中|整理中|対応なし)\1/,()=>true],
 ['調査の結果（達成の度合い、残り）から、達成状況を画面で判定している',/\b(?:now|n)!?\??\.(?:level\b|left\b(?!\.length\}))(?<!#each n\.left)/,f=>!f.endsWith('widget.js')],
 ['達成条件のアイテムを、画面で数えている',/\bc(?:ond)?\.items\s*(?:\?\?\s*\[\]\))?\??\./,()=>true],
 ['要望のアイテムの段階から、要望の結果を画面で判定している',/\bw(?:ish)?\.(?:is\.turn\b|items\b.*\.stage\b)/,()=>true],
 ['要望の結果を、画面で判定している',/\bw(?:ish)?\.(?:(?:done|off|issue!?\??\.what)\s*(?:\?(?![.?])|[!=]==?|&&|\|\|)|note\s*\?(?![.?]))/,()=>true]]
// The form of a stored work is looked at once, and its data is handed to the rules once, and so is a survey. What was taken back is no word of the person's. An accepted item stays in the session for ten minutes.
const KNOWN=[['web/page/src/stage.ts','for(const w of wishes)if(!w.off&&'],['web/page/src/rules.ts','const reachOf='],['web/page/src/doing.ts','export const doingOk='],['web/page/src/stage.ts','export const RECENT=']]
const walk=(d,ok)=>fs.existsSync(path.join(root,d))?fs.readdirSync(path.join(root,d),{withFileTypes:true}).flatMap(e=>e.isDirectory()?walk(d+'/'+e.name,ok):ok.test(e.name)?[d+'/'+e.name]:[]):[]
// Styles and comments decide nothing; their lines are kept, so that the numbers stay right.
const bare=s=>s.replace(/<style[\s\S]*?<\/style>|\/\*[\s\S]*?\*\/|<!--[\s\S]*?-->/g,m=>m.replace(/[^\n]/g,'')).replace(/^\s*\/\/.*$/gm,'')
const bad=[]
for(const f of [...walk('web/page/src',/\.(ts|svelte)$/).filter(f=>!OWN.test(f)),'plugins/jamlow/skills/jamlow/assets/widget/widget.js'])bare(read(f)).split('\n').forEach((l,i)=>{for(const[why,re,at]of RULES)if(at(f)&&re.test(l)&&!KNOWN.some(([k,s])=>k===f&&l.includes(s)))bad.push([f,i+1,why,l.match(re)[0]])})
const GO=[
 ['動きの名前を、situation.go の外で決めている',new RegExp(`"(?:[^"]{0,12}・)?(?:${any})"`),['situation']],
 ['達成条件か要望の状態の名前を、reach.go と wish.go の外で決めている',/"(?:途中|未着手|整理中|対応なし|判断待ち)"/,['reach','wish']],
 ['調査の結果（達成の度合い、残り）を、reach.go の外で読んでいる',/\b(?:str|list)\(\w+, "(?:level|left)"\)/,['reach']]]
for(const f of [...walk('internal',/\.go$/),...walk('cmd',/\.go$/)].filter(f=>!f.endsWith('_test.go')))read(f).split('\n').forEach((l,i)=>{if(!/^\s*\/\//.test(l))for(const[why,re,own]of GO){const m=!own.some(n=>f===`internal/rules/${n}.go`)&&l.match(re);if(m)bad.push([f,i+1,why,m[0]])}})
if(names.length!==4)bad.push(['web/page/src/statuses.ts',1,'動きの名前が4つではない',names.join('、')])
for(const[f,n,why,at]of bad)console.log(`FAIL ${f}:${n} ${why}：${at}`)
console.log(bad.length?`状態の計算の重複 ${bad.length}か所。internal/rules の結果（Situation、Reach、Outcome）を読む`:'ok');process.exit(bad.length?1:0)
