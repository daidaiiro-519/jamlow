// マージの後に自動で作成するファイル（plugins/release.mjs）。PRでは変更しない。検査（tests/changes.mjs）と、手元の変更を戻す処理（plugins/build.mjs --undo）で使う。
import {execFileSync} from 'node:child_process'
import {existsSync,readFileSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {changes} from '../web/page/changes.mjs'
const SKILL='plugins/jamlow/skills/jamlow/'
export const WHOLE=[SKILL+'assets/page/index.html',SKILL+'assets/page/changes.json',SKILL+'assets/parts.html',SKILL+'scripts/jamlow',SKILL+'scripts/jamlow.exe']
/** Files of which one value alone is made: the rest is written by hand. */
const VALUE={'plugins/jamlow/plugin.json':[j=>j,'version'],'plugins/jamlow/.claude-plugin/plugin.json':[j=>j,'version'],'plugins/jamlow/.mcp.json':[j=>j.mcpServers.jamlow,'toolListing']}
export const BUILT=[...WHOLE,...Object.keys(VALUE),'CHANGELOG.md']
const git=(root,...a)=>execFileSync('git',a,{cwd:root,encoding:'utf8',maxBuffer:1<<28}),versions=text=>changes(text).list.map(v=>v.version).join()
/** The made files that were changed since `from`, in the commits or in the folder where `now` reads them. */
function changed(root,from,now){const before=f=>git(root,'show',`${from}:${f}`),differ=new Set(git(root,'diff','--name-only','-z',from,...now==='HEAD'?['HEAD']:[],'--',...BUILT).split('\0').filter(Boolean)),read=f=>now==='HEAD'?git(root,'show','HEAD:'+f):readFileSync(join(root,f),'utf8')
 return[...differ].filter(f=>{if(f==='CHANGELOG.md')return versions(before(f))!==versions(read(f));const v=VALUE[f];if(!v)return true;const of=s=>JSON.stringify(v[0](JSON.parse(s))[v[1]]);return of(before(f))!==of(read(f))})}
export const committed=(root,from)=>changed(root,from,'HEAD')
/** Puts the made files back to what they were at `from`. What is written by hand in them stays. */
export function undo(root,from){const list=changed(root,from)
 for(const f of list){const v=VALUE[f],s=()=>git(root,'show',`${from}:${f}`);if(!v){execFileSync('git',['checkout','-q',from,'--',f],{cwd:root});continue}
  const at=join(root,f),j=JSON.parse(readFileSync(at,'utf8'));v[0](j)[v[1]]=v[0](JSON.parse(s()))[v[1]];writeFileSync(at,JSON.stringify(j,null,2)+'\n')}
 return list}
/** The made files that the folder holds otherwise than the last commit. */
export const stale=root=>git(root,'status','--porcelain','-z','--',...BUILT.filter(f=>existsSync(join(root,f)))).split('\0').filter(Boolean).map(l=>l.slice(3))
