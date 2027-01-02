// 作業中のブランチのPRで、GitHubの検査が何回、何分動いたかを読み取り、ファイルに書く。やり直しの判定はしない。使い方は details/data/page.md の「検証結果の保存」。
//   node checks.mjs --into checks.json        リポジトリのフォルダで実行する。--pr 12 でPRを指定できる（複数のときは繰り返す）
// 終了コード：0 書いた、2 読み取れない（GitHubを使わない、gh がない、PRがないなど。検査の時間は「未計測」になる）
import {execFile,execFileSync} from 'node:child_process'
import {writeFileSync} from 'node:fs'
import {parseArgs,promisify} from 'node:util'

const stop=why=>{console.log(`GitHubの検査は未計測：${why}`);process.exit(2)}
const {values:o}=(()=>{try{return parseArgs({options:{into:{type:'string'},pr:{type:'string',multiple:true,default:[]}}})}catch(e){stop(`指定の誤り（${e.message}）`)}})()
if(!o.into||o.pr.some(n=>!/^[1-9][0-9]*$/.test(n)))stop('--into に書くファイル、--pr にPRの番号を指定する')
const git=(...a)=>{try{return execFileSync('git',a,{encoding:'utf8',stdio:['ignore','pipe','ignore']}).trim()}catch{return ''}}
const [,owner,name]=/github\.com(?::\d+)?[/:]([^/\s]+)\/([^/\s]+?)(?:\.git)?\/?$/.exec(git('remote','get-url','origin'))??[]
if(!owner)stop('このリポジトリは、GitHubを使っていない')
const run=promisify(execFile),api=async path=>{for(let n=1;;n++)try{return JSON.parse((await run('gh',['api',`repos/${owner}/${name}/${path}`],{maxBuffer:1<<28,timeout:30000})).stdout)}catch(e){if(e.code==='ENOENT')throw new Error('gh がない');if(n===3)throw new Error(String(e.stderr||e.message).trim().split('\n').pop())}}
/** Every page of a list: GitHub gives a hundred at most. */
const all=async(path,of=x=>x)=>{const l=[];for(let n=1;;n++){const part=of(await api(`${path}${path.includes('?')?'&':'?'}per_page=100&page=${n}`));l.push(...part);if(part.length<100)return l}}
const time=s=>s?Date.parse(s):0
/** The commits of the branch itself, the oldest first. What a merge brought in ran for another pull request. */
async function pull(n){const{head}=await api(`pulls/${n}`),by=new Map((await all(`pulls/${n}/commits`)).map(c=>[c.sha,c])),line=[]
 for(let c=by.get(head.sha);c;c=by.get(c.parents[0]?.sha))line.unshift(c)
 return Promise.all(line.map(async c=>({merge:c.parents.length>1,runs:(await all(`commits/${c.sha}/check-runs?filter=all`,x=>x.check_runs)).filter(r=>r.status==='completed'&&r.conclusion!=='skipped'&&r.started_at&&r.completed_at).map(r=>({name:r.name,from:time(r.started_at),to:time(r.completed_at),cut:r.conclusion==='cancelled'}))})))}
try{
 const branch=git('branch','--show-current');if(!o.pr.length&&!branch)stop('作業中のブランチがない')
 const numbers=o.pr.length?o.pr.map(Number):(await all(`pulls?state=all&head=${encodeURIComponent(`${owner}:${branch}`)}`)).map(p=>p.number).sort((a,b)=>a-b).slice(-5)
 if(!numbers.length)stop(`ブランチ ${branch} のPRがない`)
 const pulls=await Promise.all(numbers.map(pull)),n=pulls.flat().reduce((s,c)=>s+c.runs.length,0)
 writeFileSync(o.into,JSON.stringify({pulls})+'\n');console.log(`GitHubの検査 ${n}件の時間を書いた：${o.into}`)
}catch(e){stop(`結果を読み取れない（${e.message}）`)}
