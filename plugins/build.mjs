// データ形式の定義（internal/format）から作成するファイルと、プラグインに入れる画面とPC用アプリ（Linux と Windows の x64）、MCPのツールの一覧を作成する。
//   node plugins/build.mjs          手元で試すときと、検査の前に作成する
//   node plugins/build.mjs --undo   コミットの前に、自動で作成するファイル（built.mjs）を、mainから分かれたときの内容に戻す
// 版の番号と配布ファイルは、PRのマージの後に自動で作成する（release.mjs）。同じソースからは、同じファイルができる。
import {execFileSync,spawn} from 'node:child_process';
import {copyFileSync,existsSync,readFileSync,writeFileSync,mkdirSync,mkdtempSync} from 'node:fs';
import {createInterface} from 'node:readline';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {changes} from '../web/page/changes.mjs';
import {undo} from './built.mjs';
const root=join(import.meta.dirname,'..'),plugin=join(root,'plugins/jamlow'),app=join(plugin,'skills/jamlow/scripts');
const shell=process.platform==='win32';
if(process.argv.includes('--undo')){let from;try{from=execFileSync('git',['merge-base','origin/main','HEAD'],{cwd:root,encoding:'utf8',stdio:['ignore','pipe','ignore']}).trim()}catch{console.log('理由：mainから分かれた所が分からない。「git fetch origin main」の後に、もう一度実行する');process.exit(1)}
 const l=undo(root,from);console.log(l.length?`元に戻したファイル：${l.join('、')}`:'変更されたファイルはない');process.exit()}
if(!existsSync(join(root,'web/page/node_modules')))execFileSync('npm',['ci','--no-audit','--no-fund'],{cwd:join(root,'web/page'),stdio:'inherit',shell});
execFileSync(process.execPath,[join(root,'web/page/format.mjs')],{stdio:'inherit'});
// 導入と更新で、リポジトリを使わずに作成できるように、画面をプラグインに入れる。画面には、コミットの番号の代わりにプラグインの版を表示する。
const {version}=JSON.parse(readFileSync(join(plugin,'plugin.json'),'utf8')),page=join(plugin,'skills/jamlow/assets/page');
execFileSync(process.execPath,[join(root,'web/page/build.mjs')],{stdio:'inherit',env:{...process.env,PAGE_VERSION:version}});
// Claude Codeが読む登録用のファイルの版を、元データの plugin.json に合わせる。
const own=join(plugin,'.claude-plugin/plugin.json');writeFileSync(own,JSON.stringify({...JSON.parse(readFileSync(own,'utf8')),version},null,2)+'\n');
mkdirSync(page,{recursive:true});copyFileSync(join(root,'web/page/out/index.html'),join(page,'index.html'));
// 前の版の画面に、新しい版の変更内容を表示するために使う（internal/page の Newer）。
writeFileSync(join(page,'changes.json'),JSON.stringify(changes().list,null,1)+'\n');
mkdirSync(app,{recursive:true});
for(const [GOOS,name] of [['linux','jamlow'],['windows','jamlow.exe']])
  execFileSync('go',['build','-trimpath','-buildvcs=false',`-ldflags=-s -w -buildid= -X github.com/daidaiiro-519/jamlow/internal/transport.Version=${version}`,'-o',join(app,name),'./cmd/local'],{cwd:root,stdio:'inherit',env:{...process.env,CGO_ENABLED:'0',GOOS,GOARCH:'amd64'}});

// Claude Projects のクラウドは、toolListing がないMCPサーバーのツールを表示しない（公式の文書にない項目）。
const home=mkdtempSync(join(tmpdir(),'jamlow-')),config=join(plugin,'.mcp.json'),mcp=JSON.parse(readFileSync(config,'utf8')),server=mcp.mcpServers.jamlow;
const p=spawn(server.command.replace('${CLAUDE_PLUGIN_ROOT}',plugin),server.args,{env:{...process.env,HOME:home,USERPROFILE:home},stdio:['pipe','pipe','inherit']});
const send=m=>p.stdin.write(JSON.stringify({jsonrpc:'2.0',...m})+'\n'),stop=setTimeout(()=>p.kill(),30000);
send({id:1,method:'initialize',params:{protocolVersion:'2025-06-18',capabilities:{},clientInfo:{name:'build',version:'1'}}});
let tools;
for await(const line of createInterface({input:p.stdout})){
  const m=JSON.parse(line);
  if(m.id===1){send({method:'notifications/initialized'});send({id:2,method:'tools/list'})}
  if(m.id===2){tools=m.result.tools;break}
}
clearTimeout(stop);p.kill();
if(!tools?.length)throw Error('ツールの一覧を取得できない');
server.toolListing=tools.map(({name,description,inputSchema,annotations})=>({name,description,inputSchema,annotations}));
writeFileSync(config,JSON.stringify(mcp,null,2)+'\n');
console.log(`${tools.length} tools`);
