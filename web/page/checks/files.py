# Every file of the page is used, and none is too long to read at once. A screen has a file of its own in src/screens.
import os,re,sys
os.chdir(os.path.join(os.path.dirname(os.path.abspath(__file__)),'..'));MOST=25*1024
files=[os.path.normpath(os.path.join(d,f)) for d,_,l in os.walk('src') for f in l];n=0
def text(f):return open(f,encoding='utf8').read()
# From the start of the page and what its making needs, and from the parts for a 完成イメージ (format.mjs), follow every file that a file names.
seen=set();wait=['src/index.html','src/picture/main.ts','src/picture/look.css',*re.findall(r"src/[\w./-]+",text('vite.config.mjs'))]
while wait:
    f=os.path.normpath(wait.pop())
    if f in seen or f not in files:continue
    seen.add(f)
    if f.endswith(('.gz','.json')):continue
    for name in re.findall(r"""(?:from|import)\s*\(?['"]([./][^'"?]+)|(?:src|href)=["']([^"'?]+)|@import ["']([^"']+)""",text(f)):
        wait+=[os.path.join(os.path.dirname(f),''.join(name).lstrip('/')+e) for e in('','.ts','.svelte')]
for f in sorted(set(files)-seen):n+=1;print('使われていないファイル',f)
for f in files:
    if not f.endswith('.gz') and os.path.getsize(f)>MOST:n+=1;print('25KBを超えるファイル',f,os.path.getsize(f))
print('NG' if n else 'OK',n,f'{len(files)}ファイル');sys.exit(bool(n))
