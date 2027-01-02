// Where a work stands is decided in one place, internal/rules/situation.go. This names every line of the page, the widget and the Go around it that works it out once more. one.js [folder of the repository]
const fs=require('fs'),path=require('path'),root=path.resolve(process.argv[2]??path.join(__dirname,'../../..')),read=f=>fs.readFileSync(path.join(root,f),'utf8')
const names=[...read('web/page/src/statuses.ts').matchAll(/\{act:'\w+',name:'([^']+)'/g)].map(m=>m[1]),any=names.join('|')
// What the page shows itself stays allowed: the glossary, the names, and the forms the stored data is made from.
const OWN=/^web\/page\/src\/(statuses|terms|words|format[\w-]*)\.ts$/
const RULES=[
 ['動きの名前を、画面で決めている',new RegExp(`(['"\`])(?:[^'"\`\\n]{0,12}・)?(?:${any})\\1`),f=>!f.endsWith('widget.js')],
 ['保存された作業の状況（更新の時刻、待つ物）を、直接読んでいる',/[\w\])!?]\.(?:beat|wait)\b(?!\s*[{,:])/,f=>!f.endsWith('widget.js')],
 ['保存された段階を、直接比べている',/\.(?:state\s*[!=]==?\s*['"](?:working|check|open|redo)['"]|st\??\.step\b|step\s*[!=]==?\s*\d)/,()=>true],
 ['更新がない時間を、画面で判定している',/\b(?:600000|6e5|10\s*\*\s*(?:60000|60\s*\*\s*1000|MIN|6e4))\b/,()=>true]]
// The form of a stored work is looked at once, and its data is handed to the rules once. An accepted item stays in the session for ten minutes.
const KNOWN=[['web/page/src/doing.ts','export const doingOk='],['web/page/src/stage.ts','export const RECENT=']]
const walk=(d,ok)=>fs.existsSync(path.join(root,d))?fs.readdirSync(path.join(root,d),{withFileTypes:true}).flatMap(e=>e.isDirectory()?walk(d+'/'+e.name,ok):ok.test(e.name)?[d+'/'+e.name]:[]):[]
// Styles and comments decide nothing; their lines are kept, so that the numbers stay right.
const bare=s=>s.replace(/<style[\s\S]*?<\/style>|\/\*[\s\S]*?\*\/|<!--[\s\S]*?-->/g,m=>m.replace(/[^\n]/g,'')).replace(/^\s*\/\/.*$/gm,'')
const bad=[]
for(const f of [...walk('web/page/src',/\.(ts|svelte)$/).filter(f=>!OWN.test(f)),'plugins/jamlow/skills/jamlow/assets/widget/widget.js'])bare(read(f)).split('\n').forEach((l,i)=>{for(const[why,re,at]of RULES)if(at(f)&&re.test(l)&&!KNOWN.some(([k,s])=>k===f&&l.includes(s)))bad.push([f,i+1,why,l.match(re)[0]])})
for(const f of [...walk('internal',/\.go$/),...walk('cmd',/\.go$/)].filter(f=>!f.endsWith('_test.go')&&f!=='internal/rules/situation.go'))read(f).split('\n').forEach((l,i)=>{const m=!/^\s*\/\//.test(l)&&l.match(new RegExp(`"(?:[^"]{0,12}・)?(?:${any})"`));if(m)bad.push([f,i+1,'動きの名前を、situation.go の外で決めている',m[0]])})
if(names.length!==4)bad.push(['web/page/src/statuses.ts',1,'動きの名前が4つではない',names.join('、')])
for(const[f,n,why,at]of bad)console.log(`FAIL ${f}:${n} ${why}：${at}`)
console.log(bad.length?`状態の計算の重複 ${bad.length}か所。internal/rules/situation.go の結果（Situation）を読む`:'ok');process.exit(bad.length?1:0)
