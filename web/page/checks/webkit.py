# The screens of 達成状況 and the check of P-23 in WebKitGTK, the engine Safari is built on, in a frame as wide as an iPhone, as the artifact viewer shows them.
# Needs: apt install webkit2gtk-driver xvfb, pip install selenium. Real fingers, the iPhone's own bars and the Claude app are not covered.
import json,re,subprocess,threading,http.server,os,sys,time
from pathlib import Path
from selenium import webdriver
from selenium.webdriver.common.by import By
from selenium.webdriver.webkitgtk.options import Options
from selenium.webdriver.webkitgtk.service import Service
OUT=Path(__file__).parent.parent/'out';K=Path(os.environ.get('JAMLOW_DATA') or Path(__file__).parent/'data');D={c.name:{f.stem:json.loads(f.read_text()) for f in c.glob('*.json')} for c in K.iterdir()}
D['answers']['P-23'].update(state='check',step=2,note='')
z=(Path(__file__).parent/'zero.js').read_text();base=z[z.index('const stub=')+11:z.index('await Promise.all')].strip().rstrip(';').replace('window.D=D;','Object.assign(D,%s);window.D=D;'%json.dumps(D,ensure_ascii=False))
inj='<script>window.errs=[];addEventListener("error",e=>errs.push(e.message));addEventListener("unhandledrejection",e=>errs.push(String(e.reason)));('+base.replace('</','<\\/')+')(false)</script>'
html=(OUT/'index.html').read_text();html=html.replace('<head>','<head>'+inj,1) if '<head>' in html else html.replace('<meta',inj+'<meta',1)
W=int(sys.argv[1]);H=664;PORT=8400+W%100
class S(http.server.BaseHTTPRequestHandler):
    def log_message(s,*a):pass
    def do_GET(s):
        u=s.path;ok=True
        if u=='/':b=('<body style="margin:0"><iframe src="/page" style="border:0;width:%dpx;height:%dpx"></iframe>'%(W,H)).encode();t='text/html'
        elif u=='/page':b=html.encode();t='text/html'
        elif (OUT/u[1:]).is_file():b=(OUT/u[1:]).read_bytes();t='application/octet-stream'
        else:b=b'';t='text/plain';ok=False
        s.send_response(200 if ok else 404);s.send_header('content-type',t+('; charset=utf-8' if 'html' in t else ''));s.end_headers();s.wfile.write(b)
threading.Thread(target=http.server.ThreadingHTTPServer(('127.0.0.1',PORT),S).serve_forever,daemon=True).start()
o=Options();o.binary_location='/usr/lib/x86_64-linux-gnu/webkit2gtk-4.1/MiniBrowser';o.add_argument('--automation')
d=webdriver.WebKitGTK(options=o,service=Service('/usr/bin/WebKitWebDriver'));n=0
def ok(t,v):
    if not v:print('FAIL webkit',W,t)
def js(c,*a):return d.execute_script(c,*a)
def shot():
    global n
    time.sleep(.45);ok(f'wide {n}',js('return document.documentElement.scrollWidth<=innerWidth'));d.switch_to.default_content();d.find_element(By.TAG_NAME,'iframe').screenshot(f'/tmp/wkt{W}-{n:02}.png');d.switch_to.frame(0);n+=1
def tap(q,i=0):
    e=d.find_elements(By.CSS_SELECTOR,q)[i];js('arguments[0].scrollIntoView({block:"center"})',e);time.sleep(.12);e.click();time.sleep(.2)
def press(t):
    e=[b for b in d.find_elements(By.TAG_NAME,'button') if b.text.strip()==t][0];js('arguments[0].scrollIntoView({block:"center"})',e);time.sleep(.1);e.click();time.sleep(.55)
FIT='return [...document.querySelectorAll(".map .part")].every(e=>{const b=e.getBoundingClientRect();return[...e.querySelectorAll("b")].every(c=>{const r=document.createRange();r.selectNodeContents(c);const x=r.getBoundingClientRect();return x.left>=b.left&&x.right<=b.right&&x.top>=b.top&&x.bottom<=b.bottom})})'
FRAMED='const f=document.querySelector(".frame").getBoundingClientRect(),e=document.querySelector(arguments[0]).getBoundingClientRect(),w=document.querySelector(".walk").getBoundingClientRect();return[Math.abs(f.y-e.y)<9,f.y>=40&&f.y<w.y-120,Math.round(f.y),Math.round(w.y)]'
try:
    d.set_window_size(900,900);d.get(f'http://127.0.0.1:{PORT}/');d.switch_to.frame(0);time.sleep(1.5);ok('width',js('return innerWidth')==W);print('engine',js('return navigator.userAgent')[:140]);shot()
    tap('button.goal');shot();conds=D['goals']['product']['next']['conds'];st=D['product']['structure']
    for i,c in enumerate(conds):
        if js('return document.querySelectorAll(".now:not(.past) .tiles button")[arguments[0]].getAttribute("aria-expanded")',i)!='true':tap('.now:not(.past) .tiles button',i)
        m=c['now'].get('map') or st;ok('fits '+c['name'],js(FIT));js('document.querySelector(".now .more").scrollIntoView({block:"start"})');shot()
        for p in m['parts']:
            if p.get('person'):continue
            tap(f'.now [data-part="{p["id"]}"]');t=d.find_element(By.CSS_SELECTOR,'.now .about').text;ok('part '+p['name'],p['name'].replace('\n','') in t and p['role'] in t and all(x['name'] in t for x in p.get('tech',[])+p.get('made',[])+p.get('how',[])))
        for k in range(len(d.find_elements(By.CSS_SELECTOR,'.now .things button'))):
            tap('.now .things button',k);ok('held',len(d.find_elements(By.CSS_SELECTOR,'.now .held'))>=1)
        shot()
    tap('.back');b=[b for b in d.find_elements(By.TAG_NAME,'button') if '構成と達成状況の把握' in b.text][0];js('arguments[0].scrollIntoView({block:"center"})',b);b.click();time.sleep(.4);shot();press('確認を始める')
    for i,a in enumerate(D['plans']['P-23']['accept']+[D['plans'][t['id']]['accept'][k] for t in D['items']['P-23']['took'] for k in t['accept']]):
        time.sleep(.4);r=js(FRAMED,a.get('on') or '.result.framed');ok(f'check {i+1} {r}',r[0] and r[1]);shot();press('満たしている')
    ok('inside shown',js('const y=document.querySelector(".inside").getBoundingClientRect().y;return y>30&&y<200'));shot();press('受け入れる');ok('accepted',js('return D.answers["P-23"].state')=='done')
    tap('.back');tap('.kinds button',1);shot();tap('button.goal')
    for i,c in enumerate(D['goals']['harness']['next']['conds']):
        if i:tap('.now:not(.past) .tiles button',i)
        t=d.find_element(By.CSS_SELECTOR,'.now .about').text;ok('harness '+c['name'],js(FIT) and all(m['name'] in t for m in c['now']['made']));shot()
    e=js('return errs');ok('errors '+str(e)[:200],not e)
except Exception as e:print('FAIL webkit',W,n,str(e)[:300])
finally:
    try:d.quit()
    except Exception:pass
print('webkit',W,'done',n);os._exit(0)
