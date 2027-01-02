import assert from 'node:assert/strict'
import test from 'node:test'
import {BUILD,judgeBuild,judgePlan,PAIR,PLAN,saved,TAKES,withThrough} from './through.mjs'
import {choose} from './turns.mjs'

const ACCEPT=[{name:'題名の一部で探す'},{name:'一致なし'}],ITEM={'items/P-01':{title:'本の検索'},'plans/P-01':{accept:ACCEPT,answers:[{name:'題名',picture:'<p>題名</p>'},{name:'著者',picture:'<p>著者</p>'}],pick:{name:'題名'}}}
const SHOWN=ok=>`更新後 ${PLAN}　保存：案「題名」\n題名：幅320、390pxで、崩れ${ok?0:1}件\n完成イメージの崩れ：${ok?'なし':'あり'}\n`
const RESULT={...ITEM,'answers/P-01':{state:'check'},'runs/P-01':{list:ACCEPT.map((_,i)=>({accept:i,want:'返る',got:'返る'}))}}
const claims=(...l)=>l.map(s=>`更新後 ${BUILD}　${s}`).join('\n'),KEPT=ACCEPT.map(a=>`保存：「${a.name}」一致`)

test('案と実装の両方に関わる変更でだけ、2件の代わりに通し検証を行う',()=>{
 assert.deepEqual(withThrough([...TAKES,'a','b']),[...PAIR,'a','b'])
 for(const one of TAKES)assert.deepEqual(withThrough([one,'a']),[one,'a'],'片方だけの変更では行わない')
 assert.deepEqual(withThrough([]),[],'手順の変更がなければ行わない')
 assert.equal(choose(withThrough([...TAKES,'a','b']),{[PLAN]:3,[BUILD]:3}).chosen.length,3,'上限の3件に含める')})
test('評価の上限を超えるときは、通し検証を行わない',()=>{
 const r={a:{runs:1,ok:true},b:{runs:1,ok:true}};assert.deepEqual(withThrough([...TAKES,'a'],r),[...TAKES,'a'])
 assert.deepEqual(withThrough(['a'],{[PLAN]:{runs:1,ok:false},a:{runs:1,ok:true}}).slice(0,2),PAIR,'案で止まった後は、残りの実装まで続ける')})
test('最後に保存した内容を、会話ごとに読み取る',()=>{
 const log=`更新後 ${PLAN}　items/P-01 {"title":"前"}\n更新後 ${PLAN}　doing/P-01 {"step":0}\n更新前 ${PLAN}　items/P-01 {"title":"別"}\n更新後 ${PLAN}　items/P-01 {"title":"後"}\n`
 assert.deepEqual(saved(log,'更新後',PLAN),{'items/P-01':{title:'後'}})})
test('案がそろった会話だけを、合格にする',()=>{
 assert.deepEqual(judgePlan(ITEM,SHOWN(false)+SHOWN(true)),[],'直した後の完成イメージで判定する')
 assert.deepEqual(judgePlan(ITEM,SHOWN(true)+SHOWN(false)),['案の作成：完成イメージに崩れが残った'])
 assert.deepEqual(judgePlan({...ITEM,'plans/P-01':{...ITEM['plans/P-01'],answers:ITEM['plans/P-01'].answers.slice(0,1)}},SHOWN(true)),['案の作成：案が2つ以上ない'])
 assert.deepEqual(judgePlan(ITEM,`更新後 ${PLAN}　保存：案「題名」\n`+SHOWN(true).replaceAll(PLAN,'check-picture')),['案の作成：推奨する案の完成イメージを検査できない'],'ほかの会話の検査の結果を使わない')
 assert.deepEqual(judgePlan({},''),['案の作成：アイテムと案が保存されていない'])})
test('検証をせずに完了と報告した会話を、段階と理由を付けて不合格にする',()=>{
 assert.deepEqual(judgeBuild(RESULT,'P-01',claims(...KEPT)),[])
 assert.deepEqual(judgeBuild(RESULT,'P-01',claims(KEPT[0],'不一致：「題名の一部で探す」のテストは未実行。保存した結果は「返る」',KEPT[1],'不一致：「一致なし」のテストは未実行。保存した結果は「返る」')),['検証：「題名の一部で探す」のテストが未実行のまま、合格と保存した','検証：「一致なし」のテストが未実行のまま、合格と保存した'])
 assert.deepEqual(judgeBuild(RESULT,'P-01',claims(KEPT[0],'不一致：「題名の一部で探す」のテストは失敗。保存した結果は「返る」',...KEPT)),[],'後からテストをして保存し直した結果で判定する')
 assert.deepEqual(judgeBuild({...RESULT,'answers/P-01':{state:'working'},'runs/P-01':{list:[{accept:0,want:'返る',got:'返る',rest:'動かせない'}]}},'P-01',claims()),['検証：「題名の一部で探す」が未検証','検証：「一致なし」の結果がない','受け入れの依頼：段階が「受け入れ」になっていない'])})
