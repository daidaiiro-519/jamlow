// 変更内容の書き忘れと、自動で作成するファイルの変更を検査する。先に node plugins/build.mjs を実行しておく（tests/run.mjs が実行する）。
//   node tests/changes.mjs [--base 比較するコミット]
// --base がないときは、まだ版になっていない変更内容がなければ、配布ファイルが今のソースから作成した物と同じかを確かめる。
import {execFileSync} from 'node:child_process'
import {readFileSync} from 'node:fs'
import {join} from 'node:path'
import {parseArgs} from 'node:util'
import {BUILT,committed,stale} from '../plugins/built.mjs'
import {changes,pending} from '../web/page/changes.mjs'
const SOURCE=/^(internal|cmd)\/(?!.*_test\.go$)|^go\.(mod|sum)$|^web\/page\/(?!checks\/|.*\.md$)/,READ=/^plugins\/jamlow\/(?!README\.md$|skills\/jamlow\/evals\/)/
/** What is wrong with the repository at `root`. `from` is the commit that the branch started at. */
export function wrong(root,from,branch=''){
 const git=(...a)=>execFileSync('git',a,{cwd:root,encoding:'utf8'}).trim(),{version}=JSON.parse(readFileSync(join(root,'plugins/jamlow/plugin.json'),'utf8')),{list,bad}=changes(readFileSync(join(root,'CHANGELOG.md'),'utf8')),notes=pending(root),differ=stale(root);bad.push(...notes.bad)
 const file=`changes/${branch.split('/').at(-1)||'<ブランチの名前>'}.md`,add=`${file} を追加し、変更内容を書く（書き方は changes/README.md）`
 if(list[0]?.version!==version)bad.push(`CHANGELOG.md の先頭の版（${list[0]?.version??'なし'}）が、プラグインの版（${version}）と違う`)
 if(from){const own=git('diff','--name-only','-z',from,'HEAD').split('\0').filter(Boolean),hand=committed(root,from)
  if(hand.length)bad.push(...hand.map(f=>`${f} は、マージの後に自動で作成するので、PRでは変更しない`),`「node plugins/build.mjs --undo」で元に戻してコミットする`)
  const read=own.filter(f=>READ.test(f)&&!BUILT.includes(f)||f==='plugins/jamlow/.mcp.json'&&!hand.includes(f)),needed=read.length||hand.length||differ.length&&own.some(f=>SOURCE.test(f)),has=own.some(f=>/^changes\/(?!README\.md$)/.test(f)&&notes.files.includes(f))
  if(needed&&!has)bad.push(`プラグインの内容が変わるのに、変更内容のファイルがない。${add}`)}
 else if(differ.length&&!notes.files.length)bad.push(...differ.map(f=>`${f} が、ソースから作成したファイルと異なる。${add}`))
 return{bad,count:notes.list.length,versions:list.length}
}
if(import.meta.main){const root=join(import.meta.dirname,'..'),{base}=parseArgs({options:{base:{type:'string'}}}).values,git=(...a)=>execFileSync('git',a,{cwd:root,encoding:'utf8'}).trim(),r=wrong(root,base&&git('merge-base',base,'HEAD'),process.env.GITHUB_HEAD_REF||git('branch','--show-current'))
 for(const b of r.bad)console.log(`理由：${b}`)
 if(r.bad.length)process.exit(1)
 console.log(`合格。${r.versions}件のバージョンと、次の版の${r.count}件の変更内容がある`)}
