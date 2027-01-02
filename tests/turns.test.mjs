import assert from 'node:assert/strict'
import test from 'node:test'
import {readFileSync} from 'node:fs'
import {choose,closeness,due,ran,spent} from './turns.mjs'

test('変更に関係が深い依頼から、最大3件を選ぶ',()=>{
 const all=['a','b','c','d','e'],w=closeness([all,['d'],['d','b'],['e','c']],id=>id==='c')
 assert.deepEqual(choose(all,w),{chosen:['c','d','b'].sort((x,y)=>w[y]-w[x]),left:['e','a']})})
test('選んだ依頼は、同じPRで入れ替えない',()=>{
 const r={a:{runs:1,ok:true,key:'1'},b:{runs:1,ok:true,key:'1'},c:{runs:1,ok:false,key:'1'}}
 assert.deepEqual(choose(['a','b','c','d'],{d:9},r),{chosen:['a','b','c'],left:['d']})
 assert.deepEqual(choose(['a','d'],{d:9},r),{chosen:['a'],left:['d']},'影響がなくなった依頼の分も、件数に数える')})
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
test('1つのPRで、最大6回しか実行しない',()=>{
 let r={},n=0;for(let push=0;push<20;push++)for(const id of choose(['a','b','c','d','e','f'],{},r).chosen)if(due(r[id],'k'+push)){r[id]=ran(r[id],'k'+push,false);n++}
 assert.equal(n,6)})
