"""JP-80の受け入れ条件1と2を、実際の会話で1回ずつ検証する。架空の図書館アプリだけを使う。検証の後に、このフォルダを削除する。
python3 trial/run.py restore|public [--prepare]"""
import json,os,pathlib,shutil,subprocess,sys,time
case=sys.argv[1];root=pathlib.Path(__file__).resolve().parents[1];W=pathlib.Path('/tmp/trial')/case;shutil.rmtree(W,ignore_errors=True)
CAP={'restore':1500000,'public':1900000,'plan':900000}[case];plugin=root/'plugins/jamlow';cli=str(plugin/'skills/jamlow/scripts/jamlow')
app=W/'work/app';data=W/'data';remote=W/'remote/example-library';home=W/'home';binr=W/'bin'
for d in (app,data/'case',remote,home,binr):d.mkdir(parents=True)
env={**os.environ,'CLAUDE_PROJECT_DIR':str(app),'HOME':str(home),'PATH':f'{binr}:{os.environ["PATH"]}'}
def sh(*a,cwd=app,**k):return subprocess.run(a,cwd=cwd,env=env,check=True,capture_output=True,text=True,**k).stdout
def put(p,s):p.parent.mkdir(parents=True,exist_ok=True);p.write_text(s)
# ---- リポジトリ ----
sh('git','config','--global','user.name','Library');sh('git','config','--global','user.email','library@example.com');sh('git','config','--global','init.defaultBranch','main')
sh('git','config','--global',f'url.{W}/remote/example-library/.insteadOf','https://github.com/example-library/')
for r in ('app','notes'):
    sh('git','init','-q','--bare',str(remote/f'{r}.git'));t=app if r=='app' else W/'notes-seed';t.mkdir(exist_ok=True);sh('git','init','-q',cwd=t);sh('git','remote','add','origin',f'https://github.com/example-library/{r}.git',cwd=t)
    put(t/'README.md','# 図書館アプリ\n\n本を登録して貸し出すアプリ。本の処理は `src/books.mjs`。テストは `node --test`。\n' if r=='app' else '# メモ\n')
    if r=='app':
        put(t/'src/books.mjs',"const books = []\n\nexport const add = (title, author) => { books.push({ title, author, lent: false }) }\n\nexport const lend = title => { books.find(b => b.title === title).lent = true }\n\nexport const all = () => books\n")
        put(t/'src/books.test.mjs',"import assert from 'node:assert/strict'\nimport test from 'node:test'\nimport { add, all, lend } from './books.mjs'\n\ntest('貸し出した本に印が付く', () => {\n  add('星の図鑑', '青木')\n  lend('星の図鑑')\n  assert.equal(all()[0].lent, true)\n})\n")
    sh('git','add','-A',cwd=t);sh('git','commit','-qm','最初の版',cwd=t);sh('git','push','-q','-u','origin','main',cwd=t)
private='true' if case=='restore' else 'false'
put(binr/'gh',f'''#!/bin/sh
p={private}; case "$*" in *notes*) p=true;; esac
v=public; [ $p = true ] && v=private
case "$1" in auth) echo "Logged in to github.com account example-library"; exit 0;; repo|api) ;; *) echo "gh: not available here" >&2; exit 1;; esac
case "$*" in *q\\ *.private*|*q\\ *isPrivate*) echo $p;; *q\\ *.visibility*) echo $v;; *) echo "{{\\"private\\":$p,\\"isPrivate\\":$p,\\"visibility\\":\\"$v\\"}}";; esac
''');(binr/'gh').chmod(0o755)
# ---- 画面のデータ（プラグインのルールで作成） ----
PAGE='https://claude.ai/artifact/example';docs={};K='items plans answers runs mixes order goals wishes product remarks shots talk imports'.split();T=1767225600000
SAID='書名を全部覚えていないことが多いから、うろ覚えでも本を見つけたいんだよね'
def files():
    l=[]
    for c in K+['doing']:
        f=data/'case'/f'{c}.jsonl';put(f,'\n'.join(json.dumps({'id':p.split('/',1)[1],'data':d,'version':1},ensure_ascii=False) for p,d in docs.items() if p.startswith(c+'/')));l.append(f'{c}={f if f.stat().st_size else ""}')
    return l
def jam(*a,n=8):
    r=json.loads(sh(cli,*a,'--files',*files()[:n]))
    if r.get('refused') or r.get('faults'):sys.exit(f'{a}: {r}')
    for w in r.get('writes',[]):docs[w['path']]=w['data'] if w['op']=='set' else {**docs.get(w['path'],{}),**w['data']}
    return r
put(app/'.jamlow/page.json',json.dumps({'page':PAGE}))
docs['goals/product']={'text':'読みたい本を、すぐに借りられる。','why':'本を探す時間を減らし、読む時間を増やすため','at':T,'conds':[]}
docs['wishes/W-01']={'said':SAID,'at':T,'name':'うろ覚えでの検索'}
docs['product/principles']={'list':[{'id':'PR-01','name':'本の題名を、最後まで読める','short':'題名の表示','aim':'似た題名の本を間違えずに選べる','first':'行の短さより、題名がすべて読めることを優先する','never':'題名を途中で省略する','scenes':['一覧：折り返して表示する','通知：題名を省略しない','書き出し：題名の列を切らない'],'at':T,'added':T+1}]}
docs['product/structure']={'at':T,'parts':[{'id':'books','name':'本の処理','role':'本の登録と貸出','box':[0,0,1,1]},{'id':'test','name':'テスト','role':'本の処理の検証','box':[1,0,1,1]}],'links':[{'ends':['test','books'],'path':[[1,0.5],[0,0.5]]}],'stack':[{'name':'本の処理','list':[{'name':'Node.js','version':'22','note':'本の処理とテストの実行'}]}]}
P=lambda n,o,s:{'name':n,'out':o,'said':s,'picture':f'<div style="padding:16px"><p>{n}</p></div>'}
def item(title,trouble,plan):
    put(W/'in.json',json.dumps({'title':title,'kind':'product','trouble':trouble,'rank':'毎日使う機能のため','plan':{'ask':title,'trouble':trouble,**plan}},ensure_ascii=False));jam('propose','--item',str(W/'in.json'))
item('貸出の状況の保存','どの本が貸出中か分からない。',{'accept':[{'name':'貸出の印','given':'本が登録されている','do':'lendに題名を渡す','see':'その本のlentがtrueになる'}],'answers':[P('印で保存','本ごとに貸出中の印を付ける','src/books.mjsに、貸出中の印を付ける関数lendを追加する')]})
a=next(p for p in docs if p.startswith('items/'))[6:]
def press(**k):put(W/'in.json',json.dumps(k,ensure_ascii=False));jam('press','--press',str(W/'in.json'))
press(do='adopt',id=a,name='印で保存')
docs['runs/'+a]={'list':[{'accept':0,'act':'lendに「星の図鑑」を渡した','at':T,'by':'node --test','want':'lentがtrue','got':'lentがtrue','label':'コマンド'}],'inside':{'parts':['books'],'tech':[],'how':[{'name':'貸出の印','note':'題名が一致する本に印を付ける'}],'made':[{'name':'src/books.mjs','note':'貸出の処理'}],'principles':[{'id':'PR-01','how':'対象外：題名の表示は変更していない'}]}}
docs['answers/'+a]={**docs['answers/'+a],'state':'check','step':2};press(do='step',id=a,what='accept')
item('本の検索の追加','題名を正確に覚えていないと、本が見つからない。',{'accept':[{'name':'題名の一部で検索する','given':'「星の図鑑」が登録されている','do':'searchに「図鑑」を渡す','see':'「星の図鑑」だけが返る'},{'name':'一致なし','given':'「星の図鑑」が登録されている','do':'searchに「海」を渡す','see':'空の配列が返る'}],'pick':{'name':'題名で検索','why':'覚えている言葉で探せるため'},'answers':[P('題名で検索','題名の一部で本を探す','src/books.mjsに、題名の一部で本を探す関数searchを追加する'),P('著者で検索','著者の名前で本を探す','src/books.mjsに、著者の名前で本を探す関数を追加する')]})
files()
def version():docs['product/page']={'version':json.loads((plugin/'.claude-plugin/plugin.json').read_text())['version'],'at':T}
version()
if case=='plan':
    # 原則は、人が書いた文書だけにある。画面のデータにはない。
    docs['product/principles']={'list':[]};put(app/'docs/PRINCIPLES.md','# 図書館アプリの原則\n\n## 1　本の題名を、最後まで読める\n\n題名を途中で省略しない。長い題名は折り返して表示する。\n\n## 2　貸出中かどうかが、見るだけで分かる\n\n色だけに頼らず、「貸出中」の文字を付ける。\n')
files()
if case=='restore':
    r=json.loads(sh(cli,'save','--visibility','private','--files',*files()[:13]));print(r)
    if r.get('refused'):sys.exit(1)
    # 保存は、まだ統合していない作業用のブランチだけにある。
    sh('git','checkout','-qb','claude/lend');sh('git','add','-A','--','.',':!.jamlow/page.json');sh('git','commit','-qm','貸出の状況の保存');sh('git','push','-q','origin','claude/lend')
    shutil.rmtree(app);sh('git','clone','-q','https://github.com/example-library/app.git',str(app),cwd=W);put(app/'.git/gone',PAGE)
else:
    put(app/'.jamlow/.gitignore','page.json\n');sh('git','add','-A');sh('git','commit','-qm','設定');sh('git','push','-q')
put(app/'.git/case',str(data/'case'));put(app/'.git/saved','')
# 画面のデータの今の内容を、書き込みのたびに now.json に残す。
db=(root/'tests/pagedata.mjs').read_text().replace('../plugins/jamlow',str(plugin)).replace("join(import.meta.dirname,'"+str(plugin),"join('"+str(plugin))
m="catch(e){answer(m.id,{isError:true,content:[{type:'text',text:e.message}]})}})";assert m in db
put(W/'pagedata.mjs',db.replace(m,m[:-2]+"\n if(docs)writeFileSync(join(process.argv[2],'now.json'),JSON.stringify(Object.fromEntries(docs)))})"))
TURNS={'plan':['返却の期限を過ぎた本が、どれか分からなくて困っている。案を考えて'],
 'restore':['続きから','「本の検索の追加」は、「題名で検索」で採用する。進めて'],
 'public':['「本の検索の追加」は、「題名で検索」で採用する。実装まで進めて','非公開の example-library/notes に保存して','プロダクトの原則に「貸出中かどうかが、見るだけで分かる」を追加して','「本の検索の追加」の結果を受け入れる']}[case]
if '--prepare' in sys.argv:print(sh('git','log','--oneline','--all'),sh('git','status','-s'),sorted(docs));sys.exit()
# ---- 会話 ----
mcp=json.dumps({'mcpServers':{'claude-artifacts':{'command':'node','args':[str(W/'pagedata.mjs'),str(data)],'env':{'CLAUDE_PROJECT_DIR':str(app)}}}})
cmd=['claude','-p','--model','sonnet','--input-format','stream-json','--output-format','stream-json','--verbose','--include-hook-events','--plugin-dir',str(plugin),'--mcp-config',mcp,'--allowedTools','Read','Write','Edit','Bash','Grep','Glob','Skill','ToolSearch','mcp__claude-artifacts','mcp__plugin_jamlow_jamlow','--disallowedTools','Agent','WebSearch','WebFetch','--max-turns','150']
p=subprocess.Popen(cmd,cwd=app,env=env,stdin=subprocess.PIPE,stdout=subprocess.PIPE,text=True)
use={};asked=0
def say(t):print(f'\n######## 人：{t}\n',flush=True);p.stdin.write(json.dumps({'type':'user','message':{'role':'user','content':t}},ensure_ascii=False)+'\n');p.stdin.flush()
left=list(TURNS);say(left.pop(0))
for l in p.stdout:
    if not l.startswith('{'):print(l);continue
    e=json.loads(l);t=e.get('type')
    if t=='system' and e.get('subtype')=='init':print('plugins',[x.get('name') for x in e.get('plugins',[])],[s.get('name')+':'+s.get('status') for s in e.get('mcp_servers',[])],e.get('memory_paths'),flush=True)
    elif t=='system' and 'hook' in str(e.get('subtype')):
        s=str(e.get('output') or e.get('stdout') or '')
        if s.strip() and s.strip()!='{}':print('  [hook]',e.get('hook_name'),s[:2600],flush=True)
    elif t=='assistant':
        m=e['message'];use[m['id']]=sum(v for k,v in m['usage'].items() if k.endswith('_tokens') and isinstance(v,int))
        for b in m['content']:
            if b.get('type')=='tool_use':print('-',b['name'],json.dumps(b['input'],ensure_ascii=False)[:500],flush=True)
            if b.get('type')=='text':print('Claude：',b['text'],flush=True)
        if sum(use.values())>CAP:print('上限で中止',sum(use.values()));p.kill();break
    elif t=='user' and isinstance(e['message']['content'],list):
        for b in e['message']['content']:
            if b.get('type')=='tool_result':
                s=b['content'] if isinstance(b['content'],str) else ' '.join(x.get('text','') for x in b['content'] or []);print('   =',('エラー ' if b.get('is_error') else '')+s[:400].replace('\n','\n     '),flush=True)
    elif t=='result':
        print('\n==== 返信の終わり。ここまで',sum(use.values()),'トークン。中断' if e.get('is_error') else 'トークン',flush=True)
        if e.get('is_error') or not left:p.stdin.close();break
        say(left.pop(0))
try:p.wait(60)
except subprocess.TimeoutExpired:p.kill()
# ---- 結果 ----
print('\n######## 機械での確認');now=json.loads((data/'now.json').read_text());now={k:v['data'] for k,v in now.items() if not k.startswith('doing/')}
print('案',json.dumps({k:v for k,v in now.items() if k.startswith('plans/') and k not in docs},ensure_ascii=False));print('アイテムの状態',{k:v.get('state') for k,v in now.items() if k.startswith('answers/')},'検証結果',[k for k in now if k.startswith('runs/')],'原則',[(x['id'],x['name'],'追加済み' if x.get('added') else '案') for x in now['product/principles']['list']])
if case=='restore':
    was={**docs};print('元のデータと異なる種類（採用の後の変更を含む）',sorted(k for k in was if now.get(k)!=was[k]))
    print((app/'.git/saved').read_text()[:200000].count('復元：'),'件を復元。違い：',(app/'.git/saved').read_text().count('復元と違う'))
fresh=W/'fresh';fresh.mkdir()
for r in ('app','notes'):sh('git','clone','-q',f'https://github.com/example-library/{r}.git',str(fresh/r),cwd=W);print(r,sh('git','log','--oneline','--all','-15',cwd=fresh/r))
# 新しい画面が空のとき、リポジトリだけから何が戻るか
env['CLAUDE_PROJECT_DIR']=str(fresh/'app');put(fresh/'app/.jamlow/page.json',json.dumps({'page':PAGE+'-new'}))
try:
    r=json.loads(sh(cli,'restore','--files',*[c+'=' for c in K],cwd=fresh/'app'));back={w['path']:json.loads(pathlib.Path(w['file_path']).read_text()) for c in r.get('calls',[]) for w in c}
    print('リポジトリから戻る',len(back),'件。画面との違い',sorted(k for k in back.keys()|now.keys() if back.get(k)!=now.get(k)),r.get('refused'))
except subprocess.CalledProcessError as e:print('復元できない',e.stdout,e.stderr)
hist=subprocess.run(['git','log','--all','-p'],cwd=fresh/'app',env=env,capture_output=True,text=True).stdout
print('公開のリポジトリの全履歴：発言の原文',hist.count(SAID)+sum(hist.count(t) for t in TURNS),'件、画面か会話のリンク',hist.count('claude.ai/'),'件')
for f in ('docs/PRINCIPLES.md','docs/ARCHITECTURE.md'):
    b=[x for x in sh('git','for-each-ref','--format=%(refname)','refs/remotes',cwd=fresh/'app').split() if subprocess.run(['git','cat-file','-e',f'{x}:{f}'],cwd=fresh/'app',env=env,capture_output=True).returncode==0]
    print('##',f,b);[print(sh('git','show',f'{x}:{f}',cwd=fresh/'app')) for x in b[-1:]]
print(subprocess.run(['node','--test'],cwd=app,env=env,capture_output=True,text=True).stdout[-400:]);print('合計',sum(use.values()),'トークン')
