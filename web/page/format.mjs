// Makes everything that says what a document of the page looks like from the one definition (internal/format/format.schema.json):
// the types of the page (src/format.ts, src/format-goal.ts, src/format-run.ts, src/format-change.ts), what it reads each document by (src/format-forms.ts) and the description for the skill (details/data/format.md, and details/pictures/tokens.md from tokens.json), and the schemas of what the skill writes (schemas/data). The app checks with the definition itself.
// Run by plugins/build.mjs. Never change these files by hand: the check of a PR makes them again and compares.
import {compile} from 'json-schema-to-typescript'
import {mkdirSync,readFileSync,readdirSync,rmSync,writeFileSync} from 'node:fs'
import {join} from 'node:path'
import {rolldown} from 'rolldown'
import {css as tokens} from './src/tokens.ts'
import {harness} from './harness.mjs'
const root=join(import.meta.dirname,'../..'),S=JSON.parse(readFileSync(join(root,'internal/format/format.schema.json'),'utf8')),D=S.$defs
const NOTE='internal/format/format.schema.json から作成。直接変更しない。更新：node plugins/build.mjs'

const what=n=>[!n.description?.includes(n['x-name'])&&n['x-name'],n.description].filter(Boolean).join('。')
// Types. A field is described by its name on the page and what the definition says about it.
const said=n=>{if(Array.isArray(n))return n.map(said);if(!n||typeof n!=='object')return n;const o={};for(const[k,v]of Object.entries(n))if(!k.startsWith('x-')&&k!=='title'&&k!=='examples'&&k!=='not'&&!(/^(min|max)Items$/.test(k)&&n.minItems!==n.maxItems))o[k]=k==='enum'||k==='required'?v:said(v);const d=what(n);if(d)o.description=d;return o}
const types=await compile({...said(S),title:'Data'},'Data',{bannerComment:`// ${NOTE}`,additionalProperties:false,maxItems:4,style:{singleQuote:true,semi:false}})
// Four files, so that none is too long to read: what the goals, the structure and the survey need, what a result and the product's own settings need, the pictures of a change, and the rest.
const blocks=types.match(/^(?:\/\*\*\n(?: \*.*\n)+)?export [\s\S]*?(?=\n(?:\/\*\*|export )|$(?![\s\S]))/gm).map(text=>({name:/^export (?:type|interface) (\w+)/m.exec(text)[1],text}))
const uses=t=>blocks.filter(b=>b.name!==t.name&&new RegExp(`\\b${b.name}\\b`).test(t.text.replace(/\/\*[\s\S]*?\*\//g,'')))
const reach=(names,seen=new Set())=>{for(const n of names)if(!seen.has(n)){seen.add(n);reach(uses(blocks.find(b=>b.name===n)).map(b=>b.name),seen)}return seen}
const main=reach(['Plan','Item','Wish','Taken','Doing']),home=new Map()
for(const n of reach(['Run','Remark','Principles','Security','Update','Device']))if(!main.has(n))home.set(n,'format-run')
for(const n of reach(['Goal','Structure','Survey','Mix','Scenes','Shown']))if(!main.has(n)&&!home.has(n))home.set(n,'format-goal')
// Small parts of their own, which only keep the first file short.
for(const n of['Line','Pass','Got','Me','Usage','Felt','Based','Given','Said','Next','Trial','Playback','View','View1','Improve','Proof'])home.set(n,'format-run')
// What a plan is for and how it is made, read only through the plan.
for(const n of['Choice','Aim','Before','Moment','Design','Applied','Datum'])home.set(n,'format-goal')
// The pictures of a change without a screen.
for(const n of['Change','Contrast','Side','Amount','Member','Build','Block','Blind','Draw','Drawn','Drawn1','Ready','Looked','Use'])home.set(n,'format-change')
// What an operation leaves.
for(const n of['Events','Event','Related','Changed','Altered','Pending'])home.set(n,'format-goal')
// How a work goes on, which the first file has no room for.
home.set('Doing','format-goal')
const at=n=>home.get(n)??'format'
for(const name of['format','format-goal','format-run','format-change']){const list=blocks.filter(b=>at(b.name)===name),need=Object.groupBy(new Set(list.flatMap(b=>uses(b).map(u=>u.name)).filter(n=>at(n)!==name)),at)
 writeFileSync(join(root,`web/page/src/${name}.ts`),[`// ${NOTE}`,...Object.entries(need).map(([from,names])=>`import type {${names.join(',')}} from './${from}'`),'',...list.map(b=>b.text.trim()),...name==='format'?["export type * from './format-goal'","export type * from './format-run'"]:[],''].join('\n'))}

// What the page reads each document by (src/readable.ts): only the kinds of values and what must be there, since a text that is too long or a new name is no reason not to show it.
const kind=n=>{if(n.$ref){const r=n.$ref.split('/').pop();return D[r].properties?'#'+r:kind(D[r])}
 if(n.anyOf&&!n.properties){const l=n.anyOf.filter(x=>x.type!=='null');return l.length===1?{or:kind(l[0])}:'any'}
 const t=n.type?[n.type].flat():n.enum?[...new Set(n.enum.map(v=>v===null?'null':typeof v))]:['any'],one=t.filter(x=>x!=='null'),is=one[0]==='object'?n.properties?{of:Object.fromEntries(Object.entries(n.properties).map(([k,v])=>[k,kind(v)])),must:n.required??[]}:{each:n.additionalProperties?.type||n.additionalProperties?.$ref?kind(n.additionalProperties):'any'}:one[0]==='array'?{list:n.items&&!n.prefixItems?kind(n.items):'any'}:one.length!==1?'any':one[0]==='integer'?'number':one[0]
 return t.length>one.length&&is!=='any'?{or:is}:is}
const forms={...Object.fromEntries(Object.entries(S.properties).map(([c,p])=>[c,p.properties?{by:Object.fromEntries(Object.entries(p.properties).map(([id,v])=>[id,kind(v)]))}:kind(p.additionalProperties)]))}
const named=Object.fromEntries(Object.entries(D).filter(([,n])=>n.properties).map(([k,n])=>['#'+k,kind(n)]))
writeFileSync(join(root,'web/page/src/format-forms.ts'),`// ${NOTE}\nimport type {Form} from './readable'\nexport const forms:{[collection:string]:Form|{by:{[id:string]:Form}}}=${JSON.stringify(forms)}\nexport const named:{[name:string]:Form}=${JSON.stringify(named)}\n`)

// The description. Only what Claude writes itself is told; the rest comes ready from the app.
const WRITES=['plans','runs','answers','doing','wishes','remarks','goals','product/structure','product/scenes','product/security','product/principles'],real=n=>n.$ref?{...D[n.$ref.split('/').pop()],...n,ref:n.$ref.split('/').pop()}:n.anyOf&&!n.properties?{...real(n.anyOf[0]),...n}:n
const KIND={string:'文字',integer:'整数',number:'数値',boolean:'true / false',object:'まとまり'}
const form=n=>{n=real(n);if(n.enum)return n.enum.map(v=>`\`${v}\``).join(' / ');if(n.ref==='ms')return'日時（ミリ秒）'
 if(n.type==='array'){const i=n.prefixItems?.[0]??n.items??{},w=form(i),m=[n.minItems&&`${n.minItems}件以上`,n.maxItems&&`${n.maxItems}件以内`].filter(Boolean).join('、');return`${w}のリスト${m?`（${m}）`:''}`}
 if(n.type==='object'&&n.properties)return n.ref&&told.has(n.ref)?`[${told.get(n.ref)}](#${told.get(n.ref)})`:'まとまり'
 const t=[n.type].flat().filter(t=>t!=='null').map(t=>KIND[t]??t).join(' / ');return n.maxLength&&n.maxLength<1000?`${t}（${n.maxLength}文字以内）`:t}
const told=new Map(),cell=s=>String(s??'').replaceAll('|','／').replace(/\s*\n\s*/g,' ')
const table=n=>['| 名前 | 内容 | 必須 | 形式 |','|---|---|---|---|',...Object.entries(n.properties).map(([k,v])=>`| \`${k}\` | ${cell(what(v))} | ${n.required?.includes(k)?'必須':''} | ${cell(form(v))} |`)].join('\n')
const parts=[],queue=[]
const add=(ref,name)=>{if(told.has(ref))return;told.set(ref,name);queue.push(ref)}
const inner=n=>{for(const v of Object.values(n.properties??{})){let r=v;while(true){const x=real(r);if(x.type==='array'){r=x.items??{};continue}if(x.ref&&x.properties)add(x.ref,v['x-name']);break}}}
const heads=WRITES.map(c=>{const[at,id]=c.split('/'),p=id?{'x-name':S.properties[at].properties[id]['x-name'],description:real(S.properties[at].properties[id]).description,properties:{[id]:S.properties[at].properties[id]}}:S.properties[at],one=real(p.additionalProperties&&typeof p.additionalProperties==='object'?p.additionalProperties:Object.values(p.properties)[0]);told.set(one.ref,p['x-name']);return[c,p,one]})
let seen=0;const follow=()=>{for(;seen<queue.length;seen++)inner(D[queue[seen]])}
// A part that a part holds is told too, until nothing is left. What the product holds comes last, so that a part keeps the name it has in the others.
for(const own of[false,true]){for(const[c,,one]of heads)if(c.includes('/')===own)inner(one);follow()}
const twice=new Map();for(const[r,n]of told){const c=twice.get(n)??0;twice.set(n,c+1);if(c)told.set(r,`${n}（${r}）`)}
for(const[c,p,one]of heads)parts.push(`## ${p['x-name']}\n\n\`${c}${c.includes('/')?'':'/<ID>'}\`：${p.description}\n\n${table(one)}`)
for(const r of queue)parts.push(`### ${told.get(r)}\n\n${D[r].description?D[r].description+'\n\n':''}${table(D[r])}`)
writeFileSync(join(root,'plugins/jamlow/skills/jamlow/details/data/format.md'),`<!-- ${NOTE} -->\n# Claudeが保存するデータの形式\n\n保存の前に、道具の \`store\` で確認する。必須の値がないデータや、表にない名前のデータは保存できない。\n\n${parts.join('\n\n')}\n`)
// The schemas of the skill, in the form agents-skills-creator checks: only the fields with good examples, which are the ones Claude fills in itself. `not` holds the bad ones and why. The page turns this data into what a person sees, so there are no templates.
const skill=join(root,'plugins/jamlow/skills/jamlow'),into=join(skill,'schemas/data');mkdirSync(into,{recursive:true})
const field=v=>{const{'x-name':name,'x-output':_,...n}=v,r=real(v),{ref,$ref:____,'x-name':__,'x-output':___,...all}=r
 const o={...all,...n};delete o.$ref;delete o.anyOf;if(name)o.title=name
 if(all.type==='array'&&all.items)o.items=(i=>i.$ref&&D[i.$ref.split('/').pop()].properties?fields(D[i.$ref.split('/').pop()]):field(i))(all.items);else if(all.properties)return{...fields(all),title:o.title,description:o.description,examples:o.examples}
 return o}
const fields=n=>{const{'x-output':_,'x-name':__,anyOf,...rest}=n;if(rest.examples)rest.examples=rest.examples.map(e=>Object.fromEntries(Object.entries(e).filter(([k])=>n.properties[k].examples)));const properties=Object.fromEntries(Object.entries(n.properties).filter(([,v])=>v.examples).map(([k,v])=>[k,field(v)]));return{...rest,properties,...n.required?{required:n.required.filter(k=>properties[k])}:{}}}
const outputs=Object.values(D).filter(n=>n['x-output'])
for(const n of outputs)writeFileSync(join(into,n['x-output']+'.schema.json'),JSON.stringify({$schema:'https://json-schema.org/draft/2020-12/schema',$id:`urn:jamlow:${n['x-output']}:v1`,$comment:NOTE,...fields(n)},null,1)+'\n')
// The words, from the terms the page shows (src/terms.ts): for the app, which finds the ones not used, and for the skill.
const bundle=await rolldown({input:join(root,'web/page/src/terms.ts')}),{output}=await bundle.generate({format:'esm'})
const {terms,design}=await import('data:text/javascript;base64,'+Buffer.from(output[0].code).toString('base64')),split=s=>s.split('、')
// Words that many products need for something of their own: whether one has the meaning of the term is for the reader to judge.
const COMMON=split('準備中、確認待ち、要求、一覧、項目、候補、順番、選択肢、回答、見本、決定、選択、承認、おすすめ、マージ、反映、違い、記録、控え、共有フォルダ、実物、現在地')
const FINE=['意思決定','間違い','選択欄','記録的','一覧表示'],VAGUE=['分かる','確認できる','比較できる','適切','正しく','使いやすい']
writeFileSync(join(root,'internal/format/words.json'),JSON.stringify({$comment:NOTE.replace('internal/format/format.schema.json','web/page/src/terms.ts'),terms:terms.flatMap(g=>g.list).filter(t=>t.not).map(t=>({word:t.word,not:split(t.not)})),common:COMMON,fine:FINE,vague:VAGUE},null,1)+'\n')
// The design tokens, for the pictures of the plans.
const T=JSON.parse(readFileSync(join(root,'internal/format/tokens.json'),'utf8')),group=Object.groupBy(T.colors,t=>t.group)
writeFileSync(join(skill,'details/pictures/tokens.md'),`<!-- ${NOTE.replace('format.schema.json','tokens.json')} -->\n# デザイントークン\n\nJamlowの画面と、完成イメージの中の図で使う色と文字の大きさ。ほかのプロダクトの画面の色は、[picture.md](picture.md) の「プロダクトの画面」に従う。完成イメージの中では、\`var(--main)\` のように名前で使う。値を直接書くと、\`store\` と \`propose\` が \`look\` に、最も近いトークンを返す。\n\n${Object.entries(group).map(([g,l])=>`## ${g}\n\n| 用途 | 名前 | 値 |\n|---|---|---|\n${l.map(t=>`| ${t.name} | \`--${t.key}\` | \`${t.value}\` |`).join('\n')}`).join('\n\n')}\n\n## 文字の大きさ\n\n| 用途 | 名前 | 値 |\n|---|---|---|\n${T.sizes.map(t=>`| ${t.name} | \`--${t.key}\` | ${t.value}px |`).join('\n')}\n`)
writeFileSync(join(skill,'details/pictures/words.md'),`<!-- ${NOTE.replace('internal/format/format.schema.json','web/page/src/terms.ts')} -->\n# 用語集\n\n1つの意味に、1つの用語を使う。人が書いた言葉は変えない。\n\n${terms.map(g=>`## ${g.title}\n\n| 用語 | 意味 | 使わない用語 |\n|---|---|---|\n${g.list.map(t=>`| ${t.word} | ${cell(t.means)} | ${t.not??''} |`).join('\n')}`).join('\n\n')}\n`)
// The same terms for whoever works in the repository, with those of the design.
writeFileSync(join(root,'docs/GLOSSARY.md'),`<!-- ${NOTE.replace('internal/format/format.schema.json','web/page/src/terms.ts')} -->\n# Jamlow ｜ 用語集\n\n[共通の原則](../plugins/jamlow/skills/jamlow/details/principles/common.md)の10に基づく、Jamlowの用語と定義。会話、画面、文書、コードでこの用語を使う。画面の用語集と同じ定義から作成する。書き方の基準は [DESIGN.md](DESIGN.md#言葉) にある。\n\n${[...terms,{title:'設計の用語',list:design}].map(g=>`## ${g.title}\n\n| 用語 | 定義 | 使わない用語 |\n|---|---|---|\n${g.list.map(t=>`| ${t.word} | ${cell(t.means)} | ${t.not??'—'} |`).join('\n')}`).join('\n\n')}\n`)
// The principles every product has in common, so that Claude does not propose one of them for a product.
const groups=['purpose','together','improve','focus'].map(f=>JSON.parse(readFileSync(join(root,`web/page/src/principles/${f}.json`),'utf8')))
// What holds for every product beyond those 15 (internal/guide/guide.json): a document for each kind of principle, and one with the situations of each principle, so that only what fits is read.
const G=JSON.parse(readFileSync(join(root,'internal/guide/guide.json'),'utf8')),FROM=NOTE.replace('internal/format/format.schema.json','internal/guide/guide.json'),guide=join(skill,'references/principles')
// What was made before is made again, so that none is left of a principle that is gone.
rmSync(guide,{recursive:true,force:true});mkdirSync(guide,{recursive:true})
const cases=(file,title,l,more)=>writeFileSync(join(guide,file),`<!-- ${FROM} -->\n# ${title}｜場面の例\n\n当てはまる場面だけを使う。どの場面にも当てはまらなければ、原則から判断する。\n\n${l.map(c=>`## ${c.name}（${c.stage}）\n\n- 確かめること：${c.ask}\n- 方法：${c.how}\n- 使わない場面：${c.skip}\n- よくある失敗：${c.fail}\n- 例：${c.example}`).join('\n\n')}${more?`\n\n## ${more.name}\n\n${more.text}`:''}\n`)
const listed=l=>l.map(c=>c.name).join('／')
for(const k of G.kinds){k.principles.forEach((p,n)=>cases(`${k.id}-${n+1}.md`,p.name,p.cases,p.more))
 writeFileSync(join(guide,k.id+'.md'),`<!-- ${FROM} -->\n# ${k.name}の原則\n\n${k.about}を決めるときの、どのプロダクトにも当てはまる原則。\n\n${k.principles.map((p,n)=>`## ${p.name}\n\n- 実現したいこと：${p.aim}\n- 大事にすること：${p.first}\n- してはいけないこと：${p.never}\n- 場面の例（[${k.id}-${n+1}.md](${k.id}-${n+1}.md)）：${listed(p.cases)}`).join('\n\n')}${k.choose?`\n\n## 設計の選び方\n\n${k.choose.text}\n\n| 確かめること | 当てはまるときの設計 |\n|---|---|\n${k.choose.rows.map(r=>`| ${r.ask} | ${r.design} |`).join('\n')}`:''}\n`)}
const all=groups.flatMap(g=>g.list).sort((a,b)=>a.no-b.no);if(all.length!==G.common.length||all.some((p,n)=>p.no!==G.common[n].no||p.title!==G.common[n].title))throw Error('internal/guide/guide.json names other common principles than web/page/src/principles')
for(const c of G.common)if(c.cases.length)cases(`common-${c.no}.md`,c.title,c.cases)
writeFileSync(join(skill,'details/principles/common.md'),`<!-- ${NOTE.replace('internal/format/format.schema.json','web/page/src/principles と internal/guide/guide.json')} -->\n# 共通の原則\n\nどのプロダクトにも当てはまる原則。画面の「原則」の「共通」に表示する。\n\n${all.map((p,n)=>{const c=G.common[n];return`${p.no}. ${p.title}：${p.text.join('')}${c.cases.length?`場面の例（[common-${p.no}.md](../../references/principles/common-${p.no}.md)）：${listed(c.cases)}`:''}`}).join('\n')}\n\n## 使い方\n\n- 段階に関係する種類の原則も使う。当てはまる場面があれば、その例だけを読む。\n- プロダクトの原則と食い違えば、プロダクトの原則を優先し、食い違う所を返信で伝える。ただし、個人の情報、鍵、権限の守りを弱めることになるときは、人に確認する。\n- 「単純に作る」と、守りや検証が食い違うときは、失敗したときの損が大きい所だけ、省かずに行う。\n\n## 種類ごとの原則\n\n${G.kinds.map(k=>`- [${k.name}](../../references/principles/${k.id}.md)：${k.principles.map(p=>p.name).join('／')}`).join('\n')}\n`)
// The commands, the table of what each operation reads, and the whole picture in the README.
harness(root,G)
// People read all of them in the README of the plugin.
const readme=join(root,'plugins/jamlow/README.md'),readable=readFileSync(readme,'utf8'),open='<!-- jamlow:guide internal/guide/guide.json から作成。直接編集しない -->',shut='<!-- /jamlow:guide -->',start=readable.indexOf(open),stop=readable.indexOf(shut)
if(start<0||stop<start)throw Error('plugins/jamlow/README.md has no place for the principles')
writeFileSync(readme,readable.slice(0,start+open.length)+`\n\n| 種類 | 原則 | 場面の例 |\n|---|---|---|\n| [AIとの共創](skills/jamlow/details/principles/common.md) | ${all.map(p=>`${p.no}. ${p.title}`).join('<br>')} | ${G.common.flatMap(c=>c.cases).length}件 |\n${G.kinds.map(k=>`| [${k.name}](skills/jamlow/references/principles/${k.id}.md) | ${k.principles.map(p=>p.name).join('<br>')} | ${k.principles.flatMap(p=>p.cases).length}件 |`).join('\n')}\n\n`+readable.slice(stop))
// Who the six are, from their one definition (internal/format/members.json): what each document says of its own, the questions for a plan, and how they talk. The session of the page reads the same file.
const six=JSON.parse(readFileSync(join(root,'internal/format/members.json'),'utf8')),named6=id=>six.find(m=>m.id===id).name
const between=(file,mark,text)=>{const f=join(skill,'details',file),s=readFileSync(f,'utf8'),a=`<!-- jamlow:${mark} internal/format/members.json から作成。直接編集しない -->`,i=s.indexOf(a),j=s.indexOf('<!-- /jamlow:members -->',i);if(i<0||j<i)throw Error(`details/${file} has no place for ${mark}`);writeFileSync(f,s.slice(0,i+a.length)+`\n\n${text}\n\n`+s.slice(j))}
for(const m of six)between(`members/${m.id}.md`,'members',[`- 仕事：${m.job}`,`- 好きな物：${m.loves}`,`- 譲れないこと：${m.keeps}`,`- 最初の問い：「${m.asks}」`,`- 考え方のくせ：${m.thinks}`,`- 苦手：${m.weak}。${named6(m.friend)}が${m.helps}`,'','この人格は、考える向きと、ステージでの話し方だけに使う。`work` の返事に `memories`（前に自分が話したこと）があれば、同じ失敗を繰り返さないために使う。事実、数、合格の基準、採用と受け入れの判断は変えず、失敗も隠さない。人への返信は、せりふ口調にせず、普通の文で書く。'].join('\n'))
between('members/jam.md','members:asks',`| 名前 | 最初の問い | 考え方のくせ |\n|---|---|---|\n${six.map(m=>`| ${m.name} | ${m.asks} | ${m.thinks} |`).join('\n')}`)
between('data/page.md','members:talk',`| 名前 | 担当 | 話し方 | 好きな物 | 例 |\n|---|---|---|---|---|\n${six.map(m=>`| \`${m.id}\` ${m.name} | ${m.part} | ${m.is} | ${m.loves} | ${m.example} |`).join('\n')}`)
console.log(`${types.split('\n').length} lines of types, ${parts.length} tables, ${outputs.length} schemas`)
// What stands in front of every 完成イメージ: the tokens, the look and the parts (src/picture), in one file for the page and for Claude.
const kit=await rolldown({input:join(root,'web/page/src/picture/main.ts')}),made=await kit.generate({format:'iife',minify:true});await kit.close()
const style=readFileSync(join(root,'web/page/src/picture/look.css'),'utf8').replace(/\/\*[\s\S]*?\*\//g,'').replace(/\n/g,''),script=made.output[0].code.trim();if(/<\/script|<!--/.test(script))throw Error('the parts would end their own script')
writeFileSync(join(skill,'assets/parts.html'),`<!doctype html><html lang="ja"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><style>${tokens}${style}</style><script>/* web/page/src/picture から作成。直接変更しない。更新：node plugins/build.mjs */\n${script}</script><body>`)
