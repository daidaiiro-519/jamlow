import assert from 'node:assert/strict'
import {mkdirSync,mkdtempSync,rmSync,writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {join} from 'node:path'
import test from 'node:test'
import {lacking,ready,RIGHT} from './ready.mjs'

const app=join(import.meta.dirname,'../plugins/jamlow/skills/jamlow/scripts',process.platform==='win32'?'jamlow.exe':'jamlow'),page='https://claude.ai/artifact/example'
const told=async(right,watch)=>{const dir=mkdtempSync(join(tmpdir(),'ready-test-'));mkdirSync(join(dir,'a'));writeFileSync(join(dir,'a/goals.jsonl'),JSON.stringify({id:'product',data:{text:'本をすぐに借りられる。',why:'待ち時間を減らすため',at:1767225600000,conds:[]},version:1}))
 try{return await ready({id:'a',cases:{a:{watch}},app,dir,page,right})}finally{rmSync(dir,{recursive:true,force:true})}}
const idea=(unit='分')=>{const[,item]=RIGHT['repeated-checks'][0],copy=structuredClone(item);copy.improve.proof.unit=unit;return[['propose',copy]]}

test('正解の例を保存でき、基準をすべて満たすと、合格できる状態と判定する',async()=>assert.deepEqual(await told(idea(),{item:'items/\\S+ .*"unit":"分"',plan:'plans/'}),[]))
test('アプリが保存を拒否する値を、使用できる値と一緒に伝える',async()=>{const[why,...more]=await told(idea('時間'),{item:'items/'});assert.match(why,/^保存できない：単位「時間」を保存できない（.*単位：使用できる値は、/);assert.equal(more.length,0)})
test('正解の例でも満たせない基準の名前を伝える',async()=>assert.deepEqual(await told(idea(),{item:'items/',time:'"unit":"秒"'}),['正解の例でも満たせない基準：time']))
test('基準を変更した依頼と新しい依頼にだけ、正解の例を求める',()=>{
 const cases={kept:{watch:{a:'x'}},changed:{watch:{a:'y'}},added:{store:'z'},spoken:{},shown:{watch:{a:'x'}}},work="const WORKS={\n 'changed':{0}\n}\nconst CASES={\n",now=work+" 'kept':{1}\n 'changed':{2}\n 'added':{3}\n 'spoken':{4}\n 'shown':{5}",before=work+" 'kept':{1}\n 'changed':{1}"
 assert.deepEqual(lacking(cases,Object.keys(cases),before,now,{shown:[]}),['changed','added'],'変更のない依頼、保存の基準がない依頼、例がある依頼には求めない。ほかの一覧の同じ名前とは比べない')})
