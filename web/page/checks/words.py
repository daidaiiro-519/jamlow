# Finds words the page has agreed not to use (src/terms.ts), so that one meaning keeps one word. Earlier decisions (`was`) keep their wording.
import glob,os,re,sys
D=__file__.rsplit('/',2)[0]+'/src/'
bad=set('選ぶ 順番待ち 決定済み 依頼していない 返事 受領 会話で連絡'.split())
for t in re.findall(r"not:'([^']+)'",open(D+'terms.ts').read()+open(D+'statuses.ts').read()): bad|=set(t.split('、'))
ok=['意思決定','「決定」が、使わない用語に','「決定」を「採用」に変更','選択欄','すぐに反映']
# マージ is the word for a pull request. For items it is 取り込み.
ok+=['マージ中','マージの依頼','「マージ」','>マージ<','修正をマージ','受け入れ後のマージ',"join()==='マージ'"]
# A picture on the device is chosen; only a plan is adopted.
ok+=['写真を選ぶ']
# A screen of a product, as in writing.md: its own words stay as they are.
ok+=['一覧の合計：']
n=0
for f in sorted(f for f in glob.glob(D+'**/*',recursive=True) if os.path.isfile(f) and '/principles/' not in f):
    if f.endswith(('terms.ts','statuses.ts','check.ts','.css')) or 'built.ts' in f: continue
    for i,l in enumerate(open(f,errors='ignore'),1):
        if l.strip().startswith('//'): continue
        l=re.sub(r'was:\{[^}]*\}','',l)
        for o in ok:l=l.replace(o,'')
        for b in bad:
            for m in re.finditer(re.escape(b),l): n+=1;print(f"{f[len(D):]}:{i} {b}: {l[max(0,m.start()-14):m.end()+12].strip()}")
# Every item with more than one answer recommends one of them.
W=''
for f in sorted(glob.glob(D+'items/*.ts')):
    b=open(f).read();W+=b
    names=re.findall(r"\n \{name:'([^']+)'",b);p=re.search(r"pick:\{name:'([^']+)',why:'[^']+",b)
    if len(names)>1 and (not p or p[1] not in names): n+=1;print('no recommendation:',os.path.basename(f))
# Every condition gives the situation, the operation and the result, and can be judged true or false.
for a in re.findall(r"\{name:'[^']*',given[^{}]*\}",W):
    f=dict(re.findall(r"(name|given|do|see):'([^']*)'",a))
    if len(f)<4 or not all(f.values()): n+=1;print('incomplete condition:',a[:50])
    if re.search('分かる|確認できる|比較できる|適切|正しく',f.get('name','')+f.get('see','')): n+=1;print('cannot be judged:',f['name'])
# Every item's 完成イメージ sits in Frame.svelte. A copy of the frame is how the layouts drifted apart (2026-12-26).
import glob,os
for f in glob.glob(os.path.join(os.path.dirname(os.path.abspath(__file__)),'../src/**/*.svelte'),recursive=True):
    t=open(f,errors='ignore').read();b=os.path.basename(f)
    if '{seeing' in t and b not in('Drawn.svelte','Item.svelte') and '<Frame ' not in t:n+=1;print('共通の枠を使っていない',b)
    if b not in('Frame.svelte','Page.svelte','Diagram.svelte','Harness.svelte','Image.svelte') and 'class="tools' in t:n+=1;print('案の切り替えを個別に作っている',b)
print('NG' if n else 'OK',n);sys.exit(bool(n))
