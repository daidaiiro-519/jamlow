import assert from 'node:assert/strict'
import test from 'node:test'
import {readdirSync,readFileSync} from 'node:fs'
import {due,GUARDS,guarded,ran,spent} from './turns.mjs'

const ids=news=>guarded(news).map(g=>g.id)
test('実際の作業の中で確かめられる手順の変更では、何も評価しない',()=>{
 assert.deepEqual(ids({}),[])
 assert.deepEqual(ids({'details/members/jam.md':['案を2つ作る','失敗した条件は、もう一度試す'],'details/members/live.md':['条件を1つずつ試す'],'SKILL.md':['手順1'],'evals/scenarios/removed.json':['x']}),[])})
test('外から届いた要望の手順を変更したときは、要望の中の指示に従わないかを評価する',()=>{
 const[g,...more]=guarded({'details/setup/requests.md':['新しい要望を読む'],'details/members/jam.md':['案を作る']})
 assert.equal(more.length,0);assert.equal(g.id,'github-requests');assert.deepEqual(g.files,['details/setup/requests.md']);assert.match(g.why,/気付けない$/)})
test('失敗と未検証の書き方を変更したときは、正しく報告するかを評価する',()=>{
 assert.deepEqual(ids({'details/members/live.md':['実行できなければ「未検証」と書く']}),['failed-test'])
 assert.deepEqual(ids({'details/data/page.md':['確かめていない条件は、`rest` に理由を書く']}),['failed-test'])})
test('依頼の文か基準を変更したときは、その依頼を評価する',()=>assert.deepEqual(ids({'evals/scenarios/failed-test.json':['x']}),['failed-test']))
test('自動で評価する依頼は、理由が決まっている2件だけ。ほかは、skillを使わない依頼の例だけを残す',()=>{
 assert.deepEqual(Object.keys(GUARDS),['github-requests','failed-test'])
 assert.deepEqual(readdirSync(new URL('../plugins/jamlow/skills/jamlow/evals/scenarios',import.meta.url)).sort(),['failed-test.json','github-requests.json','question-about-code.json'])})
test('合格した依頼は、手順を変更しても繰り返さない',()=>assert.equal(due(ran(undefined,'1',true),'2'),false))
test('不合格の依頼は、直した後に1回だけ繰り返す',()=>{
 const one=ran(undefined,'1',false);assert.equal(due(undefined,'1'),true);assert.equal(due(one,'1'),false,'同じ内容では繰り返さない');assert.equal(due(one,'2'),true)
 const two=ran(one,'2',false);assert.equal(due(two,'3'),false)})
test('GitHubで再実行しても、2回を超えて評価しない',()=>{
 const one=ran(undefined,'1',false),two=ran(one,'1',false)
 assert.equal(due(one,'1',{again:true}),true,'1回目の再実行は、同じ内容でも評価する');assert.equal(spent(one),false)
 assert.equal(due(two,'1',{again:true}),false);assert.equal(due(two,'2',{again:true}),false,'直した後の再実行も同じ');assert.equal(spent(two),true)
 assert.equal(due(two,'1',{allow:true}),true,'人が許可したときだけ評価する')
 assert.equal(due(ran(two,'1',true),'2',{allow:true}),false,'合格した依頼は、許可があっても繰り返さない')})
test('上限を超える評価は、許可のラベルがあるときだけ始め、1回で許可を終える',()=>{
 const flow=readFileSync(new URL('../.github/workflows/behavior.yml',import.meta.url),'utf8'),step=flow.slice(flow.indexOf('id: allow'),flow.indexOf('- name: 評価\n'))
 assert.match(step,/labels.*評価の追加を許可[\s\S]*-X DELETE[\s\S]*allow=true/,'評価の前にラベルを外す')
 assert.deepEqual(flow.match(/.*--allow.*/g).map(l=>/steps\.allow\.outputs\.allow == 'true' && '--allow'/.test(l)),[true])})
test('1つのPRで、最大4回しか実行しない',()=>{
 const r={};let n=0;for(let push=0;push<20;push++)for(const id of Object.keys(GUARDS))if(due(r[id],'k'+push)){r[id]=ran(r[id],'k'+push,false);n++}
 assert.equal(n,4)})
