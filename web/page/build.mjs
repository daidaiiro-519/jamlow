// Builds the page into out/: the rules (Go to WebAssembly), then one index.html with everything in it.
// The page carries the number of the last commit that changed it, so the same commit always gives the same file.
import {execFileSync} from 'node:child_process'
import {copyFileSync,mkdirSync,readFileSync,rmSync,writeFileSync} from 'node:fs'
import {dirname,join} from 'node:path'
import {fileURLToPath} from 'node:url'
import {gzipSync} from 'node:zlib'
const here=dirname(fileURLToPath(import.meta.url)),repo=join(here,'../..'),out=join(here,'out')
/** What the page is made from. */
const MADE=['web/page/src','CHANGELOG.md','web/page/changes.mjs','web/page/build.mjs','web/page/vite.config.mjs','web/page/package.json','web/page/package-lock.json','internal/format/tokens.json','internal/format/members.json','internal/rules','cmd/rules','go.mod']
const run=(cmd,args,o={})=>execFileSync(cmd,args,{cwd:repo,encoding:'utf8',stdio:['ignore','pipe','inherit'],...o})
rmSync(out,{recursive:true,force:true});mkdirSync(out)
const go={...process.env,GOTOOLCHAIN:readFileSync(join(repo,'go.mod'),'utf8').match(/^toolchain (\S+)/m)[1]},wasm=join(out,'rules.wasm')
run('go',['build','-trimpath','-buildvcs=false','-ldflags=-s -w -buildid=','-o',wasm,'./cmd/rules'],{env:{...go,GOOS:'js',GOARCH:'wasm'}})
writeFileSync(join(here,'src/rules.wasm.gz'),gzipSync(readFileSync(wasm),{level:9}));rmSync(wasm)
copyFileSync(join(run('go',['env','GOROOT'],{env:go}).trim(),'lib/wasm/wasm_exec.js'),join(here,'src/wasm_exec.js'))
const changed=run('git',['status','--porcelain','--',...MADE]).trim()
const commit=run('git',['log','-1','--format=%h','--abbrev=7','--',...MADE]).trim()
// The page inside the plugin carries the version of the plugin instead (plugins/build.mjs).
process.env.PAGE_COMMIT=process.env.PAGE_VERSION??(changed?commit+'から変更中':commit)
process.chdir(here)
const {build}=await import('vite');await build({configFile:join(here,'vite.config.mjs')})
console.log('out/index.html',readFileSync(join(out,'index.html')).length,process.env.PAGE_COMMIT)
