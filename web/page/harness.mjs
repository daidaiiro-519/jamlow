// Makes what people and Claude read about the commands, the tools, the folders and the hooks of the plugin from the one list (internal/tools/tools.json):
// plugins/jamlow/commands/, the table in details/data/page.md and the whole picture in plugins/jamlow/README.md. Run by format.mjs. Stops where the list and the folders differ.
import {mkdirSync,readFileSync,readdirSync,rmSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
const FROM='internal/tools/tools.json から作成。直接編集しない'
const same=(what,listed,there)=>{const only=(a,b)=>a.filter(x=>!b.includes(x)),l=[...only(listed,there).map(x=>`${x} がない`),...only(there,listed).map(x=>`${x} が internal/tools/tools.json にない`)];if(l.length)throw Error(`${what}：${l.join('、')}`)}
const folders=at=>readdirSync(at,{withFileTypes:true}).filter(e=>e.isDirectory()&&!e.name.startsWith('.')).map(e=>e.name+'/')
const between=(file,mark,text)=>{const s=readFileSync(file,'utf8'),open=`<!-- jamlow:${mark} ${FROM} -->`,a=s.indexOf(open),b=s.indexOf(`<!-- /jamlow:${mark} -->`);if(a<0||b<a)throw Error(`${file} に jamlow:${mark} の印がない`);writeFileSync(file,s.slice(0,a+open.length)+`\n\n${text}\n\n`+s.slice(b))}
const table=(head,rows)=>`| ${head.join(' | ')} |\n|${head.map(()=>'---').join('|')}|\n${rows.map(r=>`| ${r.join(' | ')} |`).join('\n')}`

/** What a command tells Claude: where it starts and ends. How the work is done stands in the documents of the six. */
const command=c=>`---
name: ${c.name}
description: ${c.does}（${c.who}）。${c.first}ところから始める。
argument-hint: "[${c.hint}]"
disable-model-invocation: true
---
<!-- ${FROM} -->
スキル「jamlow:jamlow」を使い、\`list\` の \`command\` に \`${c.name}\` を渡して始める。依頼にアイテムのIDか名前があれば、そのIDを \`ids\` に渡す。

- 始める所：${c.first}。段階が合わなければ始めずに、今の段階と、次に使えるコマンドを伝える。
- 終える所：${c.until}。

依頼：$ARGUMENTS
`

export function harness(root,guide){
 const T=JSON.parse(readFileSync(join(root,'internal/tools/tools.json'),'utf8')),plugin=join(root,'plugins/jamlow'),skill='skills/jamlow/',K=l=>l.map(k=>`\`${k}\``).join('、')
 const made=join(plugin,'commands');rmSync(made,{recursive:true,force:true});mkdirSync(made);for(const c of T.commands)writeFileSync(join(made,c.name+'.md'),command(c))
 const DETAILS=skill+'details/'
 same('フォルダ',T.folders.map(f=>f.path),[...folders(plugin).filter(f=>f!=='skills/'),skill,...folders(join(plugin,skill)).filter(f=>f!=='details/').map(f=>skill+f),...folders(join(plugin,DETAILS)).map(f=>DETAILS+f)])
 same('hook',T.hooks.map(h=>h.on),Object.keys(JSON.parse(readFileSync(join(plugin,'hooks/hooks.json'),'utf8')).hooks))
 same('6体の文書',T.commands.map(c=>c.name+'.md'),readdirSync(join(plugin,DETAILS,'members')))
 const data=T.tools.filter(t=>t.reads==='data')
 between(join(plugin,DETAILS,'data/page.md'),'reads',`最初の操作で読む種類：${K([...T.proven,...T.always])}と、下の種類。

${table(['操作','毎回読む','当てはまるときに読む'],data.map(t=>[`\`${t.name}\``,K([...T.always,...t.also??[]]),(t.when??[]).map(w=>`${w.if}：${K(w.kinds)}`).join('／')||'—']))}

\`save\` が読む種類は [backup.md](backup.md) にある。ほかの操作は、データを読まない。`)
 const box=(id,title,l)=>`  ${id}["<b>${title}</b><br>${l.join('<br>')}"]`
 between(join(plugin,'README.md'),'picture',`\`\`\`mermaid
flowchart TB
${box('you','あなた',['普段の言葉か、コマンドで依頼する','採用と受け入れを判断する'])}
${box('commands','コマンド',[T.commands.map(c=>'/'+c.name).join(' '),'始める担当と、終える所'])}
${box('skill','スキル /jamlow',['段階を調べて、担当を決める'])}
${box('members','担当の文書',[T.commands.map(c=>c.who).join('、'),'段階の進め方と完了条件'])}
${box('principles','原則',[['AIとの共創',...guide.kinds.map(k=>k.name)].join('、'),'担当に関係する種類が届く'])}
${box('tools',`ツール ${T.tools.length}個`,['MCPとCLIで同じ動作','変更の内容を決め、形式を確かめる'])}
${box('hooks',`hook ${T.hooks.length}種類`,['記録と、会話の要約の後の復元'])}
${box('page','画面のデータ',['バックログと、変更の記録'])}
  you --> commands --> skill
  you --> skill
  skill --> members --> tools --> page
  principles --> members
  hooks --> members
  page --> you
\`\`\`

### コマンド

${table(['コマンド','担当','すること','受け取る物','終える所'],T.commands.map(c=>[`\`/${c.name}\``,`[${c.who}](${DETAILS}members/${c.name}.md)`,c.does,c.gives,c.until]))}

\`/jamlow\` は、どれを使うか迷ったとき、「続きから」、導入、脆弱性の検査に使います。普段の言葉でも、同じ段階から始まります。採用と受け入れは、コマンドでは進みません。

### フォルダ

${table(['場所','内容','変更するとき'],T.folders.map(f=>[`[${f.path}](${f.path})`,f.holds,f.add]))}

### ツール

MCPの \`list\` は、CLIでは \`jamlow list\` です。引数と結果は同じです。断ったときは失敗になり、足りない値と次の操作を返します。

${table(['ツール','すること'],T.tools.map(t=>[`\`${t.name}\``,t.does]))}

ツールとコマンドの言葉、入力、読むデータは、\`internal/tools/tools.json\` だけを変更します。MCPとCLIの説明、この図と表は、そこから作成します。

### hook

${table(['動くとき','すること'],T.hooks.map(h=>[h.when,h.does]))}`)
}
