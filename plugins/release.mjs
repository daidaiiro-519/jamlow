// 次の版を作成する。changes/ の変更内容から、版の番号を決め、CHANGELOG.md と配布ファイルを作成し、changes/ のファイルを削除する。コミットはしない。
//   node plugins/release.mjs          作成する
//   node plugins/release.mjs --list   作成する版があるかを表示する。ファイルは変更しない
// PRのマージの後に、GitHubの「版の作成」（.github/workflows/release.yml）が実行する。手元では実行しない。
import {execFileSync} from 'node:child_process'
import {appendFileSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {KINDS,changes,pending} from '../web/page/changes.mjs'
/** The next version, and CHANGELOG.md with its changes at the top. New and changed things count up the second number, corrections alone the third. */
export function next(version,text,list,day){
 const [a,b,c]=version.split('.').map(Number),to=list.every(x=>x.kind==='修正')?`${a}.${b}.${c+1}`:`${a}.${b+1}.0`
 const part=KINDS.map(k=>[k,list.filter(x=>x.kind===k)]).filter(([,l])=>l.length).map(([k,l])=>`### ${k}\n\n${l.map(x=>`- ${x.text} <!-- ${x.art} -->`).join('\n')}\n`).join('\n'),i=text.search(/^## \d/m)
 return{version:to,text:text.slice(0,i)+`## ${to} - ${day}\n\n${part}\n`+text.slice(i)}
}
if(import.meta.main){
 const root=join(import.meta.dirname,'..'),{files,list,bad}=pending(root),tell=o=>process.env.GITHUB_OUTPUT&&appendFileSync(process.env.GITHUB_OUTPUT,Object.entries(o).map(([k,v])=>`${k}=${v}\n`).join(''))
 if(process.argv.includes('--list')){tell({needed:!!files.length});console.log(files.length?`版を作成する変更内容：${files.join('、')}`:'作成する版はない');process.exit()}
 if(!files.length){console.log('作成する版はない');process.exit()}
 const log=join(root,'CHANGELOG.md'),own=join(root,'plugins/jamlow/plugin.json'),plugin=JSON.parse(readFileSync(own,'utf8')),day=new Date(Date.now()+9*3600000).toISOString().slice(0,10),made=next(plugin.version,readFileSync(log,'utf8'),list,day)
 bad.push(...changes(made.text).bad);if(bad.length){for(const b of bad)console.log(`理由：${b}`);process.exit(1)}
 writeFileSync(log,made.text);writeFileSync(own,JSON.stringify({...plugin,version:made.version},null,2)+'\n');for(const f of files)rmSync(join(root,f))
 execFileSync(process.execPath,[join(root,'plugins/build.mjs')],{stdio:'inherit'})
 tell({version:made.version});console.log(`${made.version} を作成（変更内容${list.length}件）`)
}
