// プラグインで配布する物（PC用アプリと画面）に使用している技術の、公開済みの脆弱性を検査する。約10秒。
//   node tests/vulnerabilities.mjs [DIR]      影響のある脆弱性があれば1、情報を取得できなければ2で終わる。DIR は検査するフォルダ（指定しなければ、このリポジトリ）
// 影響：Goは、脆弱性のある関数を呼び出しているか（標準の govulncheck）。npmは、画面に含まれる技術か、悪意のあるコードか（標準の npm audit）。
// 作成と検査だけに使う技術は、配布する物に含まれないため、影響なしと表示する。
import {execFile} from 'node:child_process'
import {existsSync,globSync,readFileSync} from 'node:fs'
import {join,resolve} from 'node:path'
const own=join(import.meta.dirname,'..'),root=resolve(process.argv[2]??own),win=process.platform==='win32'
// vuln.go.dev の保存先。クラウドの環境では、vuln.go.dev に接続できない。
const GO_DATA='https://storage.googleapis.com/go-vulndb'
const run=(cmd,args,cwd,env={})=>new Promise(done=>execFile(cmd,args,{cwd,env:{...process.env,...env},maxBuffer:1<<28,timeout:180000,shell:win&&cmd==='npm'},(e,out,err)=>done({out,err:err||e?.message||'',code:e?.code??0})))
const found=new Map(),add=(name,version,id,fixed,hit,why)=>{const k=`${name} ${version} ${id}`,was=found.get(k);if(!was||hit&&!was.hit)found.set(k,{name,version,id,fixed,hit,why})}
const failed=[]

/** Go: once for each system that a file is made for, because each uses its own part of the standard library. */
async function go(){
 if(!existsSync(join(root,'go.mod')))return
 const tool=(await run('go',['tool','-n','govulncheck'],own)).out.trim()
 const made=root===own?[['linux','amd64','./cmd/local'],['windows','amd64','./cmd/local'],['js','wasm','./cmd/rules']]:[['linux','amd64','./...']]
 await Promise.all(made.map(async([GOOS,GOARCH,at])=>{const r=await run(tool,['-format','json','-db',GO_DATA,at],root,{GOOS,GOARCH,CGO_ENABLED:'0'})
  if(r.code){failed.push(`Go（${GOOS}）：${r.err.trim().split('\n').at(-1)}`);return}
  for(const part of r.out.split(/\n(?=\{)/)){if(!part.trim())continue;const f=JSON.parse(part).finding;if(!f)continue
   const at=f.trace[0],go=at.module==='stdlib';add(go?'Go':at.module,at.version.replace(/^v/,''),f.osv,f.fixed_version?.replace(/^v/,''),!!at.function,at.function?`${[at.package,at.function].join('.')} を呼び出している`:'脆弱性のある機能を呼び出していない')}}))}

/** What the page is made of: the packages its source names, Svelte itself, and all that these bring in. */
function shipped(at){
 const lock=JSON.parse(readFileSync(join(at,'package-lock.json'),'utf8')).packages,all=new Set(),next=['svelte']
 for(const f of globSync('**/*.{ts,svelte,mjs}',{cwd:at,exclude:p=>/node_modules|checks|dist|out/.test(p)}))if(!/(^|\/)(vite\.config|build|format|changes)\./.test(f))for(const m of readFileSync(join(at,f),'utf8').matchAll(/(?:from|import)\s*\(?['"]([^./'"][^'"]*)['"]/g))next.push(m[1].split('/').slice(0,m[1].startsWith('@')?2:1).join('/'))
 for(let n;n=next.pop();)if(!all.has(n)&&lock['node_modules/'+n]){all.add(n);next.push(...Object.keys(lock['node_modules/'+n].dependencies??{}))}
 return all}
async function npm(at){
 if(!existsSync(join(root,at,'package-lock.json')))return
 const r=await run('npm',['audit','--package-lock-only','--json'],join(root,at));let a;try{a=JSON.parse(r.out)}catch{a={}}
 if(!a.vulnerabilities){failed.push(`npm（${at}）：${a.message??r.err.trim().split('\n').at(-1)}`);return}
 const page=shipped(join(root,at)),lock=JSON.parse(readFileSync(join(root,at,'package-lock.json'),'utf8')).packages
 for(const v of Object.values(a.vulnerabilities))for(const x of v.via.filter(x=>x.url)){const bad=x.cwe?.includes('CWE-506'),hit=bad||page.has(v.name),[,same,to]=/<(=?)\s*([\w.-]+)$/.exec(x.range)??[]
  add(v.name,lock[v.nodes[0]]?.version??'',x.url.split('/').at(-1),to&&to+(same?'より後':''),hit,bad?'悪意のあるコードが含まれている':hit?'画面に含まれる':'画面の作成と検査だけに使用')}}

await Promise.all([go(),npm('web/page'),...(root===own?[]:[npm('.')])])
// One line for each package, with the version that mends all of it.
const parts=v=>v.split(/[^\d]+/).map(Number),later=(a,b)=>{const x=parts(a),y=parts(b),i=x.findIndex((n,i)=>n!==(y[i]??0));return i>=0&&x[i]>(y[i]??0)},list=[]
for(const v of found.values()){const same=list.find(x=>x.name===v.name&&x.version===v.version&&x.hit===v.hit&&x.why===v.why);if(!same)list.push({...v,ids:[v.id]});else{same.ids.push(v.id);if(!v.fixed||same.fixed&&later(v.fixed,same.fixed))same.fixed=v.fixed}}
list.sort((a,b)=>b.hit-a.hit||a.name.localeCompare(b.name))
for(const v of list)console.log(`${v.hit?'理由：影響あり':'影響なし'}：${v.name} ${v.version}。${v.why}。修正済みのバージョン：${v.fixed??'なし'}（${v.ids.slice(0,2).join('、')}${v.ids.length>2?`、ほか${v.ids.length-2}件`:''}）`)
for(const f of failed)console.log(`理由：脆弱性の情報を取得できない。${f}`)
const count=hit=>list.filter(v=>v.hit===hit).length,hits=count(true)
if(!hits&&!failed.length)console.log(`合格。${list.length?`影響のある技術は0件、影響のない技術は${list.length}件`:'脆弱性は0件'}`)
process.exit(hits?1:failed.length?2:0)
